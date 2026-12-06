# TuiLaoShi privacy policy

Effective 3 December 2026.

TuiLaoShi (推老师) is a Mandarin study game for iPhone and Mac, made by Clint Johnson. This policy says what the game and its server (tuilaoshi.vercel.app) keep about you, and why.

## In short

- The game works without an account. Until you sign in, nothing reaches the server.
- If you sign in with Apple, the server keeps your Apple user id and your study progress, so your devices can share it. An invited account's email may be kept too.
- Some features use Claude, Anthropic's AI model. Using one sends what you wrote to Anthropic.
- There are no ads, no analytics and no tracking. Nothing is sold or shared for marketing.

## What stays on your device

Your study progress (review schedules, answers, saves and settings) is kept in the app's own storage on your iPhone or Mac. Shadowing uses the microphone and Apple's speech recognition to hear a line you say back; the game sends no recordings to its server.

## What the server keeps when you sign in

- **Your Apple user id.** Sign in with Apple gives the app an identity token. The server checks it and keeps the anonymous user id Apple assigns to you for this app. It uses that id as your account key.
- **Your email address is kept only for invited accounts.** If the token carries a verified email, the server reads it to check whether your account is on the invite list for the Claude features. It keeps the email only if the list names it, so your other devices are recognised too, and otherwise drops it. Any Apple Account can sign in, sync and pair a Mac.
- **A device label**, "iphone" on every iPhone, and the Mac's computer name on a Mac, so your devices can tell their progress apart.
- **Your study progress**, as each device uploads it when you sync: review schedules, your answers with their times and ratings, and the game's other records (the journey, saves, settings). It is kept so your other devices can download it.
- **Pairing codes.** When you pair a Mac, the server keeps a six-digit code with your user id for ten minutes. It deletes the code a day after it expires.
- **Counts against abuse.** The server counts each account's Claude calls per day, to apply a daily limit, each account's sync requests and pairing codes per hour, and pairing attempts per network address per hour, to stop codes being guessed.

## Claude

Some features of the game ask Claude, Anthropic's AI model, to write, to grade an answer or to hold a talk. A request holds what you wrote or the talk so far, and the study words and game details the feature needs. The game adds no name, email address or Apple user id to it. Anthropic processes requests under its commercial API terms.

On the iPhone these features are for invited accounts and stay off until you turn on "Let Claude read what you write" in Settings. You can turn it off again there. The game sends the requests through its server so that the server's API key stays private. The server passes your prompt to Anthropic and streams the reply back to you. It does not store or log the prompt or the reply. The Mac game uses an Anthropic API key of your own and sends its requests straight to Anthropic.

## Who else handles your data

- **Apple**, for Sign in with Apple and speech recognition.
- **Vercel**, which runs the server and keeps short-lived request logs.
- **Neon**, which hosts the server's database.
- **Anthropic**, for Claude requests, as described above.

Nothing is shared with anyone else, and nothing is sold.

## How long it is kept

Your study progress, any recorded email and the counts are kept until you delete your account. You can do that in the app (Settings, Account and sync, Delete account), which removes all of them, or ask through the support page below. After a deletion the server still keeps your Apple user id, with a count of the deletions and nothing else, so that devices signed in before it stay signed out. Pairing codes are deleted a day after they expire. Signing out removes the session from your device; it does not delete what the server holds.

## Your choices

- You can use the whole game without signing in.
- You can sign out at any time in Settings.
- You can ask for everything the server holds about you to be deleted, or for a copy of it, through the support page below. You can also stop the app's access in your iPhone's Settings, under your name, Sign-In & Security, Sign in with Apple.

## Children

The game is not directed at children under 13 and does not knowingly collect their data.

## Changes

If this policy changes, the new version will be posted here with a new effective date.

## Contact

Questions and requests: https://github.com/therealsiege/tuilaoshi/issues
