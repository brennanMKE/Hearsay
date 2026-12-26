# Hearsay

Speak your language, and the other person reads and hears it in theirs.

Hearsay is a voice interpreter for people who don't share a language. [Earshot](https://github.com/brennanMKE/Earshot) writes down what someone says, a language model translates it, and [Mouthpiece](https://github.com/brennanMKE/Mouthpiece) says it aloud. The voice is computer-generated.

**Status:** early. It can translate text, but there is no voice and no page yet. See the [plan](docs/plan.md) and the [issues](issues/Issues.md).

## Measure a translation model

`go run ./cmd/measure -model <name>` sends made-up sentences to an OpenAI-compatible server and reports the time and the mistakes. The server is LM Studio on this computer unless you give `-url`. If it needs a token, put it in `HEARSAY_MODEL_TOKEN`.

For a Claude model, add `-anthropic`, as in `go run ./cmd/measure -anthropic -model claude-haiku-5-5`, with an API key in `HEARSAY_MODEL_TOKEN`. This costs money, and it stops at the first error.

## Settings

Hearsay reads its servers from `settings.json`, in `~/Library/Application Support/Hearsay` on a Mac, or from the file that `HEARSAY_SETTINGS` names. Start with a copy of [settings.example.json](settings.example.json). Servers of each kind are tried in order.

- The file never holds a token. `token_file` names a file that holds only the token, and `token_env` names an environment variable. A relative path starts at the folder of the settings file.
- A translator is an OpenAI-compatible server, or Anthropic's API if it has `"kind": "anthropic"`. That kind needs an API key, limited to one workspace.
- Other users must not be able to read a token file: `chmod 600 earshot.token`.
- Addresses need `https://`. Plain `http://` is allowed for this computer, private network addresses, and Tailscale, which encrypts the traffic itself.
