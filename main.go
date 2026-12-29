package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type player struct {
	cfg              Config
	httpClient       *http.Client
	playlist         []Song
	queue            []Song
	currentIndex     int
	shuffle          bool
	autoRecommend    bool
	repeatPlaylist   bool
	sponsorBlock     bool
	sponsorBlockURL  string
	skipMu           sync.Mutex
	skipVideoID      string
	skipSegments     []skipSegment
	currentSong      *Song
	currentSource    *PlaylistSource
	profileResults   []PlaylistSource
	searchResults    []Song
	library          []PlaylistEntry
	vlcProcess       *exec.Cmd
	console          *consoleInput
	mediaCommands    chan string
	windowsMedia     *windowsMediaSession
	autoAdvanceArmed  bool
	playbackPending   bool
	playbackStartedAt time.Time
	streamFailRetries int
	streamRetried     bool
	recQueue          []Song
	currentLyrics    []LyricLine
	lyricsLoading    bool
	showSyncedLyrics bool
	autoThumbnail    bool
	blockThumbnail   bool
	themeMode        int
}

func main() {
	configPath := flag.String("config", "config.json", "path to JSON configuration")
	httpPort := flag.Int("http-port", 0, "override VLC HTTP port")
	flag.Parse()

	cfg, err := loadConfig(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not load config:", err)
		os.Exit(1)
	}
	if *httpPort > 0 && *httpPort <= 65535 {
		cfg.HTTPPort = *httpPort
	}
	if err := ensureDirectories(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "Could not create data directories:", err)
		os.Exit(1)
	}
	if !fileExists(*configPath) {
		if err := saveConfig(*configPath, cfg); err == nil {
			fmt.Println("Created", *configPath)
		}
	}

	chosenPort, releaseLock, ok, err := acquirePortOrOfferAlternate(cfg.HTTPPort, os.Stdin, os.Stderr, acquireInstanceLock, isTCPPortFree)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not acquire instance lock:", err)
		os.Exit(1)
	}
	if !ok {
		return
	}
	cfg.HTTPPort = chosenPort
	defer releaseLock()

	p := &player{
		cfg:           cfg,
		httpClient:    &http.Client{Timeout: 10 * time.Second},
		currentIndex:  -1,
		autoRecommend: true,
		sponsorBlock:  true,
		themeMode:     themeOriginal,
	}
	if err := p.startVLC(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintln(os.Stderr, "Run setup.bat or update config.json.")
		os.Exit(1)
	}
	defer p.stopVLC()
	p.cleanCache()
	p.restore()

	input, err := openConsoleInput()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Interactive terminal is required:", err)
		os.Exit(1)
	}
	defer input.close()
	defer fmt.Print(ansiReset)
	p.console = input
	p.mediaCommands = make(chan string, 4)
	go listenMediaKeys(p.mediaCommands)
	p.windowsMedia = startWindowsMediaSession(p.mediaCommands)
	defer p.windowsMedia.close()

	if p.themeMode == themeWalkmanOrange {
		p.clearScreen()
	}
	p.setPlaybackTitle("", "")
	if p.isWalkmanTheme() {
		t := p.theme()
		fmt.Println(t.paint(t.accent, fmt.Sprintf("\n========================================\n %s WALKMAN (%s) — ytplayer go\n========================================", walkmanLogo, strings.ToUpper(p.themeName()))))
		fmt.Println(t.paint(t.text, fmt.Sprintf("VLC HTTP port: %d", cfg.HTTPPort)))
		fmt.Println(t.paint(t.text, "Media keys: global Play/Pause, Stop, Next, Prev active"))
	} else {
		fmt.Printf("\n========================================\n ytplayer go\n========================================\nVLC HTTP port: %d\n", cfg.HTTPPort)
		fmt.Println("Media keys: global Play/Pause, Stop, Next, Prev active")
	}
	p.showHelp()
	for {
		command := p.readCommand(input)
		if command == "" {
			continue
		}
		cleared := false
		if !strings.HasPrefix(command, "__") || command == "__playlist_up" || command == "__playlist_down" || command == "__toggle_lyrics" || command == "__toggle_autothumbnail" || command == "__toggle_playback" || command == "__toggle_theme" {
			p.clearScreen()
			cleared = true
		}
		if !p.execute(command) {
			break
		}

		if cleared && p.autoThumbnail && p.currentSong != nil && command != "now" && command != "quit" {
			p.showThumbnail()
		}

		p.cleanCache()
	}
	fmt.Println("\nBye...")
}

