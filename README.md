# Hearsay

Speak your language, and the other person reads and hears it in theirs.

Hearsay is a voice interpreter for people who don't share a language. [Earshot](https://github.com/brennanMKE/Earshot) writes down what someone says, a language model translates it, and [Mouthpiece](https://github.com/brennanMKE/Mouthpiece) says it aloud. The voice is computer-generated.

**Status:** early. It can take a recording to a spoken translation on the command line. There is a server and a page in two halves with one button each. The page writes down what each person says, but doesn't translate it yet. See the [plan](docs/plan.md) and the [issues](issues/Issues.md).

## Run the server

`go run ./cmd/hearsay` serves the page at `http://127.0.0.1:8790`. It uses the servers in the [settings](#settings).

The first time, each person taps their language. A link can choose both, the top half first: `http://127.0.0.1:8790/?languages=es-en`. The phone remembers the two languages, and that the notice was accepted, and nothing else.

Before the first conversation, a notice says in both languages that Hearsay saves nothing, that it makes mistakes, and that the voice is a computer. If a translator in the settings is not on this computer or a private network, the notice also says that the words are sent to a company. The information symbol opens it again.

- `-addr` changes the address. Keep it on this computer, with an HTTPS proxy in front for phones.
- `-host hearsay.example.com` is the name that people open. Other names are refused. The proxy must pass on the `Host` header unchanged.
- **Sign-in is off unless you [configure it](#sign-in).** Without it, whoever can reach the address can use Hearsay, so keep it on a private network.
- `-require-sign-in` stops it from starting without sign-in. Use it wherever strangers could reach the address.
- It never logs or stores what people say, the translations or the sound.

### Sign-in

The phone's owner signs in through [Portiko](https://github.com/Kolonnade/Portiko), and the other person doesn't need to. Only listed accounts can use Hearsay. Set all of these environment variables, or none:

| Variable | Value |
|---|---|
| `PORTIKO_ISSUER` | The accounts server, such as `https://accounts.example.com` |
| `PORTIKO_CLIENT_ID`, `PORTIKO_CLIENT_SECRET` | From registering Hearsay there |
| `PORTIKO_CRYPTO_KEY` | From `openssl rand -hex 32`. It protects the cookies during a sign-in |
| `BASE_URL` | What people open, such as `https://hearsay.example.com`. It needs no `-host` |
| `HEARSAY_ALLOWED_ACCOUNTS` | Account IDs, which start with `usr_`, separated by commas. Empty means nobody |

- Register `<BASE_URL>/auth/callback` as the redirect address, `<BASE_URL>/auth/sign-in` as the one after signing out, and `<BASE_URL>/auth/backchannel` for sign-outs at the accounts server.
- If one is missing or malformed, Hearsay doesn't start and names it.
- To find an account's ID, sign in with it: the page that refuses it shows the ID.
- A change to the list counts after a restart. A restart also signs everybody out.
- `/auth/sign-out` signs out.

An account can send 120 requests at once and then one a second. Everybody together can send twice that. Without sign-in, only the second limit counts. It limits speed, not what a day costs: set a spending limit with the translation service too.

## Interpret a recording

`go run ./cmd/interpret -from es -to en clip.wav` writes down what was said, translates it, speaks the translation, and reports how long each step took. It uses the servers in the [settings](#settings).

- Give several recordings to get a table of times. WAV with 16-bit samples works with every Earshot. A recording can be up to 4 MiB, about 2 minutes.
- Without `-from`, Earshot detects the language. Without `-to`, it is English.
- The words are only printed, and the sound is thrown away. `-save <folder>` keeps the sound there.

## Measure a translation model

`go run ./cmd/measure -model <name>` sends made-up sentences to an OpenAI-compatible server and reports the time and the mistakes. The server is LM Studio on this computer unless you give `-url`. If it needs a token, put it in `HEARSAY_MODEL_TOKEN`.

For a Claude model, add `-anthropic`, as in `go run ./cmd/measure -anthropic -model claude-haiku-5-5`, with an API key in `HEARSAY_MODEL_TOKEN`. This costs money, and it stops at the first error.

## Settings

Hearsay reads its servers from `settings.json`, in `~/Library/Application Support/Hearsay` on a Mac, or from the file that `HEARSAY_SETTINGS` names. Start with a copy of [settings.example.json](settings.example.json). Servers of each kind are tried in order.

- The file never holds a token. `token_file` names a file that holds only the token, and `token_env` names an environment variable. A relative path starts at the folder of the settings file.
- A translator is an OpenAI-compatible server, or Anthropic's API if it has `"kind": "anthropic"`. That kind needs an API key, limited to one workspace.
- Other users must not be able to read a token file: `chmod 600 earshot.token`.
- Addresses need `https://`. Plain `http://` is allowed for this computer, private network addresses, and Tailscale, which encrypts the traffic itself.

## License

MIT. See [LICENSE](LICENSE).
