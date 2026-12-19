---
name: verify-tuiwatchers
description: "Verify TuiWatchers, the Go/Bubble Tea Twitch TUI: launch an isolated instance in tmux, drive it with keystrokes, capture pane evidence, and clean up."
---

# Verify TuiWatchers

TuiWatchers' primary surface is a terminal UI (Bubble Tea): an auth screen that validates the saved token or starts Twitch device login, then a live stream list (`q`/`esc`/`ctrl+c` quit; `Enter` plays the selected channel in MPV and opens a Ghostty chat window). There is no HTTP surface to curl; the harness is tmux (`send-keys` to drive, `capture-pane` to observe) plus `go test ./...` for the pure-logic baseline in `tests/`.

Instance constants for every run (change all together per run):

- tmux session: `tuiwatchers-verify`
- binary: `/tmp/tuiwatchers-verify-bin`
- config dir: `/tmp/tuiwatchers-verify-config` (via `XDG_CONFIG_HOME`, so the real `~/.config/tuiwatchers/tokens.json` is never read or written)
- evidence dir: `/tmp/tuiwatchers-verify-evidence`

Two instances can run side by side with different session names and config dirs. Never drive a tmux session or config dir that this verification run did not create.

## Launch

From the repo root, build once and launch inside tmux with a disposable config dir:

```sh
go build -o /tmp/tuiwatchers-verify-bin .
rm -rf /tmp/tuiwatchers-verify-config
mkdir -p /tmp/tuiwatchers-verify-config /tmp/tuiwatchers-verify-evidence
tmux kill-session -t tuiwatchers-verify 2>/dev/null
tmux new-session -d -s tuiwatchers-verify -x 120 -y 40 "XDG_CONFIG_HOME=/tmp/tuiwatchers-verify-config /tmp/tuiwatchers-verify-bin"
sleep 3
tmux capture-pane -t tuiwatchers-verify -p > /tmp/tuiwatchers-verify-evidence/launch.txt
```

Ready means the pane shows the auth screen (`Authenticating...`, then either a device-code prompt `Go to ... and input code ... to authenticate` or, with a valid saved token seeded into the disposable config dir, the stream list). Startup from an empty config dir needs network for the Twitch device-code request; offline it ends at an `Error:` screen instead — record that honestly, do not treat the auth screen alone as downstream features verified.

Teardown is in Cleanup below.

## Doctor

One read-only check that the instance is worth driving:

```sh
tmux list-sessions | grep -q "^tuiwatchers-verify:" && echo SESSION-OK
tmux capture-pane -t tuiwatchers-verify -p | grep -E "Authenticating|input code|Goodbye|Error" | head -5
```

Expect `SESSION-OK` plus an auth/status line in the pane. Anything else (no session, shell prompt, someone else's pane) means do not drive it.

## Drive

Read `.cursor/skills/verify-tuiwatchers/features/README.md` first, then the feature file for the behavior under test. Drive with tmux `send-keys` exactly as written there. The mapped features are `authentication`, `stream-list`, `playback-and-chat`, and `quit-keys`. Features past the auth screen require a real valid Twitch token (for followed live channels) placed in the disposable config dir before launch, plus `mpv`, `yt-dlp`, and `ghostty` for playback/chat — see each feature's Gotchas. Never seed or copy the user's real `tokens.json` into a verification run without explicit user instruction.

## Evidence

Capture proof under `/tmp/tuiwatchers-verify-evidence/` and keep it after cleanup:

- Pane captures before and after each key action (`tmux capture-pane -t tuiwatchers-verify -p > .../before.txt`, then after), showing the action and the resulting screen.
- The action itself: the exact `tmux send-keys` command and the feature ID from the map.
- Baseline from the repo's own tests: save `go test ./...` output.

Proof standards: exercise the real user path (actual keystrokes in the real TUI), capture the resulting screen state, and verify side effects alongside it (token file written under the disposable config dir after device login, MPV/chat processes started by playback). A pane that merely rendered is not proof of the feature behind it.

## Cleanup

Stop only the session this run started, then remove scratch state — never the evidence:

```sh
tmux send-keys -t tuiwatchers-verify q
sleep 1
tmux kill-session -t tuiwatchers-verify 2>/dev/null
rm -rf /tmp/tuiwatchers-verify-config /tmp/tuiwatchers-verify-bin
```

Never kill by process name and never kill sessions you did not start. After cleanup, confirm `/tmp/tuiwatchers-verify-evidence/` still holds the pane captures; a cleanup that eats the evidence fails verification.

## Helpers

None shipped. The recipes are `go build`, tmux, and `go test` only.
