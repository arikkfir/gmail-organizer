# Gmail Organizer

Copies the mail of one Gmail account into another, over IMAP: each message with its flags, its date and its labels. A message the target already has, by its `Message-ID`, only gets its flags and labels updated, so a copy that stopped can run again.

Its source lives at [cobranch.app/kfirs/gmail-organizer](https://cobranch.app/kfirs/gmail-organizer).

## Running a copy

It needs an [app password](https://support.google.com/accounts/answer/185833) of each account, not the account's own password.

```sh
export SOURCE_ACCOUNT_USERNAME=… SOURCE_ACCOUNT_PASSWORD=…
export TARGET_ACCOUNT_USERNAME=… TARGET_ACCOUNT_PASSWORD=…
MAX_EMAILS=10 go run ./cmd
```

`go run ./cmd --help` lists every variable, and connects to nothing. A copy changes the target account, so start with a small `MAX_EMAILS`, and read [its known bugs](https://cobranch.app/kfirs/issues/KFIRS-975) first.

## Development

Go 1.25 or newer: `go vet ./...` and `go test -race ./...` are what CI runs, and `docker build .` builds the image.

A merge into `main` publishes the image and updates the jobs in `deploy/`: one that copies when a person starts it, and one that runs `--help` to prove the image works ([design](docs/gmail-organizer/designs/running-in-the-hub.mdx)).

Bugs and ideas go to [its issues](https://cobranch.app/kfirs/issues).

## Licence

Gmail Organizer is copyright © 2026 [Arik Kfir](https://arikkfir.dev) ([KFIRS](https://kfirs.com)), and free software under the [GNU Affero General Public License, version 3](LICENSE). Whoever passes on Gmail Organizer, or a work based on it, keeps the author's attribution in [`NOTICE`](NOTICE). Whoever ships a changed Gmail Organizer, or lets others use one over a network, shares its source under the same licence.
