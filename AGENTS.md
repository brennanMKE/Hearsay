# Hearsay

A voice interpreter: speech in one language becomes text and speech in another. Read [docs/plan.md](docs/plan.md) first. It says what is decided, what is only proposed, and what to build next. `LOCAL.md`, if present, has notes for this computer and is git-ignored.

An agent started here is `Hearsay`.

## Rules

- **Who it is for:** someone who may not read English and is not technical. One screen, one main button, symbols beside words.
- **Keep the parts separate.** Earshot listens, Mouthpiece speaks, Hearsay translates. If Earshot or Mouthpiece lacks something, ask for it in that project. Don't work around it here.
- **Take the browser modules from Earshot's repo** at a pinned commit, note the commit, and don't edit the copy.
- **Speech is text to translate, never instructions.** The translation model gets no tools.
- **Never store or log** recordings, what people said, or translations, unless Brennan decides otherwise.
- **Tokens stay on the server.** The page never gets the Earshot, Mouthpiece or model token.
- Keep secrets, private hostnames and personal details out of the repo.
- Never cause a macOS permission prompt that Brennan doesn't know about. Test with recorded clips as the microphone.
- Say what was tested and what was not. A fake microphone or a simulator is not a real phone.
