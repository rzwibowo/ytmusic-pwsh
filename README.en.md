# ytplayer go

🌐 **Language:** [Indonesia](README.md) · **English** · [Basa Jawa](README.jv.md)

A terminal-based YouTube music player with an interactive interface, headless playback via the VLC HTTP interface, SponsorBlock integration, synced lyrics, and three themes including retro Walkman modes.

## Screenshots

### ASCII Cover Art & SponsorBlock (`Walkman Hitam`)
![Walkman Cover Art and SponsorBlock](docs/screenshots/walkman-cover.png)

### Walkman Hitam & Synced Lyrics (`t 2`)
![Walkman Hitam and Lyrics](docs/screenshots/walkman-hitam.png)

### Walkman Orange (`t 3`)
![Walkman Orange](docs/screenshots/walkman-orange.png)

### Original (`t 1`)
![Original](docs/screenshots/original.png)

## Features

- **Search & Playback**: search YouTube (`search`, `searchplay`, `searchqueue`), play direct URLs (`playurl`), load YouTube playlists, or import public playlists from a channel/profile.
- **SponsorBlock (`F3`)**: automatically skips non-music segments (`sponsor`, `intro`, `outro`, `selfpromo`, `interaction`, `preview`, `music_offtopic`, `filler`) and highlights skippable ranges with `▒` on the progress bar.
- **3 Themes (`F10`)**:
  - `1` — **Original**
  - `2` — **Walkman Hitam** (Black)
  - `3` — **Walkman Orange**
- **Headless VLC Playback**: controlled through the VLC HTTP interface with automatic initial stream retry, next-track preloading, and local audio cache management.
- **Playlist Navigation**: queue, **Repeat Playlist (`F4`)**, **Shuffle (`F7`)**, **YouTube Auto Recommendation (`F8`)** (works for search results, playlists, and YouTube `playurl` links), plus a Local Playlist Manager.
- **Lyrics & Cover Art**: synced lyrics from LRCLIB (`F6` / `lyrics`) and terminal cover thumbnails in **ASCII art** or **true-color block** mode (`F9` / `thumbnail` / `thumb`).
- **Windows Integration**: sends *Now Playing* metadata (title, artist, playback state, elapsed/total progress) to **Windows Media Controls (SMTC)** and listens to **global media keys** (`Play/Pause`, `Stop`, `Next`, `Prev`) even when the terminal is not focused.
- **Autocomplete (`Tab`)**: completes commands and aliases at the prompt.

## Keyboard Shortcuts

| Key | Action |
|---|---|
| `Space` | Play / Pause |
| `Left` / `Right` | Previous / Next track |
| `Ctrl+Left` / `Ctrl+Right` | Rewind / Forward 10 seconds |
| `Up` / `Down` | Show previous / next playlist items |
| `F1` | Show help |
| `F3` | Toggle SponsorBlock (`ON` / `OFF`) |
| `F4` | Toggle Repeat Playlist (`ON` / `OFF`) |
| `F5` | Show full playlist |
| `F6` | Toggle Interactive Lyrics (`ON` / `OFF`) |
| `F7` | Toggle Shuffle (`ON` / `OFF`) |
| `F8` | Toggle Auto Recommendation (`ON` / `OFF`) |
| `F9` | Toggle Auto Thumbnail (`ON` / `OFF`) |
| `F10` | Cycle theme (`1: Original` -> `2: Walkman Hitam` -> `3: Walkman Orange`) |
| Media Keys | Global Play/Pause, Stop, Next Track, Previous Track |

## Commands

