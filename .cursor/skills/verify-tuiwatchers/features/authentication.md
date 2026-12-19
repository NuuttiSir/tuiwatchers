# Authentication

Authentication shows progress while the saved token is validated or a Twitch device-code login is started, then advances to the stream list, stays on the code prompt until login completes, or ends on an error screen.

## Sub-features

- `auth-start` shows `Authenticating...` on launch.
- `auth-device` shows the verification URI and user code for device login.
- `auth-token` validates a saved token from the disposable config dir and proceeds to the stream list.
- `auth-error` ends on an `Error:` screen when validation or the device request fails.

## How to get to it (user POV)

- Launch `./tuiwatchers` (or the verification binary) in a terminal; the auth screen is the first screen.
- With no valid saved token, read the URI/code from the screen, approve in a browser, and wait for the stream list.

## Driving it with tmux

Preconditions:

- TuiWatchers is running in session `tuiwatchers-verify` with `XDG_CONFIG_HOME=/tmp/tuiwatchers-verify-config`.
- The disposable config dir started empty (no seeded token).

- **Launch screen.** Capture the first screen. Run `tmux capture-pane -t tuiwatchers-verify -p > /tmp/tuiwatchers-verify-evidence/authentication/launch.txt`. The pane shows `Authenticating...`.
- **Device prompt.** Wait for the device-code request to resolve. Run `sleep 5; tmux capture-pane -t tuiwatchers-verify -p`. With network, the pane shows `Go to <uri> and input code <code> to authenticate`. Without network it shows `Error:` — record that outcome, do not retry as a pass.
- **Token file side effect.** Confirm startup created the token file in the disposable config. Run `ls -l /tmp/tuiwatchers-verify-config/tuiwatchers/tokens.json`. The file exists inside the temp config dir, never the real `~/.config`.
- **Saved-token path.** With a user-supplied valid token seeded at `/tmp/tuiwatchers-verify-config/tuiwatchers/tokens.json` before launch, relaunch and capture again. The pane leaves the auth screen for the stream list (see `stream-list`).
- **Proof.** Save launch and device-prompt captures under `/tmp/tuiwatchers-verify-evidence/authentication/`, recording `auth-start` and `auth-device`.

## Gotchas

- Device login needs live network to Twitch; offline runs cannot pass `auth-device`.
- A seeded expired/invalid token falls back to the device flow rather than erroring immediately.
- Never copy the user's real `tokens.json` into the disposable config without explicit user instruction; it is a credential.
