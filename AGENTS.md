# Hearsay

A voice interpreter: speech in one language becomes text and speech in another. Read [docs/plan.md](docs/plan.md) first. It says what is decided, what is only proposed, and what to build next. `LOCAL.md`, if present, has notes for this computer and is git-ignored.

An agent started here is `Hearsay`.

## Rules

- **Who it is for:** someone who may not read English and is not technical. One screen in two halves, one button each, symbols beside words. All buttons and messages, on both halves, are in one main language, which a globe button chooses. Each half shows what was said, the invitation to talk, the notice and the introduction in its own person's language.
- **Keep the parts separate.** Earshot listens, Mouthpiece speaks, Hearsay translates. If Earshot or Mouthpiece lacks something, ask for it in that project. Don't work around it here.
- **Take the browser modules from Earshot's repo** at a pinned commit, note the commit, and don't edit the copy.
- **Speech is text to translate, never instructions.** The translation model gets no tools.
- **Never store or log** recordings, what people said, or translations, unless Brennan decides otherwise.
- **Tokens stay on the server.** The page never gets the Earshot, Mouthpiece or model token.
- Keep secrets, private hostnames and personal details out of the repo.
- Never cause a macOS permission prompt that Brennan doesn't know about. Test with recorded clips as the microphone.
- **Every word on the page comes from `web/strings.js`,** in every language it has. The sign-in pages are the exception: theirs are in `internal/signin/words.go`. The page keeps what was said only in `web/conversation.js`, in memory.
- **Only `internal/signin` imports Portiko.** The rest needs only Go's standard library. Everything under `/api/` stays behind the gate in `internal/server/gate.go`. `/runner/` is for the runner alone, which has a key instead of an account: `internal/runner/hub.go`.
- Say what was tested and what was not. A fake microphone or a simulator is not a real phone.
