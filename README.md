# Hearsay

Speak your language, and the other person reads and hears it in theirs.

Hearsay is a voice interpreter for people who don't share a language. [Earshot](https://github.com/brennanMKE/Earshot) writes down what someone says, a language model translates it, and [Mouthpiece](https://github.com/brennanMKE/Mouthpiece) says it aloud. The voice is computer-generated.

**Status:** early. It can translate text, but there is no voice and no page yet. See the [plan](docs/plan.md) and the [issues](issues/Issues.md).

## Measure a translation model

`go run ./cmd/measure -model <name>` sends made-up sentences to an OpenAI-compatible server and reports the time and the mistakes. The server is LM Studio on this computer unless you give `-url`. If it needs a token, put it in `HEARSAY_MODEL_TOKEN`.
