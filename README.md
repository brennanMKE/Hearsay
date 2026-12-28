# Hearsay

Speak your language, and the other person reads and hears it in theirs.

Hearsay is a voice interpreter for people who don't share a language. [Earshot](https://github.com/brennanMKE/Earshot) writes down what someone says, a language model translates it, and [Mouthpiece](https://github.com/brennanMKE/Mouthpiece) says it aloud. The voice is computer-generated.

**Status:** early. It can take a recording to a spoken translation on the command line. There is a server and a page in two halves with one button each. The page writes down what each person says, translates it, speaks it, and says what went wrong. People can cross out a sentence or correct it by typing. But nobody has tried it on a real phone yet. See the [plan](docs/plan.md) and the [issues](issues/Issues.md).

## Run the server

`go run ./cmd/hearsay` serves the page at `http://127.0.0.1:8790`. It uses the servers in the [settings](#settings).

The first time, each person taps their language. A link can choose both, the top half first: `http://127.0.0.1:8790/?languages=es-en`. All buttons and messages are in one main language, at first the phone's. The globe button chooses another. The phone remembers the two languages, the main one if somebody chose it, that the notice was accepted and whether the top half is turned around, and nothing else.

Before the first conversation, a notice says in both languages that the phone translates, that Hearsay saves nothing, that it makes mistakes, and that the voice is a computer. If a translator in the settings is not on this computer or a private network, the notice also says that the words are sent to a company. The information symbol opens it again.

Before a conversation, two buttons explain aloud how to use Hearsay: say one or two sentences at a time, speak clearly, and take turns. Each half has a question mark, and explains it in the language of its person. The guide on the owner's half also comes by itself once, after the first notice. The other one says the sentences of the notice too.

The page is written in 14 languages, but nobody who speaks them has read the text yet. See [Languages](docs/languages.md) for what was checked, and how to check one.

- `-addr` changes the address. Keep it on this computer, with an HTTPS proxy in front for phones.
- `-host hearsay.example.com` is the name that people open. Other names are refused. The proxy must pass on the `Host` header unchanged.
- **Sign-in is off unless you [configure it](#sign-in).** Without it, whoever can reach the address can use Hearsay, so keep it on a private network.
- `-require-sign-in` stops it from starting without sign-in. Use it wherever strangers could reach the address.
- It never logs or stores what people say, the translations or the sound.
- [Put Hearsay on a server](docs/deploy.md) has the files, the service and the proxy.

### Sign-in

The phone's owner signs in through [Portiko](https://github.com/Kolonnade/Portiko), and the other person doesn't need to. Only [invited](#the-first-account-and-invites) accounts can use Hearsay. Hearsay can keep the accounts itself, or use an accounts server that runs elsewhere. Set all the variables of one of these, or none.

**Accounts in Hearsay itself.** An open invite is then all that a new person needs: they give their email address, get a code by email, and make a passkey or a password. Nobody else can make an account.

| Variable | Value |
|---|---|
| `PORTIKO_SMTP_HOST`, `PORTIKO_SMTP_PORT` | The mail server that sends the codes, such as Amazon SES. The port is 587 if you leave it out |
| `PORTIKO_SMTP_USERNAME`, `PORTIKO_SMTP_PASSWORD` | Its credentials |
| `PORTIKO_EMAIL_FROM` | Such as `Hearsay <hearsay@example.com>` |
| `PORTIKO_CRYPTO_KEY` | Exactly 64 digits from `openssl rand -hex 32`. It encrypts the keys that sign people in. Back it up and never change it |
| `DATABASE_URL`, `SESSION_KEY` | As below, and both are needed. `DATABASE_URL` must start with `postgres://`. Hearsay makes its tables when it starts, the accounts in a schema named `portiko` |
| `BASE_URL`, `HEARSAY_ACCOUNTS` | As below |

The proxy must pass `/id/` too, and set `X-Forwarded-For` to the visitor's address. It is believed only from this computer. Accounts from another server don't move: a person joins again with a new link.

**An accounts server elsewhere.**

| Variable | Value |
|---|---|
| `PORTIKO_ISSUER` | The accounts server, such as `https://accounts.example.com` |
| `PORTIKO_CLIENT_ID`, `PORTIKO_CLIENT_SECRET` | From registering Hearsay there |
| `PORTIKO_CRYPTO_KEY` | From `openssl rand -hex 32`. It protects the cookies during a sign-in |
| `BASE_URL` | What people open, such as `https://hearsay.example.com`. It needs no `-host` |
| `HEARSAY_ACCOUNTS` | The file that keeps who has access, such as `/var/lib/hearsay/accounts.json`. Hearsay makes the file, but not its folder |

- Register `<BASE_URL>/auth/callback` as the redirect address, `<BASE_URL>/auth/sign-in` as the one after signing out, and `<BASE_URL>/auth/backchannel` for sign-outs at the accounts server. Allow the `email` scope, so that people see an address and not an ID when they choose an account. Hearsay keeps it only with the sign-in: in memory, or encrypted in the database.
- If one is missing or malformed, or the accounts file can't be changed, Hearsay doesn't start and says why.
- **To keep people signed in after a restart,** set both of these. Without them, sign-ins are in memory, and a restart signs everybody out. They keep their access either way.

  | Variable | Value |
  |---|---|
  | `DATABASE_URL` | A PostgreSQL database for Hearsay, such as `postgres://hearsay@/hearsay?host=/run/postgresql`. Hearsay makes its own table |
  | `SESSION_KEY` | From `openssl rand -hex 32`. It encrypts tokens and email addresses there. A new key signs everybody out |

  The database holds only sign-ins, never what people say. While it can't be reached, nobody can use Hearsay.
- `HEARSAY_ALLOWED_ACCOUNTS`, from earlier versions, no longer lets anybody in.
- `/auth/sign-out` signs out.

An account can send 120 requests at once and then one a second. Everybody together can send twice that. Of the 16 requests that Hearsay works on at once, one account can have 8. Without sign-in, only the second limit counts. Translations have a daily limit too: about 1,500 for an account and 3,000 for everybody. Set a spending limit with the translation service as well.

### The first account, and invites

Nobody has access until somebody uses a setup link. Start the service once, and make a link on the server:

```bash
sudo /path/to/hearsay setup-link -env /etc/hearsay/hearsay.env
```

Open it within an hour, sign in, and press **Become the owner**. Everybody with access invites people at `<BASE_URL>/accounts`, and sees only their own invites there. A new invite is a link to copy and send, and a QR code for somebody who is standing there. An owner sees everybody, and removes people.

| Link | Made by | What it does |
|---|---|---|
| `<BASE_URL>/setup/<code>` | `hearsay setup-link`, while there is no account | Makes the first account, the owner. Works for an hour |
| `<BASE_URL>/setup/<code>` | `hearsay setup-link -recover` | Makes another owner, for one who lost access. Works for an hour. Remove the old one at `/accounts` |
| `<BASE_URL>/join/<code>` | anybody with access, at `/accounts` | Lets one person use Hearsay. Works for 7 days |

- Each link works once. A new setup link ends the one before. Opening a link changes nothing until the person agrees.
- Removing somebody counts at once, and ends the open invites that they made. The last owner can't be removed.
- `-env` names the file with the server's variables. Without it, the command uses `BASE_URL` and `HEARSAY_ACCOUNTS` from the environment, or `/etc/hearsay/hearsay.env`.
- With `sudo`, the command continues as the user that owns the folder of the accounts file, so the service can use what it writes. That user must be able to run the program.
- **Codes and proxy logs:** a code is in the address when its link is opened, so a proxy may log it. The code then moves to a cookie, and signing in doesn't repeat it. Whoever reads that log could use the code only before the invited person does, and before it expires. Don't let others read the log, or leave out `/setup/` and `/join/`. Hearsay itself never logs a code.

**Somebody without an account** presses **Create an account** on the page of the link, makes one, and comes back to agree. If Hearsay keeps the accounts itself, nothing else is needed. It can't create accounts at another server, so there its `REGISTRATION` setting decides:

| `REGISTRATION` | What a new person needs |
|---|---|
| `open` | Only the invite link. Strangers can create accounts too, but an account alone gives no access to Hearsay |
| `code` | The invite link and that server's `BOOTSTRAP_CODE`. Send them the code too: the invite page tells them to ask you for it |
| `closed` | They can't join. Only people who have an account already can |

### The accounts file

It holds account IDs, roles, the labels that owners typed, dates, and hashes of codes. It has no names or email addresses from the accounts server. Keep it in a folder that belongs to the service and that a new release doesn't replace. With systemd:

```ini
[Service]
User=hearsay
StateDirectory=hearsay
StateDirectoryMode=0700
EnvironmentFile=/etc/hearsay/hearsay.env
ExecStart=/path/to/hearsay -require-sign-in
```

- Use a fixed user, not `DynamicUser=`, or `setup-link` can't reach the folder.
- Next to the file is `accounts.json.lock`, which stays empty. Keep it.
- If the file is damaged, nobody gets in and Hearsay doesn't change it. Restore a backup, or move it away and make a new setup link.

## Interpret a recording

`go run ./cmd/interpret -from es -to en clip.wav` writes down what was said, translates it, speaks the translation, and reports how long each step took. It uses the servers in the [settings](#settings).

- Give several recordings to get a table of times. WAV with 16-bit samples works with every Earshot. A recording can be up to 4 MiB, about 2 minutes.
- Without `-from`, Earshot detects the language. Without `-to`, it is English.
- The words are only printed, and the sound is thrown away. `-save <folder>` keeps the sound there.

## Measure a translation model

`go run ./cmd/measure -model <name>` sends made-up sentences to an OpenAI-compatible server and reports the time and the mistakes. The server is LM Studio on this computer unless you give `-url`. If it needs a token, put it in `HEARSAY_MODEL_TOKEN`.

For a Claude model, add `-anthropic`, as in `go run ./cmd/measure -anthropic -model claude-haiku-5-5`, with an API key in `HEARSAY_MODEL_TOKEN`. This costs money, and it stops at the first error.

## Translate on another computer

A server can leave translating to a runner: Hearsay on another computer, such as a Mac at home with a local model. The runner calls the server and waits for work, so its computer needs no open port, and the server needs no API key.

1. On the runner's computer, write its `settings.json` as [below](#settings). It uses the translators there.
2. Run `hearsay runner key` there. It makes a key in `~/.config/hearsay/runner.key`, and prints a translator to add to the server's settings. That holds only a hash of the key, which is not secret.
3. Restart the server with it.
4. On a Mac, run `hearsay runner install -server https://hearsay.example.com`. The runner then works while you are logged in. Run it again after an update. `hearsay runner status` shows whether it runs, and `hearsay runner uninstall` stops it. Elsewhere, keep `hearsay runner run -server …` going.

There is one runner key for each server. To replace it, delete the file and start at step 2. If the runner is away, the server tries its next translator, and without one the page says that translating isn't available. Neither end logs or stores what people say. The page tells people who gets their words, as the runner's own settings have it.

## Settings

Hearsay reads its servers from `settings.json`, in `~/Library/Application Support/Hearsay` on a Mac, or from the file that `HEARSAY_SETTINGS` names. Start with a copy of [settings.example.json](settings.example.json). Servers of each kind are tried in order.

- The file never holds a token. `token_file` names a file that holds only the token, and `token_env` names an environment variable. A relative path starts at the folder of the settings file.
- A translator is an OpenAI-compatible server, or Anthropic's API if it has `"kind": "anthropic"`. That kind needs an API key, limited to one workspace. `"kind": "runner"` is [another computer](#translate-on-another-computer).
- Other users must not be able to read a token file: `chmod 600 earshot.token`.
- Addresses need `https://`. Plain `http://` is allowed for this computer, private network addresses, and Tailscale, which encrypts the traffic itself.

## License

MIT. See [LICENSE](LICENSE).
