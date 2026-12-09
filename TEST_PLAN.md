# Test Plan

Status: the repo currently has **no tests** (`go test ./...` finds none). This
plan sets a pragmatic baseline: test the logic that can break silently, skip
what needs real terminals/MPV.

## Strategy

- Standard library `testing` only - no test framework dependency.
- Table-driven tests, `t.Cleanup` for temp dirs/servers.
- `httptest` for the Twitch HTTP API; local WebSocket server for EventSub.
- Run everything with `go test -race ./...` (the emote cache is concurrent).
- Same-package tests (`package storage`) where internals matter, black-box
  (`package twitch_test`) where the exported API is enough.
- Don't chase coverage in terminal rendering / Bubble Tea views; cover those
  with a manual checklist instead.

## Phase 1 - Pure logic (no I/O)

### internal/storage
- [ ] `SaveToken` writes valid JSON with `0600` permissions
- [ ] `TokenLoad` round-trips what `SaveToken` wrote
- [ ] `TokenLoad` errors on missing file and on malformed JSON
- [ ] `CheckTokenFile` creates the file when missing, leaves existing intact
- [ ] `TokenFilePath` honors `XDG_CONFIG_HOME` (`t.Setenv`) and creates the dir

### internal/tui
- [ ] `BuildChannelList` skips non-live channels, keeps name/login/game/viewers
- [ ] `BuildChannelList` maps `UserLogin -> UserID` for every kept channel
- [ ] `ChannelInfo.FilterValue/Title/Description`

### internal/emotes
- [ ] `KittyInlineImage` small payload: starts with
      `\x1b_Ga=T,f=100,c=2,r=1,q=2;`, ends with `\x1b\\`
- [ ] `KittyInlineImage` large payload: first chunk `m=1`, middle chunks
      `\x1b_Gm=1;`, **final chunk `\x1b_Gm=0;`** (regression test for the
      missing-backslash bug), every chunk body <= 4096 chars
- [ ] `EmoteImage` / `PrefetchEmoteImage` cache hit/miss behavior
- [ ] Concurrent `PrefetchEmoteImage` under `-race` (see bug below)

## Phase 2 - HTTP layer (`httptest`)

`twitch.HTTPClient` is already a package var, so tests can swap it. The base
URLs are consts and need to become vars (or be injected) first.

### internal/twitch/oauth.go
- [ ] `DeviceToken` posts `client_id` + scopes, decodes the response
- [ ] `pollToken` decodes token, `authorization_pending`, `slow_down`
- [ ] `GetUserToken` returns on success, errors on expiry
- [ ] `ValidateToken` true on 200, false on 401 / network error

### internal/twitch/api.go
- [ ] `GetFollowedChannels` aggregates two pages via cursor, stops when
      cursor is empty, sends `Authorization` + `Client-Id` + `user_id`
- [ ] `GetFollowedChannels` errors on non-200 with body in message
- [ ] `GetAuthenticatedUser` decodes user, errors on empty `data`
- [ ] `PostChatMessage` decodes sent / dropped answers

## Phase 3 - EventSub WebSocket (integration-ish)

Local server: `httptest.NewServer` + `websocket.Accept`. Requires injecting
the WebSocket URL and the subscribe function.

- [ ] `session_welcome` triggers one subscription with the session ID
- [ ] `notification` with text + emote fragments produces `MessagePart`s
- [ ] `notification` without fragments falls back to `Message.Text`
- [ ] `session_reconnect` returns the new URL
- [ ] read error / malformed JSON does not panic

## Phase 4 - Manual checklist (not unit-testable)

- [ ] Login with expired token -> device flow -> new token saved
- [ ] Login with valid token -> stream list appears
- [ ] Enter on channel -> MPV plays, chat window opens
- [ ] Chat: receive messages, send message, dropped-message reason shown
- [ ] Emotes render as images after first fetch
- [ ] Resize terminal while chat window is open
- [ ] `q` / `esc` / `ctrl+c` from both stream list and chat

## Testability refactors needed first

1. `emotes`: emote CDN base URL const -> var; fix `FailedEmotes` locking
2. `twitch`: API/OAuth URL consts -> package vars (or a small client struct)
3. `eventsub`: inject dial URL + subscribe func for session tests
4. `chat`: `RenderLine` writes via `fmt.Print`; make it take an `io.Writer`
5. `player`: only worth testing the "mpv not found" error path

## Regression tests to write first (red -> green)

1. Multi-chunk kitty image terminator (`internal/emotes/emotes.go` writes
   `"x1b_Gm=0;"` instead of `"\x1b_Gm=0;"`)
2. Racy `FailedEmotes` map in `FetchEmoteImage` (run with `-race`)

## CI

GitHub Actions workflow once tests exist:

```sh
go build ./...
go vet ./...
go test -race ./...
```

Linux first; add a Windows/macOS matrix when `windowsSupport` merges.

## Execution order

1. storage (fastest win, real file behavior)
2. tui helpers
3. emotes: fix bug, then tests
4. twitch HTTP layer after URL injection refactor
5. eventsub session test
6. CI workflow
