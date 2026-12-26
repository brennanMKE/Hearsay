# Put Hearsay on a server

Hearsay is one program with the page inside it. It listens on this computer only, over plain HTTP. A proxy in front gives it HTTPS, which phones need for the microphone.

## What it needs

- Linux on arm64, and systemd. For another kind, change `GOOS` and `GOARCH` in `scripts/build-release.sh`.
- A way to reach Earshot and Mouthpiece, and a token for each.
- A translator it can reach: an API key made for Hearsay with its own spending limit, or a model server.
- A PostgreSQL database of its own, so that a restart signs nobody out. Hearsay's user must be able to make a table in it.
- A client at the accounts server; see [Sign-in](../README.md#sign-in).

## Files

| File | Owner and mode | What |
|---|---|---|
| `/opt/hearsay/hearsay-<version>` | root, 0755 | The program. `/opt/hearsay/hearsay` is a link to the one in use |
| `/etc/hearsay/settings.json` | root, 0644 | The servers; see [Settings](../README.md#settings) |
| `/etc/hearsay/*.token` | hearsay, 0400 | One token in each |
| `/etc/hearsay/hearsay.env` | root, 0600 | `HEARSAY_SETTINGS`, and the variables of [Sign-in](../README.md#sign-in) |
| `/var/lib/hearsay/accounts.json` | hearsay, 0600 | Who has access. Hearsay makes it. **Back it up** |

`settings.json` for a server without a local model:

```json
{
  "earshot": [{"url": "http://primary.example.ts.net/earshot", "token_file": "earshot.token"}],
  "mouthpiece": [{"url": "http://primary.example.ts.net/mouthpiece", "token_file": "mouthpiece.token"}],
  "translator": [
    {"kind": "anthropic", "url": "https://api.anthropic.com/v1", "token_file": "anthropic.token", "model": "claude-haiku-5-5"},
    {"kind": "anthropic", "url": "https://api.anthropic.com/v1", "token_file": "anthropic.token", "model": "claude-sonnet-5-6"}
  ]
}
```

## The service

```ini
[Unit]
Description=Hearsay
After=network-online.target
Wants=network-online.target

[Service]
User=hearsay
StateDirectory=hearsay
StateDirectoryMode=0700
EnvironmentFile=/etc/hearsay/hearsay.env
ExecStart=/opt/hearsay/hearsay -addr 127.0.0.1:8790 -require-sign-in
Restart=on-failure
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true

[Install]
WantedBy=multi-user.target
```

`-require-sign-in` matters: without it, a missing file of variables would open Hearsay to everybody.

## The proxy

- Pass on the `Host` header unchanged. Other names get 421.
- Allow 5 MiB uploads and answers that take 2 minutes 30.
- Pass everything to Hearsay, including `/auth/`, `/setup/`, `/join/` and `/accounts`.
- Never log bodies. Leave `/setup/` and `/join/` out of the log; see [invites](../README.md#the-first-account-and-invites).

## A release

1. Run the checks in `issues/Issues.md`, commit, and run `scripts/build-release.sh`. It refuses changes that aren't committed.
2. Copy `hearsay-linux-arm64` to `/opt/hearsay/hearsay-<version>` and compare its SHA-256.
3. Point the link at it and restart the service. With a database, people stay signed in; without one, everybody has to sign in again. Conversations that are open keep their text.
4. `curl http://127.0.0.1:8790/healthz` answers `{"ok":true}`. That shows only that the program runs. Then sign in on a phone and say one sentence.

**To go back,** point the link at the earlier program and restart. Accounts and settings stay.

**The first time,** make the owner's account with `hearsay setup-link`, run as the service's user with the same variables. Run it in a terminal that only the owner sees, because the link gives access.
