# App Privacy answers: 推老师 TuiLaoShi 1.0.0

The answers for App Store Connect's App Privacy section, worked out from the
code: the iPhone app (ios/App), its Go engine (mobile/, internal/remote) and
the server (web/). They match ios/App/PrivacyInfo.xcprivacy. Clint confirms
them before submitting.

## What reaches the server, and when

Nothing reaches the server until the learner signs in with Apple in Settings.
Without signing in, study works offline and nothing is collected.

After signing in, the iPhone calls these routes on https://tuilaoshi.vercel.app:

| Route | Sends | Kept |
|---|---|---|
| `POST /api/auth/apple` | Apple's identity token and the device label `iphone` | `accounts`: the Apple user id and the verified email, only when the invite list (`ALLOW_LIST`) names that email; any other email is dropped. Any Apple account is admitted. |
| `PUT /api/sync/iphone`, `GET /api/sync` | The study progress export | `device_exports`: the Apple user id, the device label, the export files, the time of the upload. Kept until deleted. |
| `POST /api/pair` | Only the session token | `pair_codes`: a 6-digit code, the Apple user id and the device label, for 10 minutes; the row is deleted a day after it expires. |
| `POST /api/claude` | A prompt: what the learner wrote or the talk so far, with the study words and game details the feature needs | Nothing of the prompt or the reply. A count of calls per Apple user id per day. Invited accounts only. |
| `GET /api/content/...` | Only the session token | Nothing. Invited accounts only. |
| `DELETE /api/account` | Only the session token | Deletes what the routes above kept. `token_versions`: the Apple user id and a number that goes up with each deletion, kept afterwards so that tokens issued before it stay refused. |

The study progress export holds: review schedules (`schedules.yaml`), every
answer with its time and rating (`reviews.csv`), and the game's other docs
(the journey, saves, settings, study bookkeeping). Never anything under the
wiki's `private/` folder; the server refuses those paths.

`POST /api/claude` relays prompts to Anthropic's API and streams the reply
back. It keeps neither and never logs them. Anthropic may keep API data for a
time under its commercial terms, so the prompts count as collected, under
"Other User Content" below.

The Mac game's pairing claim (`POST /api/pair/claim`) counts attempts per IP
address per hour against guessing. The iPhone never calls it.

## Data types

| Apple's data type | Collected? | Linked to the user | Tracking | Purpose |
|---|---|---|---|---|
| Contact Info: Name | No | | | Sign in with Apple asks only for email, not name. |
| Contact Info: Email Address | **Yes** | **Yes** | No | **App Functionality**: kept for an account the invite list names by email, so its other devices are recognised. Anyone else's is read at sign-in and dropped. |
| Contact Info: everything else | No | | | |
| Health and Fitness | No | | | |
| Financial Info | No | | | |
| Location | No | | | |
| Sensitive Info | No | | | |
| Contacts | No | | | |
| User Content: Audio Data | No | | | Shadowing uses the microphone and Apple's speech recognition (on the device where it can). The app sends no audio to its server. Audio Apple's framework sends to Apple is not the developer's collection. |
| User Content: Other User Content | **Yes** | **Yes** | No | **App Functionality**: the study progress export, synced between the learner's devices, and what an invited account sends to Claude. |
| User Content: emails, messages, photos, video, gameplay content, customer support | No | | | |
| Browsing History, Search History | No | | | |
| Identifiers: User ID | **Yes** | **Yes** | No | **App Functionality**: the Apple user id is the account key for sync and pairing. |
| Identifiers: Device ID | No | | | The device label is the fixed word `iphone`, the same on every iPhone; it tells the learner's own devices apart, and identifies nothing. |
| Purchases | No | | | |
| Usage Data: Product Interaction | No | | | Review answers are part of the progress export above, the learner's own study record, not analytics. Nothing else about use is recorded. |
| Usage Data: Advertising Data, Other Usage Data | No | | | |
| Diagnostics: Crash Data, Performance Data, Other | No | | | No crash reporter or analytics SDK. The app's crash log stays on the device. |
| Surroundings, Body | No | | | |
| Other Data | No | | | |

So in App Store Connect: "Yes, we collect data", then **Email Address**,
**User ID** and **Other User Content**, each: used for App Functionality, linked to the user's
identity, not used for tracking.

## Tracking

None. No advertising, no analytics, no third-party SDK, no data broker. The
manifest says `NSPrivacyTracking` false with no tracking domains.

## Third parties that handle the data

- Vercel runs the server (and keeps its own request logs).
- Neon hosts the Postgres database.
- Anthropic receives the Claude prompts relayed from the iPhone, under its
  commercial API terms. (The Mac game uses the learner's own API key and
  doesn't go through the server for Claude.)
- Apple, for Sign in with Apple and speech recognition.
