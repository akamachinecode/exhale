package scheduler_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/akamachinecode/exhale/internal/actions"
	"github.com/akamachinecode/exhale/internal/app"
	"github.com/akamachinecode/exhale/internal/auth"
	"github.com/akamachinecode/exhale/internal/bus"
	"github.com/akamachinecode/exhale/internal/channels/fake"
	"github.com/akamachinecode/exhale/internal/scheduler"
	"github.com/akamachinecode/exhale/internal/store"
)

type world struct {
	st    *store.Store
	svc   *app.Service
	chat  *fake.Channel
	clock *scheduler.Scheduler
	now   *time.Time
}

// newWorld has one member with a linked chat and one reminder due now.
func newWorld(t *testing.T) *world {
	t.Helper()
	ctx := context.Background()
	st, err := store.OpenMemory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	madrid, _ := time.LoadLocation("Europe/Madrid")
	now := time.Date(2026, 12, 12, 9, 0, 0, 0, madrid)
	svc := app.New(st, bus.New(), nil, func() time.Time { return now })
	owner, err := svc.Bootstrap(ctx, app.BootstrapInput{HouseholdName: "Home", OwnerName: "Alex", Currency: "EUR", Timezone: "Europe/Madrid", Locale: "en"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateSubscription(ctx, owner, app.CreateSubscriptionInput{Name: "Spotify", Price: "10.99", Currency: "EUR", Interval: 1, Unit: "month", FirstCharge: "2026-12-15"}); err != nil {
		t.Fatal(err)
	}
	chat := fake.New()
	if _, err := auth.AddDestination(ctx, st, owner.MemberID, "fake", "chat-1"); err != nil {
		t.Fatal(err)
	}
	eng := actions.New(svc, slog.New(slog.DiscardHandler), chat)
	if err := svc.Plan(ctx); err != nil {
		t.Fatal(err)
	}
	return &world{st: st, svc: svc, chat: chat, clock: scheduler.New(svc, slog.New(slog.DiscardHandler), eng), now: &now}
}

func (w *world) exec(t *testing.T, sql string) {
	t.Helper()
	if _, err := w.st.DB.Exec(sql); err != nil {
		t.Fatal(err)
	}
}

// A reminder goes out once even when the database cannot record that it
// did. Before the claim, a failed write left it due, the loop woke at once
// and sent it again: thousands of copies of one reminder in a chat.
func TestNoRepeatWhenRecordingFails(t *testing.T) {
	w := newWorld(t)
	w.exec(t, `CREATE TRIGGER no_sent BEFORE UPDATE OF status ON outbox WHEN NEW.status = 'sent'
		BEGIN SELECT RAISE(ABORT, 'disk I/O error'); END`)
	w.exec(t, `CREATE TRIGGER no_marker BEFORE INSERT ON messages
		BEGIN SELECT RAISE(ABORT, 'disk I/O error'); END`)
	ctx := context.Background()
	for range 20 {
		w.clock.Tick(ctx)
	}
	if n := w.chat.Count(); n != 1 {
		t.Fatalf("the reminder went out %d times; once at most until its retry", n)
	}
	// The retry comes after the backoff, and attempts run out.
	for range 30 {
		*w.now = w.now.Add(3 * time.Hour)
		w.clock.Tick(ctx)
	}
	var most, total int
	if err := w.st.DB.QueryRow(`SELECT max(attempts), sum(attempts) FROM outbox`).Scan(&most, &total); err != nil {
		t.Fatal(err)
	}
	if most > app.MaxAttempts {
		t.Fatalf("an item was tried %d times; at most %d", most, app.MaxAttempts)
	}
	if n := w.chat.Count(); n != total {
		t.Fatalf("%d messages went out for %d recorded attempts; every send must be an attempt", n, total)
	}
	var stuck int
	if err := w.st.DB.QueryRow(`SELECT count(*) FROM outbox WHERE status = 'pending' AND attempts >= ?`, app.MaxAttempts).Scan(&stuck); err != nil {
		t.Fatal(err)
	}
	if stuck > 0 {
		t.Fatalf("%d items are out of attempts but still pending: the loop would read them every second", stuck)
	}
}

// A database that refuses every write sends nothing: a reminder it cannot
// record is a reminder it would repeat.
func TestNothingSentWhenTheDatabaseRefusesWrites(t *testing.T) {
	w := newWorld(t)
	w.exec(t, `CREATE TRIGGER read_only BEFORE UPDATE ON outbox
		BEGIN SELECT RAISE(ABORT, 'attempt to write a readonly database'); END`)
	if held := w.clock.Tick(context.Background()); !held {
		t.Fatal("Tick did not report that reminders are held")
	}
	if n := w.chat.Count(); n != 0 {
		t.Fatalf("sent %d messages without recording them", n)
	}
}

// Whatever goes wrong, one member gets at most MaxPerHour deliveries an
// hour; the rest wait for the next hour.
func TestHourlyLimit(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	// Forty extra reminders due now, as a runaway planner would leave.
	w.exec(t, `INSERT INTO outbox (id, kind, dedupe_key, charge_id, member_id, due_at, status, created_at)
		WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 40)
		SELECT 'out_x' || i, kind, dedupe_key || ':x' || i, charge_id, member_id, due_at, 'pending', created_at
		FROM n, (SELECT * FROM outbox WHERE status = 'pending' ORDER BY due_at LIMIT 1)`)
	w.clock.MaxPerHour = 5
	for range 3 {
		w.clock.Tick(ctx)
	}
	if n := w.chat.Count(); n != 5 {
		t.Fatalf("sent %d in the first hour, want the limit of 5", n)
	}
	*w.now = w.now.Add(time.Hour)
	w.clock.Tick(ctx)
	if n := w.chat.Count(); n != 10 {
		t.Fatalf("sent %d after an hour, want 10", n)
	}
}

// Two processes sharing one database (a copy started by mistake, an old
// server still running) cannot both send the same reminder: only one claim
// matches.
func TestOneClaimPerAttempt(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	items, err := w.svc.DueOutbox(ctx, 10)
	if err != nil || len(items) == 0 {
		t.Fatalf("due = %v, %v", items, err)
	}
	first, err := w.svc.ClaimOutbox(ctx, items[0])
	if err != nil || !first {
		t.Fatalf("first claim = %v, %v", first, err)
	}
	if again, err := w.svc.ClaimOutbox(ctx, items[0]); err != nil || again {
		t.Fatalf("second claim of the same attempt = %v, %v", again, err)
	}
}
