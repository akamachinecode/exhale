# Changelog

## [0.7.2](https://github.com/akamachinecode/exhale/compare/v0.7.1...v0.7.2) (2026-12-20)


### Bug Fixes

* **deps:** Go 1.27.5 and patched build tools ([9f959a4](https://github.com/akamachinecode/exhale/commit/9f959a4a5abea59bef484ec1981255304ad49527))
* **scheduler:** never resend a reminder the database could not record ([ca7b4ad](https://github.com/akamachinecode/exhale/commit/ca7b4adbe0775d3102d7881aad911d82e9dd0c9d))
* **scheduler:** never resend a reminder the database could not record ([b851f14](https://github.com/akamachinecode/exhale/commit/b851f14ed559b73659781001fd76d7669efdb25f))

## [0.7.1](https://github.com/akamachinecode/exhale/compare/v0.7.0...v0.7.1) (2026-11-18)


### Bug Fixes

* **window:** reopen after an update only once the server is back ([#35](https://github.com/akamachinecode/exhale/issues/35)) ([eaa8731](https://github.com/akamachinecode/exhale/commit/eaa87312473074960262ca3a518c8499f0438944))

## [0.7.0](https://github.com/akamachinecode/exhale/compare/v0.6.0...v0.7.0) (2026-11-17)


### Features

* **charges:** every charge shows its renewal date and the day it was paid ([#33](https://github.com/akamachinecode/exhale/issues/33)) ([e51f48a](https://github.com/akamachinecode/exhale/commit/e51f48a002f79479fac0d7e7049dc5e9c9b62ae4))

## [0.6.0](https://github.com/akamachinecode/exhale/compare/v0.5.0...v0.6.0) (2026-11-17)


### Features

* **charges:** paid on another day, and a warning before a cycle is lost ([#30](https://github.com/akamachinecode/exhale/issues/30)) ([e1abf8c](https://github.com/akamachinecode/exhale/commit/e1abf8c222461f80d1576204cddc51d791df74f1))

## [0.5.0](https://github.com/akamachinecode/exhale/compare/v0.4.0...v0.5.0) (2026-11-12)


### Features

* **site:** every download on the website, new screenshots, light and dark ([#24](https://github.com/akamachinecode/exhale/issues/24)) ([16ccb71](https://github.com/akamachinecode/exhale/commit/16ccb7179fe8d71ab86803de1b0c682b9eabc875))
* **update:** update Exhale with one click from the web ([#26](https://github.com/akamachinecode/exhale/issues/26)) ([e7a4a31](https://github.com/akamachinecode/exhale/commit/e7a4a31d8fdedb050e88059255b88bcdf531e4a0))

## [0.4.0](https://github.com/akamachinecode/exhale/compare/v0.3.0...v0.4.0) (2026-11-12)


### Features

* **desktop:** a menu bar icon, and keeping a closed laptop awake for a while ([#22](https://github.com/akamachinecode/exhale/issues/22)) ([f76e57e](https://github.com/akamachinecode/exhale/commit/f76e57e880ee38320c7ae16c2075eaddef85b664))
* **docs:** a documentation site on GitHub Pages, next to the download page ([#19](https://github.com/akamachinecode/exhale/issues/19)) ([bf35ce8](https://github.com/akamachinecode/exhale/commit/bf35ce80028a8a4a0a57c9afc9f4b1282529de7b))


### Bug Fixes

* **desktop:** a double click on the title bar fills the screen on a Mac ([#21](https://github.com/akamachinecode/exhale/issues/21)) ([8ec0413](https://github.com/akamachinecode/exhale/commit/8ec0413b8bf0d28b2e8d27f8a991cc277c728062))

## [0.3.0](https://github.com/akamachinecode/exhale/compare/v0.2.0...v0.3.0) (2026-11-11)


### Features

* **desktop:** the window draws its own title bar, with the sidebar on a muted frame ([#17](https://github.com/akamachinecode/exhale/issues/17)) ([c7df56a](https://github.com/akamachinecode/exhale/commit/c7df56a180a2d4e3da11df25c55c26b736985783))

## [0.2.0](https://github.com/akamachinecode/exhale/compare/v0.1.1...v0.2.0) (2026-11-11)


### Features

* **desktop:** Exhale opens in a window of its own, on macOS, Windows and Linux ([#15](https://github.com/akamachinecode/exhale/issues/15)) ([9c6f361](https://github.com/akamachinecode/exhale/commit/9c6f3613d506491bc472af6ccc6fa961c916fb41))

## [0.1.1](https://github.com/akamachinecode/exhale/compare/v0.1.0...v0.1.1) (2026-11-11)


### Bug Fixes

* **release:** install syft, so the release can attach its files ([#13](https://github.com/akamachinecode/exhale/issues/13)) ([2132408](https://github.com/akamachinecode/exhale/commit/213240859278b3ca187f341785ee3edc7ca28213))

## 0.1.0 (2026-11-11)


### Features

* **actions:** add reminders with in-message editing ([35df3eb](https://github.com/akamachinecode/exhale/commit/35df3ebca90a7d94604168d9cedfac9d7866aa50))
* **actions:** app surfaces that live beside the app message ([cc5f834](https://github.com/akamachinecode/exhale/commit/cc5f8345e50489b10bfdc308caa80a5338e2ff34))
* **actions:** billing day and weekend shift in chat ([185b633](https://github.com/akamachinecode/exhale/commit/185b633bde1d7401531252b224f2026d19813f50))
* **agents:** expose every use case over MCP ([18c352a](https://github.com/akamachinecode/exhale/commit/18c352a97424fa682cffea6ea4d19a03c8c42f93))
* **agents:** the briefing shows tags, cheaper plans and bulk undo ([2a0b8d2](https://github.com/akamachinecode/exhale/commit/2a0b8d2af03d9dd6b0b193be8345392df87ca512))
* **api:** add REST API, tokens, SSE and MCP over HTTP ([e2dd890](https://github.com/akamachinecode/exhale/commit/e2dd890dfc0e69ff26a7a022ea73820b5643036b))
* **api:** Ask Exhale, assistant settings and statement import ([2de92d7](https://github.com/akamachinecode/exhale/commit/2de92d7281d378ab36d1909db03a2595b593211c))
* **api:** Slack settings and link endpoints, wired into serve ([a1a31f2](https://github.com/akamachinecode/exhale/commit/a1a31f247006a0a0793cafd1ba632d1dcd75c73d))
* **api:** two-factor step at password sign-in ([ecd3c57](https://github.com/akamachinecode/exhale/commit/ecd3c5714e21701978e75405777d5d0dd2c4835d))
* **app:** add use cases with audit log, dry runs and undo ([fd45514](https://github.com/akamachinecode/exhale/commit/fd45514d976721a9432b49d04edf9e526b26f6a8))
* **app:** billing rules in create, edit, preview, export and import ([58a2dd4](https://github.com/akamachinecode/exhale/commit/58a2dd4aa6e3552e91a4c60f79cbffdf3b82aa78))
* **app:** keep-awake setting, ops and controller ([88f00d0](https://github.com/akamachinecode/exhale/commit/88f00d0c9500e821f523e2daeeece9733ddfc417))
* **app:** match a statement's payments to the expected charges ([21b5ffe](https://github.com/akamachinecode/exhale/commit/21b5ffe4b7585c7f211303c6ce62ff7ee6a1bb24))
* **app:** snooze, repeat until answered, duplicate and card notices ([ee8a290](https://github.com/akamachinecode/exhale/commit/ee8a29043542dd245d55afb61e8703692ce2d365))
* **app:** stopped subscriptions also in the display currency ([d5993ab](https://github.com/akamachinecode/exhale/commit/d5993ab494bef028ba9b6f4a986bf0cec5bb9f21))
* **app:** tags, wider search, bulk changes and another price ([0a600d0](https://github.com/akamachinecode/exhale/commit/0a600d06c66ac3340f763b626fddc2f594691530))
* **assistant:** a bulk change is one card that lists each subscription ([d6c81ee](https://github.com/akamachinecode/exhale/commit/d6c81ee18e93c2a22dd9c801cce10cb94a4c9a93))
* **assistant:** answer plain language through the op catalog ([527623e](https://github.com/akamachinecode/exhale/commit/527623ec8eb1d064a7101281c7df33fa24562be6))
* **assistant:** answer with generated screens ([b636362](https://github.com/akamachinecode/exhale/commit/b636362f6aa4e9ee762731fc74692ad5030a8f3e))
* **assistant:** match imported statements and keep chat reviews ([24386e5](https://github.com/akamachinecode/exhale/commit/24386e5836d95d39d19773b85dafdb1de7cab9b0))
* **assistant:** provider clients for Claude and OpenAI-compatible endpoints ([3c9bfbf](https://github.com/akamachinecode/exhale/commit/3c9bfbfb31ce0854c6a1b3c3f6ba19c63da944c1))
* **assistant:** read statements, screenshots and pasted text ([541e147](https://github.com/akamachinecode/exhale/commit/541e147888bacb63fbd4dbaa10aebe3073dda0f6))
* **assistant:** record tokens and estimated cost of each question ([d77493c](https://github.com/akamachinecode/exhale/commit/d77493c0af7d8a2ea7c93f3ceafa019f9859fd8f))
* **assistant:** stream answers in the web and in Telegram ([f8d46dc](https://github.com/akamachinecode/exhale/commit/f8d46dc1818c923220b1221db481ef14c944ac0f))
* **auth:** add web accounts, sign-in and onboarding ([36ead4d](https://github.com/akamachinecode/exhale/commit/36ead4ded9b979b058072d5b59182e6827d03c09))
* **auth:** sign in with an OpenID Connect provider ([5e5f4d8](https://github.com/akamachinecode/exhale/commit/5e5f4d81f591bd767d4e262bc73ab4530471e057))
* **auth:** TOTP and backup codes ([e86c6de](https://github.com/akamachinecode/exhale/commit/e86c6dee6975edbab3360001ff1a01d37a12c318))
* **awake:** keep the computer awake on macOS, Windows and Linux ([7adc407](https://github.com/akamachinecode/exhale/commit/7adc407ace8abf6e1b7fa5039968568aa566d34f))
* **backup:** daily automatic backups, backup --out and restore ([aff2869](https://github.com/akamachinecode/exhale/commit/aff28693b4b1fca2877c47113d83982c7a002ac4))
* **channels:** email, ntfy and webhook reminders ([50b7c5e](https://github.com/akamachinecode/exhale/commit/50b7c5e2e55d43ac3d5859bbf74e6b8b6bad10b6))
* **chat:** edit tags from Telegram and Slack ([f0f9ce9](https://github.com/akamachinecode/exhale/commit/f0f9ce9d67e88c03814e8acd1168f16e905ab5dc))
* **chat:** import a file sent to the Telegram bot ([f54d6ff](https://github.com/akamachinecode/exhale/commit/f54d6ffc1a66592daba8b3b704c19b1b47bd23bd))
* **chat:** reminders that end in an answer ([e63c197](https://github.com/akamachinecode/exhale/commit/e63c197dfcbc794b3e915de1d074eb411233a875))
* **cli:** add exhale binary with Telegram reminders ([e2db5e3](https://github.com/akamachinecode/exhale/commit/e2db5e347eaa15cd43f7d22f26c4d46001ba4d52))
* **cli:** exhale user reset-2fa ([b414b54](https://github.com/akamachinecode/exhale/commit/b414b54ee38df96dda346e804d13310ce456f956))
* **desktop:** open Exhale from an installed app and start it at login ([48147a0](https://github.com/akamachinecode/exhale/commit/48147a0cd4c2d9eb356f4ecf815417479949379b))
* **engine:** add billing recurrence engine with civil dates ([384fbfe](https://github.com/akamachinecode/exhale/commit/384fbfee9c4c0ee933e0d48fab1845303eedc0cd))
* **engine:** weekday-of-month rules and weekend shifts ([6b1c0e4](https://github.com/akamachinecode/exhale/commit/6b1c0e422152bf69c6517a2c698a5f70894a8792))
* Exhale foundation — engine, web, Telegram app, accounts and onboarding ([c6cd065](https://github.com/akamachinecode/exhale/commit/c6cd0651a7d5cf60abbc6f110367f107ef7340dc))
* first version features (v1 roadmap) ([a3ef7b7](https://github.com/akamachinecode/exhale/commit/a3ef7b7f51a3a9a775748324c420b41d3f15b1bb))
* free trials, notice periods, manual renewals and contract details ([86b4fa2](https://github.com/akamachinecode/exhale/commit/86b4fa29ffd6184c3a024c5625e2274aba269f3d))
* **fx:** convert spend to the main currency with ECB rates ([93323be](https://github.com/akamachinecode/exhale/commit/93323be6d6b89546563753485405ecde8d80c7e7))
* guided onboarding on home, own Telegram bot from the web, new look ([9b6074d](https://github.com/akamachinecode/exhale/commit/9b6074d305c4fb41db2a08102fdbf951be54c115))
* **i18n:** let each person choose their own language ([28ae66a](https://github.com/akamachinecode/exhale/commit/28ae66a902af3d9987ca651c4a92f03ac6f62117))
* **importer:** find recurring charges in a bank export ([f67ae42](https://github.com/akamachinecode/exhale/commit/f67ae425513b5ac319f8b55f536c9549183c076f))
* **importer:** read statements as text and text PDFs without a model ([729ce69](https://github.com/akamachinecode/exhale/commit/729ce692d78148a4976c3bbf75398c4d1e3bccb9))
* **install:** add scripts/install.sh for Linux without a package manager ([37b03a0](https://github.com/akamachinecode/exhale/commit/37b03a080fad7ecea03ff70c02ff2ae27af37ddf))
* **install:** desktop installers for macOS, Windows and Linux, and a download page ([074ebf6](https://github.com/akamachinecode/exhale/commit/074ebf66cfaad9b1e32a0f2b372ef5f919312497))
* **install:** Exhale.dmg, Exhale-Setup.exe and packages that start ([d0ffda3](https://github.com/akamachinecode/exhale/commit/d0ffda39339e6a87efbb81db83fd324931a7a518))
* keep this computer awake ([f9d7489](https://github.com/akamachinecode/exhale/commit/f9d74895abc856b42242397cf4ea872100378db5))
* **money:** add exact money type on bojanz/currency ([d9515c4](https://github.com/akamachinecode/exhale/commit/d9515c4b5b829c63928819423b078b0d8ca52276))
* **netguard:** guard requests to user-chosen addresses against SSRF ([c46be5a](https://github.com/akamachinecode/exhale/commit/c46be5a2bac69686b8d60c383ec5b848e1914ce2))
* **notifications:** web push as a reminder channel with action buttons ([88f4ae3](https://github.com/akamachinecode/exhale/commit/88f4ae3a1918ae0edce0a5524533e2fc4aa81ec2))
* **oauth:** advertise offline_access to clients ([b4876ee](https://github.com/akamachinecode/exhale/commit/b4876ee0458f1dee29a4edd5fefff21060eab1ed))
* **oauth:** remote MCP with OAuth 2.1 ([5460ec4](https://github.com/akamachinecode/exhale/commit/5460ec446ca6349e9f196f699a5bc35317af075f))
* own logos and documents on subscriptions, read contract terms ([2ea4193](https://github.com/akamachinecode/exhale/commit/2ea4193c5c9f4cd4180f70fc1ea0e7d5dc2ca679))
* price history, real spend, cost sharing, audit, import/export and calendar feed ([216aaf0](https://github.com/akamachinecode/exhale/commit/216aaf0057613b9c2b684796a311858f2b9b573f))
* reminder log, and managing who shares an Exhale ([75dcbd7](https://github.com/akamachinecode/exhale/commit/75dcbd7aca1e46055de0e30f1fba67d8a77c91ce))
* reminders and the in-chat app in Spanish ([c4e55fb](https://github.com/akamachinecode/exhale/commit/c4e55fb3a4b4a3668fb6fd45adfe0ada19e152d0))
* say when reminders are not arriving ([53044c0](https://github.com/akamachinecode/exhale/commit/53044c03ef6d14901cf3cf8da8e3b8ff7e2b0f28))
* simpler bot setup, one-button Claude, invites through Telegram ([9943b9b](https://github.com/akamachinecode/exhale/commit/9943b9b55306b0cca9126475b4c29c2636c8b7dd))
* **site:** a download page ([28cdc45](https://github.com/akamachinecode/exhale/commit/28cdc459493b60ce71726bd6dbacc71a4132918a))
* **slack:** Block Kit adapter over Socket Mode ([d40a632](https://github.com/akamachinecode/exhale/commit/d40a6321ea0ca7c3e33b57014524fdbc2df12c49))
* **slack:** manager with hot-swappable tokens, app manifest and team channel ([d4f5ecb](https://github.com/akamachinecode/exhale/commit/d4f5ecb4e119c11ca91479a594e11a93ca92a239))
* **store:** add domain model and SQLite store ([3c76437](https://github.com/akamachinecode/exhale/commit/3c7643738c84907ced3a899430c525752f1137b5))
* **store:** outbox refs, repeat settings and dismissed findings ([19631e9](https://github.com/akamachinecode/exhale/commit/19631e91f9fb182476cdf2a02466850dcf86f065))
* **store:** tables for two-factor sign-in ([c4cab3b](https://github.com/akamachinecode/exhale/commit/c4cab3bf8cfdc67183dc9d80c05e5885cba8b9cf))
* **telegram:** plain language in chat ([59d28ea](https://github.com/akamachinecode/exhale/commit/59d28ea0da2dcfaf8ea71405178e83178d2d8a59))
* **telegram:** run everything from chat ([976e49b](https://github.com/akamachinecode/exhale/commit/976e49bcd75fbcdbd6dacaaa0be6358b6123d4bd))
* **telegram:** turn the home message into an app ([5c2ab5e](https://github.com/akamachinecode/exhale/commit/5c2ab5e62fa12cdaa507a9af2db62caab098109e))
* translatable service errors and assistant cards ([4013aae](https://github.com/akamachinecode/exhale/commit/4013aae315febfa0d443f6599a4bf7adb9bf4f4b))
* **web:** 257 bundled brand marks, loaded lazily, and uploaded logos ([273bb50](https://github.com/akamachinecode/exhale/commit/273bb50cbd91b942596e154769834710da95a258))
* **web:** add totals, sorting and spend breakdowns ([c11c69b](https://github.com/akamachinecode/exhale/commit/c11c69b9aadf244656b05b29159d9381f32564b0))
* **web:** add web UI embedded in the binary ([4b1f2db](https://github.com/akamachinecode/exhale/commit/4b1f2db13fa1e07acba4439d74bf38805a4f62c6))
* **web:** ask again, move a card's subscriptions, duplicates that are fine ([6c9750b](https://github.com/akamachinecode/exhale/commit/6c9750bc27ff055b005258d6a90eb30dac11bfb9))
* **web:** Ask Exhale, assistant settings and statement import ([d0ceb88](https://github.com/akamachinecode/exhale/commit/d0ceb88087ddb9b72b425e9e53423fe16d4e0f26))
* **web:** choose the billing day and the weekend shift ([9c36b78](https://github.com/akamachinecode/exhale/commit/9c36b789efe04db01bdc6c15f4678d9c4ed59a3a))
* **web:** consent screen and connected apps for remote MCP ([a8d9695](https://github.com/akamachinecode/exhale/commit/a8d969581056259477a3049e6f5d04e973a7aecf))
* **web:** documents on the subscription page, own logo, read dates ([2df5841](https://github.com/akamachinecode/exhale/commit/2df5841bf9b0a8adc26ebe1b6d0cc640818af07a))
* **web:** edit subscriptions, insights, check-up, import and export ([0241d80](https://github.com/akamachinecode/exhale/commit/0241d800ab4a39592890ff1c2aff5595be9d71f2))
* **web:** filter subscriptions by category and payment method ([5fe97d5](https://github.com/akamachinecode/exhale/commit/5fe97d5d8414480c930beea9728bbe9b68ea251a))
* **web:** fix phone layout, label due actions, bundle brand logos ([0dafcd3](https://github.com/akamachinecode/exhale/commit/0dafcd39b39adc5274375f27465947bc17149962))
* **web:** follow the person's language once signed in ([3ea348e](https://github.com/akamachinecode/exhale/commit/3ea348e23d26ae1c3c048d437084e97acb750904))
* **web:** installable as an app on phones and desktops ([490e483](https://github.com/akamachinecode/exhale/commit/490e483444cafd6d190d3b13b84470c025a3d061))
* **web:** keep this computer awake from Settings ([c3a9c02](https://github.com/akamachinecode/exhale/commit/c3a9c027d9caa8d667aff51afae8cb2a63db7efa))
* **web:** one navigation at every width, with a dock on phones ([52e4eed](https://github.com/akamachinecode/exhale/commit/52e4eed312a14380a142cd0763f45b68359f560a))
* **web:** one navigation at every width, with a dock on phones ([3a8aec3](https://github.com/akamachinecode/exhale/commit/3a8aec3796ea9994ed30d8b68ddf6125238daf05))
* **web:** push notifications in Settings, with a service worker ([fda24d5](https://github.com/akamachinecode/exhale/commit/fda24d51b80a4978c6fe010c5a0a4654220f52d6))
* **webpush:** encryption, VAPID and action tokens on the standard library ([b78d569](https://github.com/akamachinecode/exhale/commit/b78d569e419e466c07baafaac184ad8b7327f077))
* **web:** review statement matches and imports sent from chat ([9fd02d1](https://github.com/akamachinecode/exhale/commit/9fd02d1defb9f4fd9fcfc1a87a4a31e4319633be))
* **web:** search, tags, duplicate, bulk edit and the other price ([d6e0513](https://github.com/akamachinecode/exhale/commit/d6e0513266a0f8c4f439581c87276806eabcae4f))
* **web:** set up email, ntfy and webhook reminders in Settings ([724c79d](https://github.com/akamachinecode/exhale/commit/724c79d472ccc519bd18156eec2d45bc91e2cca3))
* **web:** Settings in tabs ([80395d7](https://github.com/akamachinecode/exhale/commit/80395d78ead6dac990cf9a9327aff88479698a60))
* **web:** Slack section in Settings ([700b3d1](https://github.com/akamachinecode/exhale/commit/700b3d13f560e511ab0f96449dcecda7363530a4))
* **web:** the web UI in Spanish ([1684274](https://github.com/akamachinecode/exhale/commit/168427421558c8b7389f947aa06f822665ab2e95))
* **web:** two-factor sign-in ([7302a94](https://github.com/akamachinecode/exhale/commit/7302a9424aca44d96c72b7b3bba1f3562030c880))


### Bug Fixes

* **assistant:** keep member emails home and never make a button wait ([ada00fb](https://github.com/akamachinecode/exhale/commit/ada00fbe7c4e2160fc45d6c9d88bc7d0bdfb066c))
* **auth:** keep a valid setup code across server restarts ([9d1e8e0](https://github.com/akamachinecode/exhale/commit/9d1e8e024a7e714c593b388e7973e722245f35a0))
* **deps:** bump go-jose to v4.1.6 ([125c578](https://github.com/akamachinecode/exhale/commit/125c5785cb0ccad2ecc29de543246442b7c5d543))
* **docker:** image that builds with goreleaser and can write its volume ([da3c2a6](https://github.com/akamachinecode/exhale/commit/da3c2a6d9a943f26329259320c414716601bf001))
* **oauth:** reconnecting an app replaces its earlier connection ([cf23c12](https://github.com/akamachinecode/exhale/commit/cf23c120e676eee8190f7e9cce0128e31db0b25d))
* **site:** build the Linux package links from a fixed list ([1b7e183](https://github.com/akamachinecode/exhale/commit/1b7e183470d2118845f80095c0e0a973cb350ffc))
* **site:** translate the page without reading its HTML back ([548ec12](https://github.com/akamachinecode/exhale/commit/548ec1215cd758f4e97b4d2dc2b9d9b965cb2aaa))
* **slack:** keep Undo on a channel message pressed by a member ([43963c6](https://github.com/akamachinecode/exhale/commit/43963c66ebc1724e233f915353c44771243102e2))
* **web:** no badge icon on push notifications ([6bad08d](https://github.com/akamachinecode/exhale/commit/6bad08d0baa6c8205c68176eaa650c4d069f3225))
* **web:** show the Claude command when the clipboard is out of reach ([1f5b97a](https://github.com/akamachinecode/exhale/commit/1f5b97a6386fa7140a8e9a48f8ca156a9f9dd2b1))