| Command | Alias | Description |
|---|---|---|
| `search <keyword>` | `s` | Search YouTube |
| `searchplay <keyword>` | `sip` | Search and immediately play the first result |
| `searchqueue <keyword>` | `siq` | Search and immediately queue the first result |
| `plays <number>` | `ps` | Play a search result |
| `queues <number>` | `qs` | Add a search result to the queue |
| `thumbs <number>` | `tbs` | Show a search result thumbnail |
| `playurl <url>` | `pu` | Play a direct media or YouTube URL |
| `play <number>` | `p` | Play a song from the current playlist |
| `queue <number>` / `queue` | `q` | Add playlist song to queue / show queue |
| `pause` / `resume` / `stop` / `next` / `prev` | — | Playback control |
| `playlist load <url>` | `plld` | Load a YouTube playlist URL |
| `playlist save` | `plsv` | Save the loaded URL playlist to the local library |
| `playlist show` | `plsh` | Show the full active playlist |
| `playlist manager` | `plmg` | Show local playlist library |
| `playlist use <n>` | `plus` | Select a local playlist without playing |
| `playlist play <n>` | `plpy` | Select and play a local playlist |
| `playlist delete <n>` | `pldl` | Delete a local playlist |
| `profile load <url\|@handle>` | `pfld` | Load public playlists from a YouTube channel |
| `profile show` | `pfsh` | Show profile playlist results |
| `profile add <n\|all>` | `pfad` | Import profile playlist(s) to the local library |
| `sponsorblock on\|off` | `sb` | Enable/disable SponsorBlock (`sb` alone toggles) |
| `repeat on\|off` | — | Enable/disable Repeat Playlist |
| `shuffle on\|off` | — | Enable/disable Shuffle |
| `autorec on\|off` | — | Enable/disable Auto Recommendation |
| `theme <1\|2\|3>` | `t` | Switch theme (`1` Original, `2` Walkman Hitam, `3` Walkman Orange) |
| `lyrics` | `ly` | Show song lyrics |
| `thumbnail` / `thumb` | `tb` | Toggle auto cover thumbnail (same as `F9`, or use `on\|off`) |
| `thumb ascii\|block` | — | Switch cover art between ASCII art and block mode |
| `now` | — | Show thumbnail and lyrics |
| `status` / `cache` / `help` / `quit` | — | Playback status, cache usage, help, exit |

## Requirements

- Go 1.25+ (to build from source)
- VLC media player
- `yt-dlp` and Node.js (or another `yt-dlp`-supported JS runtime: `deno`, `node`, `bun`, `quickjs`)
- Internet connection (Windows for SMTC & global media keys integration)

## Setup

Run:

```bat
setup.bat
```

Setup detects VLC and Node.js, downloads `yt-dlp.exe`, creates `config.json`, and builds `ytplayer.exe`.

## Running

```bat
runplayer.bat
```

Or run the executable directly:

```powershell
.\ytplayer.exe
```

Override the VLC HTTP port if needed:

```powershell
.\ytplayer.exe -http-port 9595
```

Local configuration is stored in `config.json` (intentionally gitignored because it holds machine-specific executable paths), while player state and saved playlists live in `data/`.

## Manual Build

```powershell
$env:GOCACHE = "$PWD\.gocache"
go vet ./...
go build -o ytplayer.exe .
```

The legacy PowerShell version remains in `playerv2.ps1` for reference.

## Disclaimer & Legal Notice

- **No Affiliation**: This is an independent open-source project and is **not affiliated with, endorsed by, sponsored by, or officially connected to** **YouTube / Google LLC**, **Sony Corporation**, **SponsorBlock**, or **LRCLIB**.
- **Trademarks & Copyright**: **YouTube** is a trademark of Google LLC. **WALKMAN** is a registered trademark of **Sony Corporation**. All trademarks, service marks, and copyrights belong to their respective owners and are fully respected. The "Walkman" themes included in this project are purely a nostalgic visual tribute and do not represent an official Sony product.
- **Intended Use & Anti-Piracy**: This software is intended solely for personal, non-commercial playback of publicly accessible streams or content you are authorized to access using third-party tools (`yt-dlp` and VLC). This project **does not** host, mirror, redistribute, or encourage media piracy or copyright infringement. Users are solely responsible for complying with applicable copyright laws and the Terms of Service of any third-party services accessed.

