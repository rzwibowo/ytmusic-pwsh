package main

import (
	"image"
	"image/color"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestLoadConfigAcceptsUTF8BOM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	data := append([]byte{0xEF, 0xBB, 0xBF}, []byte(`{"httpPort":9595}`)...)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPPort != 9595 {
		t.Fatalf("HTTPPort = %d, want 9595", cfg.HTTPPort)
	}
}

func TestProfilePlaylistsURL(t *testing.T) {
	tests := map[string]string{
		"@openai":                          "https://www.youtube.com/@openai/playlists",
		"https://youtube.com/@openai":      "https://youtube.com/@openai/playlists",
		"https://youtube.com/@x/playlists": "https://youtube.com/@x/playlists",
		"https://example.com/@openai":      "",
	}
	for input, want := range tests {
		if got := profilePlaylistsURL(input); got != want {
			t.Errorf("profilePlaylistsURL(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestSongFromYtEntryUsesChannelMetadata(t *testing.T) {
	got := songFromYtEntry(ytEntry{ID: "abc", Title: "A Song", Channel: "A Channel"})
	if got.Channel != "A Channel" {
		t.Fatalf("Channel = %q, want A Channel", got.Channel)
	}
}

func TestSongFromYtEntryFallsBackToUploader(t *testing.T) {
	got := songFromYtEntry(ytEntry{ID: "abc", Title: "A Song", Uploader: "An Uploader"})
	if got.Channel != "An Uploader" {
		t.Fatalf("Channel = %q, want An Uploader", got.Channel)
	}
}

func TestSongFromYtEntryKeepsArtistMetadata(t *testing.T) {
	got := songFromYtEntry(ytEntry{ID: "abc", Title: "Official Video", Artist: "An Artist", Track: "A Song"})
	if got.Artist != "An Artist" || got.Track != "A Song" {
		t.Fatalf("metadata = %q, %q; want An Artist, A Song", got.Artist, got.Track)
	}
}

func TestNowPlayingTitleUsesArtistMetadata(t *testing.T) {
	got := Song{Title: "Official Video", Artist: "An Artist", Track: "A Song"}.nowPlayingTitle()
	if got != "A Song - An Artist" {
		t.Fatalf("nowPlayingTitle() = %q, want A Song - An Artist", got)
	}
}

func TestNowPlayingTitleOmitsMissingArtist(t *testing.T) {
	got := Song{Title: "A Song"}.nowPlayingTitle()
	if got != "A Song" {
		t.Fatalf("nowPlayingTitle() = %q, want A Song", got)
	}
}

func TestLyricsSearchTitle(t *testing.T) {
	got := lyricsSearchTitle("Artist - Song (Official Video) [Live Audio]")
	if got != "Artist - Song" {
		t.Fatalf("lyricsSearchTitle() = %q", got)
	}
}

func TestLyricsQueryUsesMetadataArtistAndTrack(t *testing.T) {
	metadata := &ytEntry{Title: "2112", Artist: "Reality Club", Track: "2112"}
	if got := lyricsQuery("2112", metadata); got != "Reality Club 2112" {
		t.Fatalf("lyricsQuery() = %q, want Reality Club 2112", got)
	}
}

func TestBestLyricsResultPrefersMatchingArtist(t *testing.T) {
	results := []lyricsResult{
		{TrackName: "2112", ArtistName: "Rush", PlainLyrics: "Rush lyrics"},
		{TrackName: "2112", ArtistName: "Reality Club", PlainLyrics: "Reality Club lyrics"},
	}
	got := bestLyricsResult("Reality Club - 2112", results)
	if got == nil || got.ArtistName != "Reality Club" {
		t.Fatalf("bestLyricsResult() = %#v, want Reality Club", got)
	}
}

func TestBestLyricsResultRejectsDifferentArtist(t *testing.T) {
	results := []lyricsResult{
		{TrackName: "2112", ArtistName: "Rush", PlainLyrics: "Rush lyrics"},
	}
	if got := bestLyricsResult("Reality Club - 2112", results); got != nil {
		t.Fatalf("bestLyricsResult() = %#v, want nil", got)
	}
}

func TestThumbnailRenderSizeUsesFixedRows(t *testing.T) {
	width, pixelHeight := thumbnailRenderSize(image.Rect(0, 0, 480, 360), 0, 2)
	if width != 8 || pixelHeight != 4 {
		t.Fatalf("thumbnailRenderSize() = %d, %d, want 8, 4", width, pixelHeight)
	}
}

func TestThumbnailRenderSizeKeepsConfiguredWidth(t *testing.T) {
	width, pixelHeight := thumbnailRenderSize(image.Rect(0, 0, 480, 360), 32, 0)
	if width != 32 || pixelHeight != 24 {
		t.Fatalf("thumbnailRenderSize() = %d, %d, want 32, 24", width, pixelHeight)
	}
}

func TestStatusLines(t *testing.T) {
	p := &player{autoRecommend: true, shuffle: true, currentSong: &Song{Title: "A Song", Artist: "An Artist"}}
	lines := p.statusLines(&vlcStatus{State: "playing", Position: .5, Time: 65, Length: 130}, 60)
	if lines[0] != "[> PLAYING] A Song - An Artist" {
		t.Fatalf("title line = %q", lines[0])
	}
	if lines[1] != "[▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓█░░░░░░░░░░░░░░░░░░░░░░] 1:05 / 2:10" {
		t.Fatalf("seek line = %q", lines[1])
	}
	if lines[2] != "AUTO REC (F8) ON | SHUFFLE (F7) ON | Space Play/Pause | L..." {
		t.Fatalf("shortcut line = %q", lines[2])
	}
}

func TestAutoNextIgnoresStartupStoppedWithoutProgress(t *testing.T) {
	p := &player{currentSong: &Song{Title: "A Song"}}
	if p.autoNext(&vlcStatus{State: "playing"}) {
		t.Fatal("autoNext() advanced on startup playing status")
	}
	if p.autoAdvanceArmed {
		t.Fatal("autoAdvanceArmed = true without playback progress")
	}
	if p.autoNext(&vlcStatus{State: "stopped"}) {
		t.Fatal("autoNext() advanced after startup stopped status")
	}
}

func TestAutoNextArmsAfterPlaybackProgress(t *testing.T) {
	p := &player{
		currentSong:  &Song{Title: "A Song"},
		playlist:     []Song{{Title: "A Song"}, {Title: "Next Song"}},
		currentIndex: 0,
	}
	if p.autoNext(&vlcStatus{State: "playing", Time: 1}) {
		t.Fatal("autoNext() advanced while playing")
	}
	if !p.autoAdvanceArmed {
		t.Fatal("autoAdvanceArmed = false after playback progress")
	}
}

func TestSafeID(t *testing.T) {
	if got := safeID("PL/a:b?c"); got != "PL_a_b_c" {
		t.Fatalf("safeID() = %q", got)
	}
}

func TestIsYtDlpLoginRequired(t *testing.T) {
	cases := []struct {
		message string
		want    bool
	}{
		{"ERROR: Sign in to confirm you're not a bot.", true},
		{"ERROR: This video is not available", false},
		{"ERROR: [youtube] abc: HTTP Error 403: Forbidden", true},
		{"ERROR: [youtube] abc: HTTP Error 429: Too Many Requests", true},
		{"Too many requests, try again later", true},
		{"Use --cookies-from-browser to pass cookies", true},
		{"ERROR: Video unavailable", false},
	}
	for _, tc := range cases {
		if got := isYtDlpLoginRequired(tc.message); got != tc.want {
			t.Errorf("isYtDlpLoginRequired(%q) = %v, want %v", tc.message, got, tc.want)
		}
	}
}

func TestPlaySearchResultClearsPlaylist(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "s2.webm"), []byte("audio"), 0o644); err != nil {
		t.Fatal(err)
	}

	p := &player{
		cfg: Config{
			HTTPPort: srv.Listener.Addr().(*net.TCPAddr).Port,
			DataDir:  dir,
			CacheDir: dir,
		},
		httpClient:    srv.Client(),
		playlist:      []Song{{ID: "old1", Title: "Old 1"}, {ID: "s2", Title: "Old Copy"}, {ID: "old3", Title: "Old 3"}},
		queue:         []Song{{ID: "old3", Title: "Old 3"}},
		currentSource: &PlaylistSource{ID: "PL123", Title: "Loaded"},
		searchResults: []Song{{ID: "s1", Title: "Search 1"}, {ID: "s2", Title: "Search 2"}},
	}

	p.playSearchResult("2")

	if len(p.playlist) != 1 || p.playlist[0].ID != "s2" {
		t.Fatalf("playlist = %#v, want single search song s2", p.playlist)
	}
	if p.currentIndex != 0 || p.currentSong == nil || p.currentSong.ID != "s2" {
		t.Fatalf("currentIndex=%d currentSong=%#v, want 0 and s2", p.currentIndex, p.currentSong)
	}
	if p.currentSource != nil || len(p.queue) != 0 {
		t.Fatalf("currentSource=%#v queue=%#v, want nil and empty", p.currentSource, p.queue)
	}
}

func TestYtDlpJSRuntimeArg(t *testing.T) {
	cases := map[string]string{
		"":                                      "node",
		"node":                                  "node",
		"node.exe":                              "node",
		`node:C:\Program Files\nodejs\node.exe`: `node:C:\Program Files\nodejs\node.exe`,
		`C:\Program Files\nodejs\node.exe`:      `node:C:\Program Files\nodejs\node.exe`,
		"/usr/bin/deno":                         "deno:/usr/bin/deno",
		`C:\tools\qjs.exe`:                      `quickjs:C:\tools\qjs.exe`,
		`C:\tools\bun.exe`:                      `bun:C:\tools\bun.exe`,
	}
	for input, want := range cases {
		if got := ytDlpJSRuntimeArg(input); got != want {
			t.Errorf("ytDlpJSRuntimeArg(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestYtDlpCommonArgs(t *testing.T) {
	p := &player{cfg: Config{JSRuntime: `C:\Program Files\nodejs\node.exe`}}
	got := p.ytDlpCommonArgs()
	want := []string{
		"--js-runtimes", `node:C:\Program Files\nodejs\node.exe`,
		"--extractor-args", "youtube:player_client=default,-tv_samsung",
	}
	if len(got) != len(want) {
		t.Fatalf("len(ytDlpCommonArgs()) = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("ytDlpCommonArgs()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestWalkmanOrangeStatusLines(t *testing.T) {
	for _, tc := range []struct {
		mode  int
		label string
	}{
		{themeWalkmanBlack, "HITAM"},
		{themeWalkmanOrange, "ORANGE"},
	} {
		p := &player{
			themeMode:    tc.mode,
			currentIndex: 3,
			playlist:     make([]Song, 28),
			currentSong:  &Song{Title: "I do know why...", Artist: "Nelixon"},
		}
		status := &vlcStatus{State: "playing", Position: .5, Time: 45, Length: 93}
		lines := p.statusLines(status, 60)
		if len(lines) != p.expectedStatusLinesCount() || len(lines) != 5 {
			t.Fatalf("mode %d len(statusLines) = %d, expected = %d (want 5)", tc.mode, len(lines), p.expectedStatusLinesCount())
		}
		if !strings.Contains(lines[0], walkmanLogo+" WALKMAN") || !strings.Contains(lines[0], "04/28") {
			t.Fatalf("mode %d walkman header line = %q", tc.mode, lines[0])
		}
		if !strings.HasPrefix(lines[1], "(  > ) PLAYING |") {
			t.Fatalf("mode %d status title line = %q, want prefix '(  > ) PLAYING |'", tc.mode, lines[1])
		}
		if paused := p.statusLines(&vlcStatus{State: "paused"}, 60); !strings.HasPrefix(paused[1], "( || ) PAUSED |") {
			t.Fatalf("mode %d paused line = %q, want prefix '( || ) PAUSED |'", tc.mode, paused[1])
		}
		if stopped := p.statusLines(&vlcStatus{State: "stopped"}, 60); !strings.HasPrefix(stopped[1], "( [] ) STOPPED |") {
			t.Fatalf("mode %d stopped line = %q, want prefix '( [] ) STOPPED |'", tc.mode, stopped[1])
		}

		p.showSyncedLyrics = true
		linesWithLyrics := p.statusLines(status, 60)
		if len(linesWithLyrics) != p.expectedStatusLinesCount() || len(linesWithLyrics) != 8 {
			t.Fatalf("mode %d len(statusLines with lyrics) = %d, expected = %d (want 8)", tc.mode, len(linesWithLyrics), p.expectedStatusLinesCount())
		}

		idleHeader := walkmanHeaderLine(-1, 0, 60, tc.label)
		if !strings.Contains(idleHeader, tc.label) {
			t.Fatalf("idle header %q missing label %q", idleHeader, tc.label)
		}
	}

	orangePlayer := &player{themeMode: themeWalkmanOrange}
	if !strings.Contains(orangePlayer.theme().reset, walkmanBgOrange) {
		t.Fatalf("themeWalkmanOrange reset = %q, want walkmanBgOrange", orangePlayer.theme().reset)
	}
	orangeTheme := orangePlayer.theme()
	formatted := formatStatusTitleLine(orangeTheme, orangeTheme.badgePlaying, orangeTheme.playing, "(  > ) PLAYING | Song")
	if !strings.Contains(formatted, orangeTheme.badgePlaying+"(  > )"+orangeTheme.reset) {
		t.Fatalf("formatted status title line = %q, missing badge highlight", formatted)
	}
	if got := orangePlayer.consoleTitle("", ""); got != walkmanLogo+" Walkman — ytplayer go" {
		t.Fatalf("walkman idle consoleTitle = %q", got)
	}
	if got := orangePlayer.consoleTitle(">", "Song"); got != "> Song — "+walkmanLogo+" Walkman" {
		t.Fatalf("walkman playing consoleTitle = %q", got)
	}
}

func TestThemeCommands(t *testing.T) {
	p := &player{cfg: Config{DataDir: t.TempDir()}, themeMode: themeOriginal}
	if !p.execute("t 2") || p.themeMode != themeWalkmanBlack {
		t.Fatalf("t 2: themeMode = %d, want %d", p.themeMode, themeWalkmanBlack)
	}
	if !p.execute("t 3") || p.themeMode != themeWalkmanOrange {
		t.Fatalf("t 3: themeMode = %d, want %d", p.themeMode, themeWalkmanOrange)
	}
	if !p.execute("t 1") || p.themeMode != themeOriginal {
		t.Fatalf("t 1: themeMode = %d, want %d", p.themeMode, themeOriginal)
	}
	if !p.execute("theme hitam") || p.themeMode != themeWalkmanBlack {
		t.Fatalf("theme hitam: themeMode = %d, want %d", p.themeMode, themeWalkmanBlack)
	}
	if !p.execute("theme orange") || p.themeMode != themeWalkmanOrange {
		t.Fatalf("theme orange: themeMode = %d, want %d", p.themeMode, themeWalkmanOrange)
	}
	if !p.execute("theme original") || p.themeMode != themeOriginal {
		t.Fatalf("theme original: themeMode = %d, want %d", p.themeMode, themeOriginal)
	}
	if !p.execute("__toggle_theme") || p.themeMode != themeWalkmanBlack {
		t.Fatalf("cycle 1: themeMode = %d, want %d", p.themeMode, themeWalkmanBlack)
	}
	if !p.execute("__toggle_theme") || p.themeMode != themeWalkmanOrange {
		t.Fatalf("cycle 2: themeMode = %d, want %d", p.themeMode, themeWalkmanOrange)
	}
	if !p.execute("__toggle_theme") || p.themeMode != themeOriginal {
		t.Fatalf("cycle 3: themeMode = %d, want %d", p.themeMode, themeOriginal)
	}
}

func TestThumbnailPixelRGBOrangeMode(t *testing.T) {
	c := color.RGBA{R: 100, G: 150, B: 200, A: 255}
	r, g, b := thumbnailPixelRGB(c, false)
	if r != 100 || g != 150 || b != 200 {
		t.Fatalf("default RGB = (%d,%d,%d), want (100,150,200)", r, g, b)
	}
	r, g, b = thumbnailPixelRGB(c, true)
	if !(r > g && g > b) {
		t.Fatalf("orange RGB = (%d,%d,%d), want amber tint (r > g > b)", r, g, b)
	}
}

func TestSongMediaMetadata(t *testing.T) {
	title, artist := (Song{Title: "Official Video", Channel: "Label", Artist: "Nelixon", Track: "I do know why..."}).mediaMetadata()
	if title != "I do know why..." || artist != "Nelixon" {
		t.Fatalf("Track+Artist = (%q, %q), want (I do know why..., Nelixon)", title, artist)
	}

	title, artist = (Song{Title: "Fallback Song", Channel: "Channel Name"}).mediaMetadata()
	if title != "Fallback Song" || artist != "Channel Name" {
		t.Fatalf("Title+Channel = (%q, %q), want (Fallback Song, Channel Name)", title, artist)
	}

	title, artist = (Song{Title: "Only Title"}).mediaMetadata()
	if title != "Only Title" || artist != "" {
		t.Fatalf("Only Title = (%q, %q), want (Only Title, \"\")", title, artist)
	}
}

func TestNextIndexRepeatPlaylist(t *testing.T) {
	songs := []Song{{ID: "1", Title: "Song 1"}, {ID: "2", Title: "Song 2"}}

	p := &player{playlist: songs, currentIndex: 0}
	if got := p.nextIndex(); got != 1 {
		t.Fatalf("nextIndex() from 0 = %d, want 1", got)
	}

	p.currentIndex = 1
	p.repeatPlaylist = false
	if got := p.nextIndex(); got != -1 {
		t.Fatalf("nextIndex() at end with repeat=false = %d, want -1", got)
	}

	p.repeatPlaylist = true
	if got := p.nextIndex(); got != 0 {
		t.Fatalf("nextIndex() at end with repeat=true = %d, want 0", got)
	}
}

func TestRepeatCommands(t *testing.T) {
	p := &player{cfg: Config{DataDir: t.TempDir()}}
	if !p.execute("repeat on") || !p.repeatPlaylist {
		t.Fatalf("repeat on: repeatPlaylist = %v, want true", p.repeatPlaylist)
	}
	if !p.execute("repeat off") || p.repeatPlaylist {
		t.Fatalf("repeat off: repeatPlaylist = %v, want false", p.repeatPlaylist)
	}
	if !p.execute("__toggle_repeat") || !p.repeatPlaylist {
		t.Fatalf("__toggle_repeat: repeatPlaylist = %v, want true", p.repeatPlaylist)
	}
}

func TestIsPlayableRecommendation(t *testing.T) {
	known := map[string]bool{"known1": true}
	cases := []struct {
		name  string
		entry ytEntry
		want  bool
	}{
		{"valid", ytEntry{ID: "vid1", Title: "Good Song"}, true},
		{"seed", ytEntry{ID: "seed1", Title: "Seed Song"}, false},
		{"known", ytEntry{ID: "known1", Title: "Already Played"}, false},
		{"private", ytEntry{ID: "vid2", Title: "[Private video]"}, false},
		{"deleted", ytEntry{ID: "vid3", Title: "[Deleted video]"}, false},
		{"unavailable", ytEntry{ID: "vid4", Title: "[Unavailable video]"}, false},
		{"upcoming", ytEntry{ID: "vid5", Title: "Premiere", LiveStatus: "is_upcoming"}, false},
	}
	for _, tc := range cases {
		if got := isPlayableRecommendation(tc.entry, "seed1", known); got != tc.want {
			t.Errorf("%s: isPlayableRecommendation() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestAutoNextRecoversFailedPendingPlayback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "rec2.webm"), []byte("audio"), 0o644); err != nil {
		t.Fatal(err)
	}

	p := &player{
		cfg: Config{
			HTTPPort: srv.Listener.Addr().(*net.TCPAddr).Port,
			DataDir:  dir,
			CacheDir: dir,
		},
		httpClient:        srv.Client(),
		autoRecommend:     true,
		playlist:          []Song{{ID: "s1", Title: "Song 1"}},
		currentIndex:      0,
		recQueue:          []Song{{ID: "rec2", Title: "Recommended 2"}},
		playbackPending:   true,
		playbackStartedAt: time.Now().Add(-2 * time.Second),
	}
	p.currentSong = &p.playlist[0]

	if !p.autoNext(&vlcStatus{State: "stopped"}) {
		t.Fatal("autoNext() = false on failed pending playback, want true")
	}
	if p.currentSong == nil || p.currentSong.ID != "rec2" {
		t.Fatalf("currentSong = %#v, want rec2", p.currentSong)
	}
	if p.streamFailRetries != 1 {
		t.Fatalf("streamFailRetries = %d, want 1", p.streamFailRetries)
	}

	// Manual stop (playbackPending=false) must not auto-advance.
	p.playbackPending = false
	p.autoAdvanceArmed = false
	if p.autoNext(&vlcStatus{State: "stopped"}) {
		t.Fatal("autoNext() advanced after manual stop")
	}
}

func TestDefaultThemeLyricIconVisible(t *testing.T) {
	p := &player{
		themeMode:        themeOriginal,
		showSyncedLyrics: true,
		currentSong:      &Song{Title: "A Song"},
		currentLyrics:    []LyricLine{{TimeSeconds: 0, Text: "Hello world"}},
	}
	if got := p.theme().lyricActive; got != ansiBrightYellow {
		t.Fatalf("default lyricActive = %q, want %q", got, ansiBrightYellow)
	}
	lines := p.statusLines(&vlcStatus{State: "playing", Time: 1, Length: 60}, 80)
	if lines[3] != " ♪ Hello world" {
		t.Fatalf("active lyric line = %q, want %q", lines[3], " ♪ Hello world")
	}
}

func TestASCIIThumbnail(t *testing.T) {
	if len(asciiRamp) < 60 {
		t.Fatalf("len(asciiRamp) = %d, want >= 60 for detailed ASCII shading", len(asciiRamp))
	}
	chDark, _, _, _, _, _, _ := asciiCell(5, 5, 5)
	chBright, fr, fg, fb, br, bg, bb := asciiCell(240, 120, 60)
	chBlue, _, _, _, _, _, _ := asciiCell(20, 110, 220)
	if chDark != ' ' {
		t.Fatalf("dark pixel char = %q, want ' '", chDark)
	}
	if chBright == ' ' || chBlue == ' ' || chBlue == '.' {
		t.Fatalf("vivid pixels mapped too sparse: bright=%q blue=%q", chBright, chBlue)
	}
	if !(fr > br && fg > bg && fb > bb) {
		t.Fatalf("foreground (%d,%d,%d) should be brighter than background (%d,%d,%d)", fr, fg, fb, br, bg, bb)
	}

	// Ensure sampleCellRGB preserves original blue across all themes when amberTint=false.
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			img.Set(x, y, color.RGBA{R: 15, G: 95, B: 210, A: 255})
		}
	}
	sr, sg, sb := sampleCellRGB(img, 0, 0, 2, 2, false)
	if sr != 15 || sg != 95 || sb != 210 {
		t.Fatalf("sampleCellRGB(false) = (%d,%d,%d), want (15,95,210)", sr, sg, sb)
	}

	cols, rows := asciiThumbnailSize(image.Rect(0, 0, 480, 360), 48, 0)
	if cols != 48 || rows != 18 {
		t.Fatalf("asciiThumbnailSize() = %d, %d, want 48, 18", cols, rows)
	}

	p := &player{cfg: Config{DataDir: t.TempDir(), ThumbnailWidth: 32}}
	if w := p.thumbnailRenderWidth(); w < 48 {
		t.Fatalf("ASCII thumbnailRenderWidth() = %d, want >= 48", w)
	}
	if !p.execute("thumb block") || !p.blockThumbnail {
		t.Fatalf("thumb block: blockThumbnail = %v, want true", p.blockThumbnail)
	}
	if !p.execute("thumb ascii") || p.blockThumbnail {
		t.Fatalf("thumb ascii: blockThumbnail = %v, want false", p.blockThumbnail)
	}

	r1 := (&player{themeMode: themeOriginal}).thumbnailMaxRows()
	r2 := (&player{themeMode: themeWalkmanBlack}).thumbnailMaxRows()
	r3 := (&player{themeMode: themeWalkmanOrange}).thumbnailMaxRows()
	if r1 != r2 || r2 != r3 {
		t.Fatalf("thumbnailMaxRows() differs across themes: (%d, %d, %d)", r1, r2, r3)
	}
}

func TestYouTubeVideoID(t *testing.T) {
	cases := []struct {
		song *Song
		want string
	}{
		{&Song{ID: "Nskf70DMR60"}, "Nskf70DMR60"},
		{&Song{ID: "https://www.youtube.com/watch?v=Nskf70DMR60", SourceURL: "https://www.youtube.com/watch?v=Nskf70DMR60"}, "Nskf70DMR60"},
		{&Song{ID: "https://youtu.be/Nskf70DMR60", SourceURL: "https://youtu.be/Nskf70DMR60"}, "Nskf70DMR60"},
		{&Song{ID: "https://www.youtube.com/shorts/abc123XYZ00", SourceURL: "https://www.youtube.com/shorts/abc123XYZ00"}, "abc123XYZ00"},
		{&Song{ID: "https://example.com/audio.mp3", SourceURL: "https://example.com/audio.mp3"}, ""},
	}
	for _, tc := range cases {
		if got := youtubeVideoID(tc.song); got != tc.want {
			t.Errorf("youtubeVideoID(%+v) = %q, want %q", tc.song, got, tc.want)
		}
	}
}

func TestMergeSkipSegments(t *testing.T) {
	entries := []sponsorBlockEntry{
		{Category: "music_offtopic", ActionType: "skip", Segment: []float64{0, 27.593}},
		{Category: "intro", ActionType: "skip", Segment: []float64{0, 27.429}},
		{Category: "poi_highlight", ActionType: "poi", Segment: []float64{45, 45}},
		{Category: "music_offtopic", ActionType: "skip", Segment: []float64{264.473, 305.061}},
	}
	got := mergeSkipSegments(entries)
	if len(got) != 2 {
		t.Fatalf("len(mergeSkipSegments) = %d, want 2 (%#v)", len(got), got)
	}
	if got[0].Start != 0 || got[0].End != 27.593 {
		t.Fatalf("merged[0] = %+v, want [0, 27.593]", got[0])
	}
	if got[1].Start != 264.473 || got[1].End != 305.061 {
		t.Fatalf("merged[1] = %+v, want [264.473, 305.061]", got[1])
	}
}

func TestSponsorBlockFetchAndSkip(t *testing.T) {
	var vlcCommands []string
	vlcSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		vlcCommands = append(vlcCommands, r.URL.RawQuery)
		w.WriteHeader(http.StatusOK)
	}))
	defer vlcSrv.Close()

	sbSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"category":"music_offtopic","actionType":"skip","segment":[0,27.593]},
			{"category":"intro","actionType":"skip","segment":[0,27.429]},
			{"category":"music_offtopic","actionType":"skip","segment":[264.473,305.061]}
		]`))
	}))
	defer sbSrv.Close()

	p := &player{
		cfg: Config{
			HTTPPort: vlcSrv.Listener.Addr().(*net.TCPAddr).Port,
			DataDir:  t.TempDir(),
		},
		httpClient:      vlcSrv.Client(),
		sponsorBlock:    true,
		sponsorBlockURL: sbSrv.URL,
		currentSong:     &Song{ID: "Nskf70DMR60", Title: "Test Song"},
	}

	p.setSkipSegments("Nskf70DMR60", nil)
	p.fetchSponsorBlock("Nskf70DMR60")

	if !p.checkSponsorBlock(&vlcStatus{State: "playing", Time: 0, Length: 305}) {
		t.Fatal("checkSponsorBlock() at t=0 = false, want true")
	}
	if len(vlcCommands) != 1 || vlcCommands[0] != "command=seek&val=28" {
		t.Fatalf("vlcCommands after intro skip = %v, want [command=seek&val=28]", vlcCommands)
	}
	// Repeating poll at t=10 should not re-skip the already skipped intro.
	if p.checkSponsorBlock(&vlcStatus{State: "playing", Time: 10, Length: 305}) {
		t.Fatal("checkSponsorBlock() re-skipped already skipped segment")
	}
	// Outro near end should trigger pl_stop so autoNext advances.
	if !p.checkSponsorBlock(&vlcStatus{State: "playing", Time: 265, Length: 305}) {
		t.Fatal("checkSponsorBlock() at outro = false, want true")
	}
	if len(vlcCommands) != 2 || vlcCommands[1] != "command=pl_stop" {
		t.Fatalf("vlcCommands after outro skip = %v, want [command=seek&val=28 command=pl_stop]", vlcCommands)
	}

	// Verify toggle commands.
	if !p.execute("sb off") || p.sponsorBlock {
		t.Fatalf("sb off: sponsorBlock = %v, want false", p.sponsorBlock)
	}
	if !p.execute("sb on") || !p.sponsorBlock {
		t.Fatalf("sb on: sponsorBlock = %v, want true", p.sponsorBlock)
	}
	if !p.execute("__toggle_sponsorblock") || p.sponsorBlock {
		t.Fatalf("__toggle_sponsorblock: sponsorBlock = %v, want false", p.sponsorBlock)
	}
}

func TestNextIndexAutoRecommendForYouTubePlayURL(t *testing.T) {
	p := &player{
		autoRecommend: true,
		playlist: []Song{{
			ID:        "https://www.youtube.com/watch?v=Nskf70DMR60",
			Title:     "https://www.youtube.com/watch?v=Nskf70DMR60",
			SourceURL: "https://www.youtube.com/watch?v=Nskf70DMR60",
		}},
		currentIndex: 0,
		recQueue: []Song{
			{ID: "Nskf70DMR60", Title: "Duplicate Seed"},
			{ID: "rec2", Title: "Recommended Track"},
		},
	}
	p.currentSong = &p.playlist[0]

	if got := p.nextIndex(); got != 1 {
		t.Fatalf("nextIndex() = %d, want 1", got)
	}
	if len(p.playlist) != 2 || p.playlist[1].ID != "rec2" {
		t.Fatalf("playlist after nextIndex = %#v, want rec2 appended", p.playlist)
	}

	nonYT := &player{
		autoRecommend: true,
		playlist:      []Song{{ID: "https://example.com/song.mp3", SourceURL: "https://example.com/song.mp3"}},
		currentIndex:  0,
		recQueue:      []Song{{ID: "rec3", Title: "Should Not Pick"}},
	}
	nonYT.currentSong = &nonYT.playlist[0]
	if got := nonYT.nextIndex(); got != -1 {
		t.Fatalf("nextIndex() for non-YouTube URL = %d, want -1", got)
	}
}

func TestAutoNextRetriesCurrentSongOnceBeforeAdvancing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	dir := t.TempDir()
	for _, name := range []string{"s1.m4a", "rec2.webm"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("audio"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	addr := strings.TrimPrefix(srv.URL, "http://")
	parts := strings.Split(addr, ":")
	port, _ := strconv.Atoi(parts[1])

	p := &player{
		cfg: Config{
			HTTPPort:           port,
			CacheDir:           dir,
			DataDir:            dir,
			PlaylistLibraryDir: dir,
		},
		httpClient:        srv.Client(),
		autoRecommend:     true,
		playlist:          []Song{{ID: "s1", Title: "Song 1"}},
		currentIndex:      0,
		recQueue:          []Song{{ID: "rec2", Title: "Recommended 2"}},
		playbackPending:   true,
		playbackStartedAt: time.Now().Add(-2 * time.Second),
	}
	p.currentSong = &p.playlist[0]

	if !p.autoNext(&vlcStatus{State: "stopped"}) {
		t.Fatal("first autoNext() = false, want true (retry current song)")
	}
	if p.currentSong == nil || p.currentSong.ID != "s1" || !p.streamRetried || !p.playbackPending {
		t.Fatalf("after first retry: song=%#v retried=%v pending=%v", p.currentSong, p.streamRetried, p.playbackPending)
	}

	p.playbackStartedAt = time.Now().Add(-2 * time.Second)
	if !p.autoNext(&vlcStatus{State: "stopped"}) {
		t.Fatal("second autoNext() = false, want true (advance to next)")
	}
	if p.currentSong == nil || p.currentSong.ID != "rec2" || p.streamFailRetries != 1 || p.streamRetried {
		t.Fatalf("after advance: song=%#v failRetries=%d retried=%v", p.currentSong, p.streamFailRetries, p.streamRetried)
	}
}

func TestSponsorBlockProgressBar(t *testing.T) {
	p := &player{
		sponsorBlock: true,
		currentSong:  &Song{ID: "Nskf70DMR60", Title: "Test"},
		skipVideoID:  "Nskf70DMR60",
		skipSegments: []skipSegment{
			{Start: 0, End: 30},
			{Start: 270, End: 300},
		},
	}

	line := p.playbackProgressLine(50, 150, 300, 44, false, p.theme())
	if !strings.Contains(line, "\u2592") {
		t.Fatalf("progress line with SponsorBlock ON missing skip glyph: %q", line)
	}
	if !strings.Contains(line, "\u2588") || !strings.Contains(line, "\u2591") {
		t.Fatalf("progress line missing head/empty glyphs: %q", line)
	}

	colored := p.playbackProgressLine(50, 150, 300, 44, true, p.theme())
	if !strings.Contains(colored, p.theme().barSkip) || !strings.Contains(colored, "\u2592") {
		t.Fatalf("colored progress line missing barSkip color or glyph: %q", colored)
	}

	p.sponsorBlock = false
	offLine := p.playbackProgressLine(50, 150, 300, 44, false, p.theme())
	if strings.Contains(offLine, "\u2592") {
		t.Fatalf("progress line with SponsorBlock OFF still shows skip glyph: %q", offLine)
	}
}

func TestThumbCommandsMatchF9(t *testing.T) {
	p := &player{cfg: Config{DataDir: t.TempDir()}}
	if !p.execute("thumb") || !p.autoThumbnail || p.blockThumbnail {
		t.Fatalf("thumb toggle ON: autoThumbnail=%v blockThumbnail=%v", p.autoThumbnail, p.blockThumbnail)
	}
	if !p.execute("tb") || p.autoThumbnail {
		t.Fatalf("tb toggle OFF: autoThumbnail=%v", p.autoThumbnail)
	}
	if !p.execute("thumbnail on") || !p.autoThumbnail {
		t.Fatalf("thumbnail on: autoThumbnail=%v", p.autoThumbnail)
	}
	if !p.execute("thumb off") || p.autoThumbnail {
		t.Fatalf("thumb off: autoThumbnail=%v", p.autoThumbnail)
	}
	if !p.execute("__toggle_autothumbnail") || !p.autoThumbnail {
		t.Fatalf("__toggle_autothumbnail: autoThumbnail=%v", p.autoThumbnail)
	}
}

func TestAcquireInstanceLock(t *testing.T) {
	name := "Local\\ytplayergo_test_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	release1, ok1, err := acquireInstanceLock(name)
	if err != nil || !ok1 || release1 == nil {
		t.Fatalf("first acquireInstanceLock() = (%v, %v, %v), want true", release1 != nil, ok1, err)
	}
	defer release1()

	release2, ok2, err := acquireInstanceLock(name)
	if err != nil || ok2 || release2 != nil {
		t.Fatalf("second acquireInstanceLock() while held = (%v, %v, %v), want false", release2 != nil, ok2, err)
	}

	release1()
	release3, ok3, err := acquireInstanceLock(name)
	if err != nil || !ok3 || release3 == nil {
		t.Fatalf("re-acquire after release = (%v, %v, %v), want true", release3 != nil, ok3, err)
	}
	release3()
}

func TestAcquirePortOrOfferAlternate(t *testing.T) {
	held := map[string]bool{portLockName(9494): true}
	tryLock := func(name string) (func(), bool, error) {
		if held[name] {
			return nil, false, nil
		}
		held[name] = true
		return func() { delete(held, name) }, true, nil
	}
	portFree := func(port int) bool {
		return port != 9495 // simulate 9495 already used by another app
	}

	var out strings.Builder
	chosen, release, ok, err := acquirePortOrOfferAlternate(9494, strings.NewReader("n\n"), &out, tryLock, portFree)
	if err != nil || ok || release != nil || chosen != 0 {
		t.Fatalf("decline case = (%d, %v, %v, %v), want ok=false", chosen, release != nil, ok, err)
	}
	if !strings.Contains(out.String(), "port 9496") {
		t.Fatalf("prompt output = %q, want mention of port 9496", out.String())
	}
	if held[portLockName(9496)] {
		t.Fatalf("lock on 9496 was not released after user declined")
	}

	out.Reset()
	chosen, release, ok, err = acquirePortOrOfferAlternate(9494, strings.NewReader("y\n"), &out, tryLock, portFree)
	if err != nil || !ok || release == nil || chosen != 9496 {
		t.Fatalf("accept case = (%d, %v, %v, %v), want port 9496", chosen, release != nil, ok, err)
	}
	if !held[portLockName(9496)] {
		t.Fatalf("lock on 9496 not held after user accepted")
	}
	release()
}
