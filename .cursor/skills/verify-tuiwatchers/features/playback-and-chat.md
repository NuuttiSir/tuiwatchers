# Playback and chat

Pressing Enter on a live channel starts the stream in MPV and opens a dedicated Ghostty window with live Twitch chat; when MPV exits, the chat window is closed and the stream list returns.

## Sub-features

- `play-enter` starts MPV for the selected channel on Enter.
- `play-chat` opens the Ghostty chat window for the selected broadcaster.
- `play-return` returns to the stream list after playback ends.

## How to get to it (user POV)

- On the stream list, highlight a live channel and press `Enter`.
- Watch in MPV; read and send chat in the separate Ghostty terminal window.

## Driving it with tmux

Preconditions:

- The stream list is showing (see `stream-list` preconditions: valid seeded token, a followed channel live).
- `mpv`, `yt-dlp`, and `ghostty` are installed and on `PATH` on this machine.

- **Start playback.** Press Enter on the highlighted channel. Run `tmux send-keys -t tuiwatchers-verify Enter; sleep 5; tmux capture-pane -t tuiwatchers-verify -p > /tmp/tuiwatchers-verify-evidence/playback-and-chat/enter.txt`. The TUI pane is no longer the interactive list (MPV owns the terminal or the program is blocked in playback wait).
- **Confirm processes.** Check the side effects from another shell. Run `pgrep -a mpv; pgrep -af ghostty`. An `mpv` process for the selected channel and a `ghostty` chat window (title/command containing `--chat`) are present.
- **Return.** End playback (quit MPV with `q` in its window), then recapture. Run `sleep 3; tmux capture-pane -t tuiwatchers-verify -p`. The stream list is shown again in the TUI pane.
- **Proof.** Save the enter capture plus the `pgrep` output under `/tmp/tuiwatchers-verify-evidence/playback-and-chat/`, recording `play-enter` and `play-chat`.

## Gotchas

- Playback needs a display/terminal environment for MPV and Ghostty; a headless pass is not proof.
- Without `ghostty` on `PATH`, chat-window spawn fails while MPV may still start — record each side effect separately.
- Killing MPV from the harness shell is cleanup, not the `play-return` user path; prefer quitting MPV normally.