func (p *player) clearScreen() {
	if p.console != nil && p.themeMode != themeWalkmanOrange {
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		_ = cmd.Run()
	}
	fmt.Print(p.theme().reset + "\x1b[2J\x1b[3J\x1b[H")
}

func (p *player) setAutoThumbnail(enabled bool) {
	p.autoThumbnail = enabled
	p.saveState()
	if p.autoThumbnail {
		fmt.Println("Auto Thumbnail (F9): ON")
	} else {
		fmt.Println("Auto Thumbnail (F9): OFF")
	}
}

func (p *player) setTheme(mode int) {
	p.themeMode = normalizeTheme(mode)
	p.saveState()
	p.setPlaybackTitle("", "")
	p.clearScreen()
	t := p.theme()
	fmt.Println(t.paint(t.accent, fmt.Sprintf("Theme %d: %s", p.themeMode, p.themeName())))
}

func (p *player) showThemes() {
	t := p.theme()
	fmt.Println("\n" + t.paint(t.accent, "Themes:"))
	items := []struct {
		mode int
		name string
	}{
		{themeOriginal, "Original"},
		{themeWalkmanBlack, "Walkman Hitam"},
		{themeWalkmanOrange, "Walkman Orange"},
	}
	for _, item := range items {
		if normalizeTheme(p.themeMode) == item.mode {
			fmt.Printf("%s %d. %s\n", t.paint(t.highlight, ">"), item.mode, t.paint(t.highlight, item.name))
		} else {
			fmt.Println(t.paint(t.text, fmt.Sprintf("  %d. %s", item.mode, item.name)))
		}
	}
	fmt.Println("\n" + t.paint(t.accent, "Use: t 1 | t 2 | t 3 (or F10)"))
}

