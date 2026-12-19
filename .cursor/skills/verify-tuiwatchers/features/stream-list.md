# Stream list

The stream list shows the channels the user follows that are currently live, after successful authentication.

## Sub-features

- `streams-list` renders live followed channels with name, game, and viewer count.
- `streams-empty` ends on the `none of the channels that you follow are live ATM` error when nothing is live.

## How to get to it (user POV)

- Launch the app with a valid saved token (or complete device login) and wait through the auth screen.
- Use arrow keys / typing in the list to browse (Bubble Tea list keys).

## Driving it with tmux

Preconditions:

- A valid user token is seeded at `/tmp/tuiwatchers-verify-config/tuiwatchers/tokens.json` before launch (user-supplied for this run only).
- At least one followed channel is live; offline or tokenless runs cannot reach this screen.
- Doctor passes (session exists, auth line captured).

- **Reach the list.** Launch and wait for auth to clear. Run `sleep 8; tmux capture-pane -t tuiwatchers-verify -p > /tmp/tuiwatchers-verify-evidence/stream-list/list.txt`. The pane shows channel rows instead of `Authenticating...`.
- **Move selection.** Move down one row. Run `tmux send-keys -t tuiwatchers-verify Down; sleep 1; tmux capture-pane -t tuiwatchers-verify -p`. The highlighted row changes.
- **Proof.** Save the list capture and the after-key capture under `/tmp/tuiwatchers-verify-evidence/stream-list/`, recording `streams-list`.

## Gotchas

- If no followed channel is live, the app exits with the `live ATM` error screen — that is a correct outcome to record, not a harness failure.
- This feature cannot be verified with a fake token; do not weaken the journey by stubbing auth.
- The list is fetched once at login; going live later does not refresh it without relaunch.
