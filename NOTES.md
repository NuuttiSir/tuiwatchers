# TuiWatchers - Development Notes

Repo notes for continuing development (human or AI-assisted). Keep this file
updated when architecture, setup or known issues change.

## What this is

TuiWatchers is a Go terminal Twitch client:

- Browse channels you follow that are currently live
- Watch the stream inside the terminal (MPV with kitty graphics protocol)
- Chat in a dedicated terminal window (EventSub WebSocket)
- Send chat messages
- Emote rendering via kitty inline images
- Device-code OAuth login with token persistence

Stack: Go, Bubble Tea v2 / Bubbles / Lipgloss (Charm), coder/websocket,
golang.org/x/term.

## Build & run

```sh
go build          # produces ./tuiwatchers
go run .          # start the TUI
go vet ./...      # should stay clean
```

Runtime requirements (external, not Go deps):

- Ghostty terminal (chat window is spawned with `ghostty -e`)
- MPV (with kitty video output: `--vo=kitty`)
- yt-dlp (MPV uses it to resolve Twitch streams)
- Twitch developer app client ID (hardcoded in `internal/twitch/client.go`)

Not supported / known limits: does not work in tmux (`TODO.txt`), only
verified on Ghostty (README).

## Code map

```
main.go                     entrypoint, --chat subprocess mode, watch loop
internal/
  tui/
    auth.go                 AuthModel: token check -> device OAuth -> streams
    streams.go              StreamsModel: live channel list (Bubble Tea list)
    styles.go               page enum + shared view helpers
  twitch/
    client.go               ClientID constant, shared HTTPClient
    oauth.go                device-code flow, token validation
    api.go                  Helix API: followed streams, user, chat send,
                            EventSub subscription
    eventsub.go             EventSub WebSocket: chat message receive loop
  chat/
    terminal.go             raw terminal setup, scroll region, resize
    render.go               render a chat line (text + emotes)
    input.go                keyboard input loop, send messages
  emotes/
    emotes.go               emote cache + kitty graphics escape sequences
  player/
    player.go               spawn MPV with kitty video output
  storage/
    storage.go              token file load/save in user config dir
```

## Data flow

1. `main()` starts the Bubble Tea program with `tui.InitialAuthModel()`.
2. `AuthStartCommand` (auth.go):
   - resolve token path: `os.UserConfigDir()/tuiwatchers/tokens.json`
   - create/load `tokens.json`
   - `twitch.ValidateToken` - if valid, fetch followed live streams
   - otherwise run device-code OAuth: `DeviceToken()` -> show
     verification URI + code -> `GetUserToken()` polls -> save token
3. After auth: `GetAuthenticatedUser` -> `SaveToken` -> `GetFollowedChannels`
   -> `StreamsModel`.
4. `StreamsModel`: user picks a channel with Enter; the program quits and
   returns the model.
5. `main()` then, in a loop:
   - spawns chat window: re-executes itself with
     `--chat <broadcasterID> <userID>` via `ghostty -e bash -c ...`,
     passing the token in the `TUIWATCHERS_TOKEN` env var
   - starts MPV (`player.StartMPVWithStream`) and waits for it to exit
   - kills the chat window
   - re-opens the streams list with the same data
6. `--chat` mode (`openChat`): raw terminal UI; `twitch.ConnectAndListen`
   streams messages into it; `InputLoop` sends typed messages.

## Twitch API details

- Scopes requested: `user:read:follows user:write:chat user:read:chat`
- Followed live streams: `GET /helix/streams/followed` (paginated by cursor,
  `first=100`)
- Chat send: `POST /helix/chat/messages`
- Chat receive: EventSub `channel.chat.message` over WebSocket
  (`wss://eventsub.wss.twitch.tv/ws`), subscription created via
  `POST /helix/eventsub/subscriptions`
- Refresh tokens are intentionally not used: Twitch requires a client
  secret, which cannot be shipped in a public client (see comment in
  `main.go`). Users re-authenticate with the device flow when the token
  expires.

## Storage

- Token file lives at `$XDG_CONFIG_HOME`/`~/.config/tuiwatchers/tokens.json`
  (via `os.UserConfigDir()`), mode 0600.
- `tokens.json` in the repo root and `.env` are gitignored local artifacts;
  the code does not read `.env` (ClientID is hardcoded).

## Known bugs / rough edges

- `internal/emotes/emotes.go` multi-chunk kitty image path writes
  `"x1b_Gm=0;"` instead of `"\x1b_Gm=0;"` (missing backslash), so large
  emotes (> ~4KB base64) render incorrectly. `FailedEmotes` writes in
  `FetchEmoteImage` are also not lock-protected.
- Emotes are prefetched asynchronously but rendered immediately, so the
  first occurrence falls back to `[emoteName]` text.
- `chat/render.go`: the `len(line.Parts) == 0` check inside the parts loop is
  dead code.
- `tui/styles.go` defines `PageDependencyCheck`, but there is no dependency
  check model/UI yet.
- `main.go` re-creates the streams list with `0,0` size until Bubble Tea
  delivers a `WindowSizeMsg`.
- Chat is a separate OS window (Ghostty-specific) rather than integrated
  into the TUI.

## Backlog (from TODO.md / TODO.txt)

- Dependency check before auth (mpv, yt-dlp, ghostty)
- Windows support (unmerged `origin/windowsSupport` branch exists)
- Keep the stream list open while watching; kill/switch MPV instead of
  exiting the TUI
- Search for channels that are not followed; anonymous watching
- Better README with screenshots/GIF and diagrams
- Chat integration polish
- Pagination UI for large followed lists (API already paginates)

## Conventions

- Small `internal/` packages, one concern per package.
- Bubble Tea models live in `internal/tui`; side-effectful commands are tea
  commands in the same file as their model.
- Formatting: standard `gofmt`; no separate formatter configured.
- Keep `go vet ./...` and `go build ./...` clean before committing.