func ensureDirectories(cfg Config) error {
	for _, path := range []string{cfg.DataDir, cfg.CacheDir, cfg.PlaylistLibraryDir} {
		if err := os.MkdirAll(path, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func portLockName(port int) string {
	return fmt.Sprintf("Local\\ytplayergo_port_%d", port)
}

func isTCPPortFree(port int) bool {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

func acquirePortOrOfferAlternate(
	port int,
	in io.Reader,
	out io.Writer,
	tryLock func(string) (func(), bool, error),
	portFree func(int) bool,
) (int, func(), bool, error) {
	release, acquired, err := tryLock(portLockName(port))
	if err != nil {
		return 0, nil, false, err
	}
	if acquired {
		return port, release, true, nil
	}

	altPort := 0
	var altRelease func()
	limit := minInt(65535, port+100)
	for candidate := port + 1; candidate <= limit; candidate++ {
		if portFree != nil && !portFree(candidate) {
			continue
		}
		r, got, lockErr := tryLock(portLockName(candidate))
		if lockErr != nil {
			return 0, nil, false, lockErr
		}
		if got {
			altPort = candidate
			altRelease = r
			break
		}
	}
	if altPort == 0 {
		fmt.Fprintf(out, "ytplayer go sudah berjalan di port %d dan tidak ada port cadangan tersedia.\n", port)
		return 0, nil, false, nil
	}

	fmt.Fprintf(out, "ytplayer go sudah berjalan di port %d.\nBuka instance baru di port %d? (y/N): ", port, altPort)
	answer, _ := bufio.NewReader(in).ReadString('\n')
	answer = strings.ToLower(strings.TrimSpace(answer))
	if answer != "y" && answer != "yes" {
		altRelease()
		fmt.Fprintln(out, "Dibatalkan. Gunakan jendela ytplayer yang sudah berjalan.")
		return 0, nil, false, nil
	}
	return altPort, altRelease, true, nil
}

func (p *player) execute(command string) bool {
	command = expandCommand(command)
	lower := strings.ToLower(command)
	switch {
	case lower == "quit":
		return false
	case lower == "help":
		p.showHelp()
	case lower == "__playlist_up":
		p.showPlaylistWindow(true)
	case lower == "__playlist_down":
		p.showPlaylistWindow(false)
	case lower == "__toggle_autorecommend":
		p.autoRecommend = !p.autoRecommend
		p.saveState()
		fmt.Println("YouTube Auto Recommendation", onOff(p.autoRecommend))
	case lower == "__toggle_repeat":
		p.repeatPlaylist = !p.repeatPlaylist
		p.saveState()
		fmt.Println("Repeat Playlist (F4):", onOff(p.repeatPlaylist))
	case lower == "__toggle_sponsorblock" || lower == "sponsorblock":
		p.sponsorBlock = !p.sponsorBlock
		p.saveState()
		fmt.Println("SponsorBlock (F3):", onOff(p.sponsorBlock))
		if p.sponsorBlock && p.currentSong != nil {
			if vid := youtubeVideoID(p.currentSong); vid != "" {
				p.setSkipSegments(vid, nil)
				go p.fetchSponsorBlock(vid)
			}
		}
	case lower == "__toggle_lyrics":
		p.showSyncedLyrics = !p.showSyncedLyrics
		p.saveState()
		if p.showSyncedLyrics {
			fmt.Println("Interactive Lyrics (F6): ON")
			if len(p.currentLyrics) == 0 && p.currentSong != nil {
				p.lyricsLoading = true
				go p.fetchLyricsSilent(p.currentSong)
			}
		} else {
			fmt.Println("Interactive Lyrics (F6): OFF")
		}
	case lower == "__toggle_autothumbnail" || lower == "thumbnail" || lower == "thumb":
		p.setAutoThumbnail(!p.autoThumbnail)
	case lower == "__toggle_theme":
		next := (normalizeTheme(p.themeMode) % 3) + 1
		p.setTheme(next)
	case lower == "theme":
		p.showThemes()
	case strings.HasPrefix(lower, "theme "):
		arg := strings.ToLower(argumentAfter(command, "theme "))
		switch arg {
		case "1", "original", "default":
			p.setTheme(themeOriginal)
		case "2", "hitam", "black", "dark", "walkman":
			p.setTheme(themeWalkmanBlack)
		case "3", "orange":
			p.setTheme(themeWalkmanOrange)
		default:
			fmt.Println("Invalid theme. Use: t 1 (Original), t 2 (Walkman Hitam), t 3 (Walkman Orange)")
		}
	case lower == "__toggle_shuffle":
		p.shuffle = !p.shuffle
		p.saveState()
		fmt.Println("Shuffle", onOff(p.shuffle))
	case lower == "__toggle_playback":
		p.togglePlayback()
	case lower == "__media_play":
		p.mediaPlay()
	case lower == "__seek_forward":
		p.seek(10)
	case lower == "__seek_backward":
		p.seek(-10)
	case strings.HasPrefix(lower, "playlist load "):
		p.loadYouTubePlaylist(argumentAfter(command, "playlist load "))
	case lower == "playlist save":
		p.saveLoadedPlaylist()
	case lower == "playlist show":
		p.showFullPlaylist()
	case strings.HasPrefix(lower, "profile load "):
		p.profileResults = p.findProfilePlaylists(argumentAfter(command, "profile load "))
		p.showProfileResults()
	case lower == "profile show":
		p.showProfileResults()
	case lower == "profile add all":
		added := 0
		for i := range p.profileResults {
			fmt.Printf("\n[%d/%d]\n", i+1, len(p.profileResults))
			if p.importProfilePlaylist(i) {
				added++
			}
		}
		fmt.Printf("\nImport complete: %d of %d playlists added\n", added, len(p.profileResults))
	case strings.HasPrefix(lower, "profile add "):
		if index, ok := oneBasedIndex(argumentAfter(command, "profile add ")); ok {
			p.importProfilePlaylist(index)
		} else {
			fmt.Println("Invalid profile playlist number")
		}
	case lower == "playlist manager":
		p.showLibrary()
	case strings.HasPrefix(lower, "playlist use "):
		if index, ok := oneBasedIndex(argumentAfter(command, "playlist use ")); ok {
			p.useLocalPlaylist(index, false)
		}
	case strings.HasPrefix(lower, "playlist play "):
		if index, ok := oneBasedIndex(argumentAfter(command, "playlist play ")); ok {
			p.useLocalPlaylist(index, true)
		}
	case strings.HasPrefix(lower, "playlist delete "):
		if index, ok := oneBasedIndex(argumentAfter(command, "playlist delete ")); ok {
			p.deleteLocalPlaylist(index)
		}
	case strings.HasPrefix(lower, "searchplay "):
		p.searchResults = p.searchYouTube(argumentAfter(command, "searchplay "))
		p.showSongs(p.searchResults)
		if len(p.searchResults) > 0 {
			p.playSearchResult("1")
		}
	case strings.HasPrefix(lower, "searchqueue "):
		p.searchResults = p.searchYouTube(argumentAfter(command, "searchqueue "))
		p.showSongs(p.searchResults)
		if len(p.searchResults) > 0 {
			p.queueSearchResult("1")
		}
	case strings.HasPrefix(lower, "search "):
		p.searchResults = p.searchYouTube(argumentAfter(command, "search "))
		p.showSongs(p.searchResults)
		if len(p.searchResults) > 0 {
			fmt.Println("\nUse: plays <number>\nOr : queues <number>\nOr : thumbs <number>")
		}
	case strings.HasPrefix(lower, "plays "):
		p.playSearchResult(argumentAfter(command, "plays "))
	case strings.HasPrefix(lower, "queues "):
		p.queueSearchResult(argumentAfter(command, "queues "))
	case strings.HasPrefix(lower, "thumbs "):
		p.showSearchThumbnail(argumentAfter(command, "thumbs "))
	case strings.HasPrefix(lower, "playurl "):
		p.playSingleURL(argumentAfter(command, "playurl "))
	case strings.HasPrefix(lower, "play "):
		if index, ok := oneBasedIndex(argumentAfter(command, "play ")); ok {
			p.playSong(index)
		}
	case lower == "queue":
		p.showQueue()
	case strings.HasPrefix(lower, "queue "):
		if index, ok := oneBasedIndex(argumentAfter(command, "queue ")); ok {
			p.addToQueue(index)
		}
	case lower == "pause":
		p.pause()
	case lower == "resume":
		p.resume()
	case lower == "stop":
		p.autoAdvanceArmed = false
		p.playbackPending = false
		p.streamFailRetries = 0
		_ = p.vlcRequest("pl_stop", nil)
		p.setPlaybackTitle("[]", "")
		fmt.Println("Stopped")
		p.updateWindowsMedia("stopped")
	case lower == "next":
		p.nextSong()
	case lower == "prev":
		p.prevSong()
	case lower == "status":
		p.showStatus()
	case lower == "lyrics":
		p.showLyrics()
	case lower == "thumbnail on" || lower == "thumb on":
		p.setAutoThumbnail(true)
	case lower == "thumbnail off" || lower == "thumb off":
		p.setAutoThumbnail(false)
	case lower == "thumb ascii":
		p.blockThumbnail = false
		p.saveState()
		fmt.Println("Thumbnail mode: ASCII")
		if p.currentSong != nil && !p.autoThumbnail {
			p.showThumbnail()
		}
	case lower == "thumb block":
		p.blockThumbnail = true
		p.saveState()
		fmt.Println("Thumbnail mode: Block")
		if p.currentSong != nil && !p.autoThumbnail {
			p.showThumbnail()
		}
	case lower == "now":
		p.showThumbnail()
		p.showLyrics()
	case lower == "cache":
		p.showCache()
	case lower == "shuffle on":
		p.shuffle = true
		p.saveState()
		fmt.Println("Shuffle ON")
	case lower == "shuffle off":
		p.shuffle = false
		p.saveState()
		fmt.Println("Shuffle OFF")
	case lower == "autorec on":
		p.autoRecommend = true
		p.saveState()
		fmt.Println("YouTube Auto Recommendation ON")
	case lower == "autorec off":
		p.autoRecommend = false
		p.saveState()
		fmt.Println("YouTube Auto Recommendation OFF")
	case lower == "repeat on":
		p.repeatPlaylist = true
		p.saveState()
		fmt.Println("Repeat Playlist ON")
	case lower == "repeat off":
		p.repeatPlaylist = false
		p.saveState()
		fmt.Println("Repeat Playlist OFF")
	case lower == "sponsorblock on":
		p.sponsorBlock = true
		p.saveState()
		fmt.Println("SponsorBlock ON")
		if p.currentSong != nil {
			if vid := youtubeVideoID(p.currentSong); vid != "" {
				p.setSkipSegments(vid, nil)
				go p.fetchSponsorBlock(vid)
			}
		}
	case lower == "sponsorblock off":
		p.sponsorBlock = false
		p.saveState()
		fmt.Println("SponsorBlock OFF")
	default:
		fmt.Println("\nUnknown command")
	}
	return true
}

func (p *player) playSearchResult(raw string) {
	index, ok := oneBasedIndex(raw)
	if !ok || index >= len(p.searchResults) {
		fmt.Println("Invalid search result number")
		return
	}
	song := p.searchResults[index]
	p.playlist, p.currentSource, p.currentSong, p.currentIndex, p.queue, p.recQueue = []Song{song}, nil, nil, -1, nil, nil
	p.savePlaylist()
	p.playSong(0)
}

func (p *player) queueSearchResult(raw string) {
	index, ok := oneBasedIndex(raw)
	if !ok || index >= len(p.searchResults) {
		fmt.Println("Invalid search result number")
		return
	}
	song := p.searchResults[index]
	playlistIndex := -1
	for i := range p.playlist {
		if p.playlist[i].ID == song.ID {
			playlistIndex = i
			break
		}
	}
	if playlistIndex < 0 {
		p.playlist = append(p.playlist, song)
		playlistIndex = len(p.playlist) - 1
		p.savePlaylist()
	}
	p.addToQueue(playlistIndex)
}

func (p *player) addToQueue(index int) {
	if index < 0 || index >= len(p.playlist) {
		return
	}
	p.queue = append(p.queue, p.playlist[index])
	fmt.Printf("\nQueued:\n%s\n", p.playlist[index].Title)
}

func (p *player) showQueue() {
	if len(p.queue) == 0 {
		fmt.Println("Queue empty")
		return
	}
	fmt.Println()
	p.showSongs(p.queue)
}

func (p *player) pause() {
	status, err := p.getVLCStatus()
	if err != nil || status.State != "playing" {
		fmt.Println("Nothing is playing")
		return
	}
	_ = p.vlcRequest("pl_pause", nil)
	title := p.currentTitle()
	p.setPlaybackTitle("||", title)
	fmt.Println("Paused:", title)
	p.updateWindowsMedia("paused")
}

func (p *player) resume() {
	status, err := p.getVLCStatus()
	if err != nil || status.State != "paused" {
		fmt.Println("Nothing to resume")
		return
	}
	_ = p.vlcRequest("pl_pause", nil)
	title := p.currentTitle()
	p.setPlaybackTitle(">", title)
	fmt.Println("Playing:", title)
	p.updateWindowsMedia("playing")
}

func (p *player) showStatus() {
	status, err := p.getVLCStatus()
	if err != nil {
		fmt.Println("No active playback")
		return
	}
	fmt.Printf("\nSong :\n%s\n\nState :\n%s\n\nVolume :\n%d\n\nPosition :\n%.1f %%\n",
		p.currentTitle(), status.State, status.Volume, status.Position*100)
}

func (p *player) showCache() {
	fmt.Printf("\nCache Usage:\n%.2f MB / %d MB\n\n", float64(p.cacheSize())/(1024*1024), p.cfg.CacheLimitMB)
	entries, _ := os.ReadDir(p.cfg.CacheDir)
	for _, entry := range entries {
		if info, err := entry.Info(); err == nil && !info.IsDir() {
			fmt.Printf("%-48s %8.2f MB\n", entry.Name(), float64(info.Size())/(1024*1024))
		}
	}
}

type commandAlias struct {
	alias   string
	command string
}

func commandAliases() []commandAlias {
	return []commandAlias{
		{"plld", "playlist load"},
		{"plsv", "playlist save"},
		{"plsh", "playlist show"},
		{"pfld", "profile load"},
		{"pfsh", "profile show"},
		{"pfad", "profile add"},
		{"plmg", "playlist manager"},
		{"plus", "playlist use"},
		{"plpy", "playlist play"},
		{"pldl", "playlist delete"},
		{"s", "search"},
		{"sip", "searchplay"},
		{"siq", "searchqueue"},
		{"ps", "plays"},
		{"qs", "queues"},
		{"tbs", "thumbs"},
		{"pu", "playurl"},
		{"p", "play"},
		{"q", "queue"},
		{"ly", "lyrics"},
		{"tb", "thumbnail"},
		{"t", "theme"},
		{"sb", "sponsorblock"},
	}
}

func baseCommands() []string {
	return []string{
		"playlist load",
		"playlist save",
		"playlist show",
		"profile load",
		"profile show",
		"profile add",
		"playlist manager",
		"playlist use",
		"playlist play",
		"playlist delete",
		"search",
		"searchplay",
		"searchqueue",
		"plays",
		"queues",
		"thumbs",
		"playurl",
		"play",
		"queue",
		"pause",
		"resume",
		"stop",
		"next",
		"prev",
		"shuffle on",
		"shuffle off",
		"autorec on",
		"autorec off",
		"repeat on",
		"repeat off",
		"sponsorblock on",
		"sponsorblock off",
		"theme 1",
		"theme 2",
		"theme 3",
		"status",
		"lyrics",
		"thumbnail",
		"thumbnail on",
		"thumbnail off",
		"thumb",
		"thumb on",
		"thumb off",
		"thumb ascii",
		"thumb block",
		"now",
		"cache",
		"help",
		"quit",
	}
}

func commandCompletions() []string {
	commands := append([]string{}, baseCommands()...)
	for _, item := range commandAliases() {
		commands = append(commands, item.alias)
	}
	return commands
}

func commonPrefix(left, right string) string {
	leftRunes := []rune(left)
	rightRunes := []rune(right)
	limit := minInt(len(leftRunes), len(rightRunes))
	for i := 0; i < limit; i++ {
		if leftRunes[i] != rightRunes[i] {
			return string(leftRunes[:i])
		}
	}
	return string(leftRunes[:limit])
}

func expandCommand(command string) string {
	command = sanitizeInput(command)
	lower := strings.ToLower(command)
	for _, item := range commandAliases() {
		if lower == item.alias {
			return item.command
		}
		if strings.HasPrefix(lower, item.alias+" ") {
			return item.command + command[len(item.alias):]
		}
	}
	return command
}

func sanitizeInput(value string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, value))
}

func oneBasedIndex(value string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	return n - 1, err == nil && n > 0
}

func argumentAfter(command, prefix string) string { return strings.TrimSpace(command[len(prefix):]) }
func onOff(value bool) string {
	if value {
		return "ON"
	}
	return "OFF"
}
func clamp(value, low, high int) int { return minInt(maxInt(value, low), high) }
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func decodeJSON(reader io.Reader, target any) error { return json.NewDecoder(reader).Decode(target) }
func stringPathSeparator() string                   { return string(filepath.Separator) }
func sleep100ms()                                   { time.Sleep(100 * time.Millisecond) }
