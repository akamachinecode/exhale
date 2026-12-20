// Package scheduler (piece ⑪) is Exhale's clock. It plans reminders, sleeps
// until the next one is due and delivers it, with retries and catch-up after
// downtime. No cron: the next wake-up comes from the outbox itself (ADR 0003).
package scheduler

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/akamachinecode/exhale/internal/app"
	"github.com/akamachinecode/exhale/internal/bus"
)

// Deliverer sends one outbox item (the action layer implements it).
type Deliverer interface {
	Deliver(ctx context.Context, item app.OutboxItem) error
}

// Scheduler is a supervised service.
type Scheduler struct {
	svc     *app.Service
	log     *slog.Logger
	deliver Deliverer
	// MaxSleep bounds every sleep so that clock jumps and new days are noticed.
	MaxSleep time.Duration
	// MaxPerHour bounds how many deliveries one member gets in an hour. It
	// is far above what planning ever produces (a reminder, a question or
	// two per charge); it is there so that a bug can never flood a chat.
	MaxPerHour int

	recent map[string][]time.Time // member → attempts in the last hour
	warned map[string]time.Time   // member → when the limit was last logged
}

// minSleep keeps the loop from spinning when something is due but cannot
// be delivered yet.
const minSleep = time.Second

// New returns a scheduler. deliver may be nil (reminders are planned but
// not sent, e.g. when no channel is configured).
func New(svc *app.Service, log *slog.Logger, deliver Deliverer) *Scheduler {
	return &Scheduler{svc: svc, log: log, deliver: deliver, MaxSleep: time.Minute, MaxPerHour: 30,
		recent: map[string][]time.Time{}, warned: map[string]time.Time{}}
}

func (s *Scheduler) String() string { return "scheduler" }

// Serve runs until ctx is cancelled.
func (s *Scheduler) Serve(ctx context.Context) error {
	events, stop := s.svc.Bus().Subscribe(64)
	defer stop()
	lastPlan := time.Time{}
	for {
		now := s.svc.Now()
		if now.Sub(lastPlan) > time.Hour {
			if err := s.svc.Plan(ctx); err != nil {
				s.log.Error("planning reminders failed", "err", err)
			}
			if n, err := s.svc.PurgeDeletedFiles(ctx); err != nil {
				s.log.Error("purging deleted files failed", "err", err)
			} else if n > 0 {
				s.log.Info("purged deleted files", "count", n)
			}
			lastPlan = now
		}
		held := s.Tick(ctx)
		wait := s.MaxSleep
		if next, ok := s.svc.NextOutboxDue(ctx); ok && s.deliver != nil && !held {
			if d := next.Sub(s.svc.Now()); d < wait {
				wait = max(d, minSleep)
			}
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case e := <-events:
			timer.Stop()
			if e.Type == bus.SubscriptionCreated || e.Type == bus.SubscriptionUpdated || e.Type == bus.ChargeUpdated {
				lastPlan = time.Time{} // re-plan right away
			}
		case <-timer.C:
		}
	}
}

// Tick delivers every due outbox item once. Each item is claimed in the
// database before it is sent (ClaimOutbox): an item the database cannot
// record is not sent at all, so a database that refuses writes stops
// reminders instead of repeating them. held reports that something due was
// left for later (the database failed, or a member reached MaxPerHour):
// the caller should not hurry back.
func (s *Scheduler) Tick(ctx context.Context) (held bool) {
	if s.deliver == nil {
		return false
	}
	items, err := s.svc.DueOutbox(ctx, 50)
	if err != nil {
		s.log.Error("reading outbox failed", "err", err)
		return true
	}
	for _, it := range items {
		if !s.allow(it.MemberID) {
			held = true
			continue
		}
		claimed, err := s.svc.ClaimOutbox(ctx, it)
		if err != nil {
			s.log.Error("cannot record a delivery attempt; reminders wait until the database accepts writes", "err", err)
			return true
		}
		if !claimed {
			if it.Attempts >= app.MaxAttempts {
				// Its last attempt was claimed but its outcome never
				// recorded: give it up rather than read it every second.
				_ = s.svc.MarkFailed(ctx, it, errors.New("out of attempts"))
			}
			continue // delivered, cancelled or claimed meanwhile
		}
		s.count(it.MemberID)
		err = s.deliver.Deliver(ctx, it)
		var mark error
		switch {
		case errors.Is(err, app.ErrNoDestination):
			mark = s.svc.MarkUndeliverable(ctx, it, err)
		case errors.Is(err, app.ErrObsolete):
			mark = s.svc.MarkObsolete(ctx, it)
		case err != nil:
			s.log.Warn("delivery failed, will retry", "kind", it.Kind, "charge", it.ChargeID, "attempt", it.Attempts+1, "err", err)
			mark = s.svc.MarkFailed(ctx, it, err)
		default:
			mark = s.svc.MarkDelivered(ctx, it.ID)
		}
		if mark != nil {
			// The claim already moved the item to its retry time, so it is
			// not sent again before then.
			s.log.Error("recording a delivery failed", "kind", it.Kind, "charge", it.ChargeID, "err", mark)
			held = true
		}
	}
	return held
}

// allow reports whether member may get one more delivery this hour.
func (s *Scheduler) allow(member string) bool {
	now := s.svc.Now()
	kept := s.recent[member][:0]
	for _, at := range s.recent[member] {
		if now.Sub(at) < time.Hour {
			kept = append(kept, at)
		}
	}
	s.recent[member] = kept
	if s.MaxPerHour <= 0 || len(kept) < s.MaxPerHour {
		return true
	}
	if now.Sub(s.warned[member]) >= time.Hour {
		s.warned[member] = now
		s.log.Error("a member reached the hourly limit of reminders; the rest wait", "member", member, "limit", s.MaxPerHour)
	}
	return false
}

func (s *Scheduler) count(member string) { s.recent[member] = append(s.recent[member], s.svc.Now()) }
