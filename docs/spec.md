# TuiWatchers Specification

TuiWatchers watches Twitch from the terminal: it lists followed channels that
are live, plays the selected stream inside the terminal with MPV, and opens a
side chat window. Run with:

```sh
tuiwatchers
```

or from a source checkout:

```sh
go build && ./tuiwatchers
```

## Example

First run with no saved token:

```text
Go to https://www.twitch.tv/activate and input code ABC12345 to authenticate
```

After authentication the stream list appears:

```text
Live channels

> xqc                 Just Chatting - 41234 viewers
  shroud              Counter-Strike 2 - 12002 viewers
  ...

q to quit • enter to watch
```

Pressing Enter closes the list, starts MPV in the same terminal, and opens a
Ghostty window with the channel chat:

```text
xqc: W stream
kekw_andy: [KEKW]
> hello chat
```

When MPV exits, the chat window closes and the list is shown again.

## Requirements

| Requirement | Why                                            |
| ----------- | ---------------------------------------------- |
| Ghostty     | Chat window is spawned with `ghostty -e`        |
| MPV         | Plays the stream with kitty video output        |
| yt-dlp      | MPV resolves Twitch streams through it          |
| Twitch app  | Client ID for the Helix and OAuth APIs          |

Linux is the only tested platform. The app does not work inside tmux. A
Windows support branch (`windowsSupport`) exists but is unmerged.

## Invocation

```text
invocation -> "tuiwatchers"
            | "tuiwatchers" "--chat" ARG BROADCASTER_ID USER_ID ;
```

The regular mode starts the full TUI. `--chat` is an internal mode used when
the app re-executes itself to host a chat window: it requires at least five
arguments, reads `BROADCASTER_ID` from argument 3 and `USER_ID` from argument 4
(argument 2 is passed as the client ID and currently ignored), and takes the
access token from the `TUIWATCHERS_TOKEN` environment variable. Missing token
prints `missing TUIWATCHERS_TOKEN` and exits.

## Authentication

Tokens are stored as JSON at `os.UserConfigDir()/tuiwatchers/tokens.json`
(typically `~/.config/tuiwatchers/tokens.json`):

```json
{
  "access_token": "...",
  "refresh_token": "",
  "user_id": "..."
}
```

The directory is created with mode `0700` and the file with `0600`. If the
file is missing, an empty one is created.

Startup checks the saved token against `https://id.twitch.tv/oauth2/validate`.
A valid token skips login. Otherwise the Twitch device-code flow runs:

1. `POST https://id.twitch.tv/oauth2/device` with the client ID and scopes
   `user:read:follows user:write:chat user:read:chat`
2. The verification URI and user code are shown in the TUI
3. The token endpoint is polled every `interval` seconds (`slow_down` adds one
   second) until the user authorizes or `expires_in` elapses
4. The new token is saved and the authenticated user is fetched

Refresh tokens are intentionally not used: refreshing requires a client
secret, which cannot be shipped in a public client. When the token expires the
user re-authenticates with the device flow.

## Stream Browsing

After login the app calls `GET /helix/streams/followed?user_id=<id>&first=100`,
following the pagination cursor until it is empty, and keeps only entries with
`type == "live"`.

| Key            | Action                        |
| -------------- | ----------------------------- |
| `↑` / `↓` (list keys) | Move selection          |
| `enter`        | Watch the selected channel    |
| `q`, `esc`, `ctrl+c` | Quit                     |

The list shows the broadcaster name, game name and viewer count. Filtering,
the status bar and the help view are disabled. The list is titled
`Live channels`.

If no followed channel is live, the app exits with an error instead of
showing an empty list (`None of the channels that you follow are live ATM`).

## Playback

Watching a channel runs, in the same terminal:

```sh
mpv --profile=sw-fast --vo=kitty --vo-kitty-use-shm=yes https://twitch.tv/<login>
```

In parallel, a chat window is spawned:

```sh
ghostty -e bash -c "<executable> --chat <client-id> <broadcaster-id> <user-id>; exec bash"
```

with `TUIWATCHERS_TOKEN` set to the access token. The app waits for MPV to
exit, kills the chat process, and re-opens the stream list with the same data.
The loop repeats until the list is quit or nothing is selected.

## Chat Window

The chat runs in raw terminal mode in its own window:

- The scroll region is rows `1..height-3`; the bottom line is the input prompt
  `> `.
- Incoming messages are printed into the scroll region, with the cursor saved
  and restored around each write.
- The username is bold, followed by `: ` and the message parts.
- Typed text is buffered; `enter` sends it, `backspace` edits, `ctrl+c` or a
  lone `esc` quits. Messages are capped at 500 runes.
- Sending uses `POST /helix/chat/messages` with `broadcaster_id`, `sender_id`
  and `message`. A dropped message prints its Twitch drop reason as a system
  line.

Messages arrive over Twitch EventSub:

- WebSocket: `wss://eventsub.wss.twitch.tv/ws`
- Subscription: `channel.chat.message`, version `1`, condition
  `{broadcaster_user_id, user_id}`, transport `websocket` with the session ID
- `session_welcome` triggers the subscription, `notification` carries chat
  events, `session_keepalive` is ignored, and `session_reconnect` switches to
  the provided reconnect URL

Chat events are split into text and emote fragments; each fragment becomes a
`MessagePart` (`kind` `text` or `emote`, `text`, optional `emote_id`). If a
message has no fragments, the plain message text is used.

## Emotes

Emote images are fetched from:

```text
https://static-cdn.jtvnw.net/emoticons/v2/<emote-id>/static/light/1.0
```

They are cached in memory per process. Failed fetches are remembered so they
are not retried. Prefetching happens in the background when a message arrives,
so the first occurrence of an emote renders as `[emote-name]` text until the
image is cached.

Images are drawn with the kitty graphics protocol as 2 columns x 1 row inline
images:

```text
ESC _ G a=T,f=100,c=2,r=1,q=2;<base64 png> ESC \
```

Payloads longer than 4096 base64 characters are split into chunks: the first
chunk has `m=1`, intermediate chunks are `ESC _ G m=1;...`, and the final chunk
is `ESC _ G m=0;...`.

## HTTP

All requests use a shared client with a 10 second timeout and the headers
`Client-Id: <client id>` and `Authorization: Bearer <token>` (the validate
endpoint uses `Authorization: OAuth <token>` instead).

| Endpoint                                | Purpose                  |
| --------------------------------------- | ------------------------ |
| `GET /helix/streams/followed`            | Live followed channels   |
| `GET /helix/users`                      | Authenticated user       |
| `POST /helix/chat/messages`              | Send chat message        |
| `POST /helix/eventsub/subscriptions`     | Subscribe to chat events |
| `POST /oauth2/device`                    | Start device login       |
| `POST /oauth2/token`                     | Poll device login        |
| `GET /oauth2/validate`                   | Check saved token        |

Non-200 responses are surfaced as errors containing the status code and
response body.

## Errors

Authentication failures quit the TUI with a message such as:

```text
Error: none of the channels that you follow are live ATM
```

`mpv not found in PATH` is reported when MPV is missing. Chat window spawn
failures print `Failed to open chat window: <error>` but playback continues.

## Non-Goals

No anonymous watching, channel search, VODs, clips, stream quality selection,
integrated chat inside the main TUI, Windows support on `main`, or token
refresh (see above).
