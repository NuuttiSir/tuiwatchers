# TuiWatchers verification map

This directory is the maintained source for verifying the user-facing behavior of TuiWatchers. Read the index before driving the app, then use the matching feature file as the recipe.

## Baseline preconditions

- Launch at tmux session `tuiwatchers-verify` with `XDG_CONFIG_HOME=/tmp/tuiwatchers-verify-config` (see `../SKILL.md` Launch).
- The disposable config dir starts empty; the app creates `tuiwatchers/tokens.json` inside it on startup.
- Run the Doctor check from `../SKILL.md` and require the session plus an auth/status line in the pane.
- Never drive a session or config dir that was not created by this verification run, and never point `XDG_CONFIG_HOME` at the user's real config.
- `go build ./... && go vet ./... && go test ./...` passes before driving (save the test output as baseline evidence).

## Driving conventions

- Start every recipe from the baseline state unless its preconditions say otherwise.
- Treat every command as literal. Keep session names, key names, and paths unchanged.
- Drive the TUI with `tmux send-keys -t tuiwatchers-verify ...` and observe with `tmux capture-pane -t tuiwatchers-verify -p`.
- Capture proof under `/tmp/tuiwatchers-verify-evidence/`; do not remove proof artifacts during cleanup.

## Proof and skip reporting

- Capture the pane before and after each action, not only the final screen.
- Record the feature ID and entry point (key/menu) used with every artifact.
- Report an unreachable path with the attempted command and the unmet precondition.
- Do not report a skipped entry point as verified through a different path.

## Feature entry contract

Each feature file starts with an H1 title and one paragraph describing the user-visible behavior. It then uses exactly four H2 sections in this order.

1. `Sub-features` lists short IDs with one line for each behavior.
2. `How to get to it (user POV)` lists every user entry point.
3. `Driving it with tmux` starts with `Preconditions:` and uses labeled bullets that pair each user action with an exact command and observable result.
4. `Gotchas` lists traps that can waste or invalidate a verification run.

Keep implementation details out of the map. Name only user paths, stable handles, required state, commands, and observable proof.

## Features

- [Authentication](./authentication.md) covers the auth screen, device-code login prompt, and saved-token validation.
- [Stream list](./stream-list.md) covers the followed-and-live channel list after successful auth.
- [Playback and chat](./playback-and-chat.md) covers Enter-to-play in MPV and the Ghostty chat window.
- [Quit keys](./quit-keys.md) covers `q`, `esc`, and `ctrl+c` exit from the auth and stream screens.
