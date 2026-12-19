# Quit keys

Pressing `q`, `esc`, or `ctrl+c` on the auth or stream screen exits the app cleanly.

## Sub-features

- `quit-q` exits with `q`.
- `quit-esc` exits with `esc`.
- `quit-ctrlc` exits with `ctrl+c`.

## How to get to it (user POV)

- On the auth screen or the stream list, press `q`, `esc`, or `ctrl+c`.

## Driving it with tmux

Preconditions:

- TuiWatchers is running in session `tuiwatchers-verify` (auth screen is sufficient).

- **Quit with q.** Send `q` and confirm the session pane exits. Run `tmux send-keys -t tuiwatchers-verify q; sleep 2; tmux capture-pane -t tuiwatchers-verify -p 2>&1 | head -3`. The program has exited (shell prompt in the pane or session gone).
- **Proof.** Save the post-quit pane capture under `/tmp/tuiwatchers-verify-evidence/quit-keys/`, recording `quit-q`. Repeat the same recipe with `Escape` for `quit-esc` and `C-c` for `quit-ctrlc` on fresh launches when those paths are under test.

## Gotchas

- A tmux session whose command exited may close immediately; a capture error after quit is the passing outcome, not a harness failure.
- `ctrl+c` sent via tmux as `C-c` must not be confused with killing the tmux server.
- Quit during the device-code polling wait is the same key handling; test it on the auth screen exactly as written.
