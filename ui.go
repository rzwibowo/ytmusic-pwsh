package main

import (
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	keyBackspace = 0x08
	keyEnter     = 0x0D
	keySpace     = 0x20
	keyLeft      = 0x25
	keyUp        = 0x26
	keyRight     = 0x27
	keyDown      = 0x28
	keyTab       = 0x09
	keyF1        = 0x70
	keyF4        = 0x73
	keyF5        = 0x74
	keyF6        = 0x75
	keyF7        = 0x76
	keyF8        = 0x77
	keyF9        = 0x78
	keyF10       = 0x79
)

const (
	ansiReset          = "\x1b[0m"
	ansiRed            = "\x1b[31m"
	ansiGreen          = "\x1b[32m"
	ansiYellow         = "\x1b[33m"
	ansiCyan           = "\x1b[36m"
	ansiDarkGray       = "\x1b[90m"
	ansiLightGreen     = "\x1b[92m"
	walkmanOrangeHot   = "\x1b[38;2;255;102;0m"
	walkmanOrange      = "\x1b[38;2;255;140;0m"
	walkmanAmberBright = "\x1b[38;2;255;188;66m"
	walkmanAmberText   = "\x1b[38;2;232;146;54m"
	walkmanAmberDim    = "\x1b[38;2;166;88;24m"
	walkmanTrackDim    = "\x1b[38;2;94;47;10m"
)

type keyPress struct {
	virtual uint16
	char    rune
	ctrl    bool
}

type uiTheme struct {
	accent      string
	playing     string
	paused      string
	stopped     string
	offline     string
	barFrame    string
	barFill     string
	barHead     string
	barEmpty    string
	timeText    string
	lyricActive string
	lyricDim    string
	controls    string
	keys        string
	toggleOn    string
	toggleOff   string
	prompt      string
	highlight   string
	text        string
}

func (p *player) theme() uiTheme {
	if p.orangeMode {
		return uiTheme{
			accent:      walkmanOrangeHot,
			playing:     walkmanAmberBright,
			paused:      walkmanOrange,
			stopped:     walkmanAmberDim,
			offline:     ansiRed,
			barFrame:    walkmanAmberDim,
			barFill:     walkmanOrange,
			barHead:     walkmanAmberBright,
			barEmpty:    walkmanTrackDim,
			timeText:    walkmanAmberDim,
			lyricActive: walkmanAmberBright,
			lyricDim:    walkmanAmberDim,
			controls:    walkmanOrange,
			keys:        walkmanAmberDim,
			toggleOn:    walkmanAmberBright,
			toggleOff:   walkmanAmberDim,
			prompt:      walkmanOrangeHot,
			highlight:   walkmanAmberBright,
			text:        walkmanAmberText,
		}
	}
	return uiTheme{
		accent:      ansiYellow,
		playing:     ansiGreen,
		paused:      ansiYellow,
		stopped:     ansiDarkGray,
		offline:     ansiRed,
		barFrame:    ansiDarkGray,
		barFill:     ansiGreen,
		barHead:     ansiLightGreen,
		barEmpty:    ansiDarkGray,
		timeText:    ansiDarkGray,
		lyricActive: ansiYellow,
		lyricDim:    ansiDarkGray,
		controls:    ansiCyan,
		keys:        ansiCyan,
		toggleOn:    ansiGreen,
		toggleOff:   ansiDarkGray,
		prompt:      ansiCyan,
		highlight:   ansiGreen,
	}
}

func colorText(color, text string) string {
	if color == "" {
		return text
	}
	return color + text + ansiReset
}

func startSpinner(label string) func() {
	done := make(chan struct{})
	stopped := make(chan struct{})
	var once sync.Once
	frames := []rune{'|', '/', '-', '\\'}
	fmt.Printf("%s %c", label, frames[0])
	go func() {
		defer close(stopped)
		ticker := time.NewTicker(120 * time.Millisecond)
		defer ticker.Stop()
		frame := 1
		for {
			select {
			case <-done:
				fmt.Print("\r" + strings.Repeat(" ", len(label)+2) + "\r")
				return
			case <-ticker.C:
				fmt.Printf("\r%s %c", label, frames[frame%len(frames)])
				frame++
			}
		}
	}()
	return func() {
		once.Do(func() {
			close(done)
			<-stopped
		})
	}
}

func formatPlaybackTime(seconds int) string {
	if seconds < 0 {
		seconds = 0
	}
	hours := seconds / 3600
	minutes := (seconds % 3600) / 60
	secs := seconds % 60
	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, secs)
	}
	return fmt.Sprintf("%d:%02d", minutes, secs)
}

func walkmanHeaderLine(currentIndex, total, width int) string {
	left := "── W. WALKMAN "
	right := " ORANGE ──"
	if total > 0 && currentIndex >= 0 {
		right = fmt.Sprintf(" %02d/%02d ──", currentIndex+1, total)
	}
	leftLen := len([]rune(left))
	rightLen := len([]rune(right))
	if leftLen+rightLen >= width {
		return truncateLine("W. WALKMAN"+right, width)
	}
	return left + strings.Repeat("─", width-leftLen-rightLen) + right
}

func (p *player) statusLines(status *vlcStatus, width int) []string {
	t := p.theme()
	state, icon, position, elapsed, total := "VLC OFFLINE", "⏹️", 0, 0, 0
	if p.orangeMode {
		icon = "■"
	}
	if status != nil {
		state = strings.ToUpper(status.State)
		position = clamp(int(status.Position*100+0.5), 0, 100)
		elapsed, total = maxInt(status.Time, 0), maxInt(status.Length, 0)
		switch state {
		case "PLAYING":
			icon = "▶️"
			if p.orangeMode {
				icon = "▶"
			}
		case "PAUSED":
			icon = "⏸️"
			if p.orangeMode {
				icon = "⏸"
			}
		case "STOPPED":
			icon = "⏹️"
			if p.orangeMode {
				icon = "■"
			}
		}
	}
	title := p.currentTitle()
	firstLine := fmt.Sprintf("%s %s | %s", icon, state, title)

	togglesLine := fmt.Sprintf(
		"F4 Repeat: %s | F6 Lyrics: %s | F7 Shuffle: %s | F8 AutoRec: %s | F9 Thumb: %s | F10 Orange: %s",
		onOffPlaceholder(p.repeatPlaylist),
		onOffPlaceholder(p.showSyncedLyrics),
		onOffPlaceholder(p.shuffle),
		onOffPlaceholder(p.autoRecommend),
		onOffPlaceholder(p.autoThumbnail),
		onOffPlaceholder(p.orangeMode),
	)
	keysLine := "Space Play/Pause | Left/Right Skip | F5/Up/Down List | F1 Help"

	lines := make([]string, 0, 8)
	if p.orangeMode {
		lines = append(lines, walkmanHeaderLine(p.currentIndex, len(p.playlist), width))
	}
	lines = append(lines,
		truncateLine(firstLine, width),
		playbackProgressLine(position, elapsed, total, width, false, t),
	)

	if p.showSyncedLyrics {
		prevText := ""
		currText := ""

		if p.lyricsLoading {
			dots := strings.Repeat(".", int(time.Now().Unix()%3)+1)
			currText = "loading lyric" + dots
		} else if len(p.currentLyrics) == 0 {
			currText = "no lyric found"
		}

		nextText := ""

		if len(p.currentLyrics) > 0 && status != nil {
			currIdx := -1
			for i, line := range p.currentLyrics {
				if elapsed >= line.TimeSeconds {
					currIdx = i
				} else {
					break
				}
			}

			currText = "..."
			if currIdx >= 0 {
				currText = p.currentLyrics[currIdx].Text
				if currIdx > 0 {
					prevText = p.currentLyrics[currIdx-1].Text
				}
			}
			if currIdx+1 < len(p.currentLyrics) {
				nextText = p.currentLyrics[currIdx+1].Text
			}
			if currText == "" {
				currText = "..."
			}
		}

		lyricIcon := " 🎵 "
		if p.orangeMode {
			lyricIcon = " ♪ "
		}
		lines = append(lines, truncateLine("   "+prevText, width))
		lines = append(lines, truncateLine(lyricIcon+currText, width))
		lines = append(lines, truncateLine("   "+nextText, width))
	}

	togglesLine = truncateLine(togglesLine, width)
	togglesLine = strings.ReplaceAll(togglesLine, "{1}", t.toggleOn+"ON "+t.controls)
	togglesLine = strings.ReplaceAll(togglesLine, "{0}", t.toggleOff+"OFF"+t.controls)

	lines = append(lines, togglesLine)
	lines = append(lines, truncateLine(keysLine, width))
	return lines
}

func onOffPlaceholder(v bool) string {
	if v {
		return "{1}"
	}
	return "{0}"
}

func playbackProgressLine(position, elapsed, total, width int, colored bool, t uiTheme) string {
	elapsedTime := formatPlaybackTime(elapsed)
	totalTime := formatPlaybackTime(total)
	timeText := fmt.Sprintf(" %s / %s", elapsedTime, totalTime)
	barWidth := maxInt(5, width-len([]rune(timeText))-2)
	if !colored {
		return truncateLine("["+seekBar(position, barWidth)+"]"+timeText, width)
	}
	return coloredSeekBar(position, barWidth, t) + t.timeText + timeText + ansiReset
}

func seekBar(position, width int) string {
	if width <= 0 {
		return ""
	}
	if position >= 100 {
		return strings.Repeat("\u2593", width)
	}
	filled := position * width / 100
	return strings.Repeat("\u2593", filled) + "\u2588" + strings.Repeat("\u2591", width-filled-1)
}

func coloredSeekBar(position, width int, t uiTheme) string {
	if width <= 0 {
		return ""
	}
	if position >= 100 {
		return t.barFrame + "[" + t.barFill + strings.Repeat("\u2593", width) + t.barFrame + "]"
	}
	filled := position * width / 100
	return t.barFrame + "[" +
		t.barFill + strings.Repeat("\u2588", filled) +
		t.barHead + "\u2588" +
		t.barEmpty + strings.Repeat("\u2591", maxInt(0, width-filled-1)) +
		t.barFrame + "]"
}

func truncateLine(line string, width int) string {
	runes := []rune(line)
	if len(runes) <= width {
		return line
	}
	if width <= 3 {
		return string(runes[:maxInt(0, width)])
	}
	return string(runes[:width-3]) + "..."
}

func (p *player) writeStatus(status *vlcStatus) {
	t := p.theme()
	width := maxInt(20, terminalWidth()-1)
	lines := p.statusLines(status, width)
	position, elapsed, total := 0, 0, 0
	stateColor := t.stopped
	if status == nil {
		stateColor = t.offline
	} else {
		position = clamp(int(status.Position*100+0.5), 0, 100)
		elapsed, total = maxInt(status.Time, 0), maxInt(status.Length, 0)
		switch strings.ToLower(status.State) {
		case "playing":
			stateColor = t.playing
		case "paused":
			stateColor = t.paused
		case "stopped":
			stateColor = t.stopped
		}
	}

	linesCount := len(lines)
	if linesCount > 0 {
		fmt.Printf("\x1b7\x1b[%dA\r", linesCount)
	}

	offset := 0
	if p.orangeMode {
		offset = 1
	}
	for i, line := range lines {
		if i > 0 {
			fmt.Print("\n")
		}
		switch {
		case p.orangeMode && i == 0:
			writeStatusLine(t.accent, line)
		case i == offset:
			writeStatusLine(stateColor, line)
		case i == offset+1:
			writeStatusLine("", playbackProgressLine(position, elapsed, total, width, true, t))
		case p.showSyncedLyrics && i >= offset+2 && i <= offset+4:
			if i == offset+3 {
				writeStatusLine(t.lyricActive, line)
			} else {
				writeStatusLine(t.lyricDim, line)
			}
		case i == len(lines)-1:
			writeStatusLine(t.keys, line)
		default:
			writeStatusLine(t.controls, line)
		}
	}
	fmt.Print("\x1b8")
}

func writeStatusLine(color, line string) {
	fmt.Printf("\x1b[2K\r%s%s%s", color, line, ansiReset)
}

func (p *player) expectedStatusLinesCount() int {
	lines := 4
	if p.showSyncedLyrics {
		lines += 3
	}
	if p.orangeMode {
		lines++
	}
	return lines
}

func (p *player) clearInteractiveBlock() {
	lines := p.expectedStatusLinesCount()
	fmt.Print("\r\x1b[2K")
	for i := 0; i < lines; i++ {
		fmt.Print("\x1b[1A\x1b[2K")
	}
	fmt.Print("\r")
}

func (p *player) submitCommand(buffer []rune) string {
	command := sanitizeInput(string(buffer))
	p.clearInteractiveBlock()
	return command
}

func autocompleteCommand(buffer []rune) ([]rune, bool) {
	current := string(buffer)
	sanitized := sanitizeInput(current)
	if sanitized == "" || strings.HasSuffix(current, " ") {
		return buffer, false
	}

	matches := make([]string, 0)
	lower := strings.ToLower(sanitized)
	for _, command := range commandCompletions() {
		if strings.HasPrefix(command, lower) {
			matches = append(matches, command)
		}
	}
	if len(matches) == 0 {
		return buffer, false
	}

	completed := matches[0]
	for _, match := range matches[1:] {
		completed = commonPrefix(completed, match)
	}
	if completed == lower {
		return buffer, false
	}
	return []rune(completed), true
}

func (p *player) promptLabel() string {
	t := p.theme()
	if p.orangeMode {
		return colorText(t.prompt, "W. walkman: ")
	}
	return colorText(t.prompt, "ytplayer: ")
}

func (p *player) redrawPrompt(buffer []rune) {
	fmt.Print("\r\x1b[2K", p.promptLabel(), colorText(p.theme().text, string(buffer)))
}

func (p *player) readCommand(input *consoleInput) string {
	lines := p.expectedStatusLinesCount()
	fmt.Print(strings.Repeat("\n", lines), p.promptLabel())
	var buffer []rune
	lastStatus := time.Time{}
	refresh := 750 * time.Millisecond
	lastWidth := terminalWidth()
	for {
		select {
		case command := <-p.mediaCommands:
			return p.submitCommand([]rune(command))
		default:
		}
		if key, ok := input.readKey(100 * time.Millisecond); ok {
			switch key.virtual {
			case keyEnter:
				return p.submitCommand(buffer)
			case keyBackspace:
				if len(buffer) > 0 {
					buffer = buffer[:len(buffer)-1]
					fmt.Print("\b \b")
				}
				continue
			case keyTab:
				if completed, ok := autocompleteCommand(buffer); ok {
					buffer = completed
					p.redrawPrompt(buffer)
				}
				continue
			}
			if len(buffer) == 0 {
				switch key.virtual {
				case keyF1:
					return p.submitCommand([]rune("help"))
				case keyF4:
					return p.submitCommand([]rune("__toggle_repeat"))
				case keyF5:
					return p.submitCommand([]rune("playlist show"))
				case keyF6:
					return p.submitCommand([]rune("__toggle_lyrics"))
				case keyF7:
					return p.submitCommand([]rune("__toggle_shuffle"))
				case keyF8:
					return p.submitCommand([]rune("__toggle_autorecommend"))
				case keyF9:
					return p.submitCommand([]rune("__toggle_autothumbnail"))
				case keyF10:
					return p.submitCommand([]rune("__toggle_theme"))
				case keySpace:
					return p.submitCommand([]rune("__toggle_playback"))
				case keyLeft:
					if key.ctrl {
						return p.submitCommand([]rune("__seek_backward"))
					}
					return p.submitCommand([]rune("prev"))
				case keyRight:
					if key.ctrl {
						return p.submitCommand([]rune("__seek_forward"))
					}
					return p.submitCommand([]rune("next"))
				case keyUp:
					return p.submitCommand([]rune("__playlist_up"))
				case keyDown:
					return p.submitCommand([]rune("__playlist_down"))
				}
			}
			if key.char != 0 && !unicode.IsControl(key.char) {
				buffer = append(buffer, key.char)
				fmt.Print(colorText(p.theme().text, string(key.char)))
			}
		}
		if time.Since(lastStatus) >= refresh {
			lastStatus = time.Now()
			currentWidth := terminalWidth()
			if currentWidth != lastWidth {
				lastWidth = currentWidth
				clearScreen()
				linesCount := p.expectedStatusLinesCount()
				fmt.Print(strings.Repeat("\n", linesCount), p.promptLabel(), colorText(p.theme().text, string(buffer)))
			}
			status, _ := p.getVLCStatus()
			if status != nil && p.currentSong != nil {
				p.updateWindowsMediaTimeline(status.State, maxInt(status.Time, 0), maxInt(status.Length, 0))
			}
			if status != nil && status.State == "playing" {
				refresh = 750 * time.Millisecond
			} else {
				refresh = 2500 * time.Millisecond
			}
			if len(buffer) == 0 {
				p.writeStatus(status)
			}
			if p.autoNext(status) {
				linesCount := p.expectedStatusLinesCount()
				fmt.Print(strings.Repeat("\n", linesCount), p.promptLabel(), colorText(p.theme().text, string(buffer)))
			}
		}
	}
}

func (p *player) showSongs(songs []Song) {
	t := p.theme()
	for i, song := range songs {
		line := fmt.Sprintf("%3d. %s", i+1, song.Title)
		if song.Channel != "" {
			line = fmt.Sprintf("%3d. %s - %s", i+1, song.Title, song.Channel)
		}
		fmt.Println(colorText(t.text, line))
	}
}

func (p *player) showFullPlaylist() {
	t := p.theme()
	if len(p.playlist) == 0 {
		fmt.Println("Playlist is empty")
		return
	}
	fmt.Printf("\n%s\n", colorText(t.accent, fmt.Sprintf("Playlist (%d songs):", len(p.playlist))))
	for i, song := range p.playlist {
		marker := " "
		title := song.Title
		if song.Channel != "" {
			title = song.Title + " - " + song.Channel
		}
		if i == p.currentIndex {
			fmt.Printf("%s %3d. %s\n", colorText(t.highlight, ">"), i+1, colorText(t.highlight, title))
		} else {
			fmt.Println(colorText(t.text, fmt.Sprintf("%s %3d. %s", marker, i+1, title)))
		}
	}
}

func (p *player) showPlaylistWindow(up bool) {
	t := p.theme()
	if len(p.playlist) == 0 {
		fmt.Println("Playlist is empty")
		return
	}
	anchor := maxInt(p.currentIndex, 0)
	start := anchor
	if up {
		start = maxInt(0, anchor-14)
	}
	end := minInt(len(p.playlist), start+15)
	fmt.Printf("\n%s\n", colorText(t.accent,
		fmt.Sprintf("Playlist (%d-%d of %d):", start+1, end, len(p.playlist))))
	for i := start; i < end; i++ {
		marker := " "
		if i == p.currentIndex {
			fmt.Printf("%s %3d. %s\n",
				colorText(t.highlight, ">"), i+1, colorText(t.highlight, p.playlist[i].Title))
			continue
		}
		fmt.Println(colorText(t.text, fmt.Sprintf("%s %3d. %s", marker, i+1, p.playlist[i].Title)))
	}
}

func (p *player) showLibrary() {
	t := p.theme()
	p.restoreLibrary()
	fmt.Println("\n" + colorText(t.accent, "Local Playlist Manager:"))
	if len(p.library) == 0 {
		fmt.Println(colorText(t.text, "No local playlists. Use playlist save or profile add <number|all> first."))
		return
	}
	for i, item := range p.library {
		fmt.Println(colorText(t.text, fmt.Sprintf("%3d. %s (%d songs)", i+1, item.Title, item.SongCount)))
	}
	fmt.Println("\n" + colorText(t.accent, "Use: playlist play <number>"))
	fmt.Println(colorText(t.accent, "Or : playlist use <number> (load without playing)"))
}

func (p *player) showProfileResults() {
	t := p.theme()
	fmt.Println("\n" + colorText(t.accent, "Profile Public Playlists:"))
	if len(p.profileResults) == 0 {
		fmt.Println(colorText(t.text, "No profile playlist results"))
		return
	}
	for i, item := range p.profileResults {
		fmt.Println(colorText(t.text, fmt.Sprintf("%3d. %s", i+1, item.Title)))
	}
	fmt.Println("\n" + colorText(t.accent, "Use: profile add <number>"))
	fmt.Println(colorText(t.accent, "Or : profile add all"))
}

func (p *player) showHelp() {
	t := p.theme()
	fmt.Println()
	fmt.Println(colorText(t.accent, "Commands:"))
	fmt.Print(colorText(t.text, `
  playlist load <url>  (plld) Load YouTube playlist
  playlist save        (plsv) Save loaded URL playlist to local library
  playlist show        (plsh) Show loaded playlist
  profile load <url>   (pfld) Find public playlists from a profile
  profile show         (pfsh) Show profile playlist results
  profile add <n|all>  (pfad) Add profile playlist(s) to local library
  playlist manager     (plmg) Show local playlist library
  playlist use <n>     (plus) Select a local playlist
  playlist play <n>    (plpy) Select and play a local playlist
  playlist delete <n>  (pldl) Delete a local playlist
  search <keyword>     (s) Search YouTube
  searchplay <keyword> (sip) Search and immediately play first result
  searchqueue <kw>     (siq) Search and immediately queue first result
  plays <number>       (ps) Play a search result
  queues <number>      (qs) Queue a search result
  thumbs <number>      (tbs) Show a search result thumbnail
  playurl <url>        (pu) Play a direct media/YouTube URL
  play <number>        (p) Play a playlist song
  queue <number>       (q) Add playlist song to queue
  queue                (q) Show queue
  pause | resume       Pause or resume playback
  stop | next | prev   Playback navigation
  shuffle on|off       Toggle shuffle
  autorec on|off       Toggle YouTube recommendations
  repeat on|off        Toggle repeat playlist
  theme orange|default Display Walkman orange or default theme
  status               Show playback status
  lyrics               (ly) Show lyrics
  thumbnail            (tb) Show color thumbnail
  now                  Show thumbnail and lyrics
  cache                Show cache usage
  help                 Show this help
  quit                 Exit player
`))
	fmt.Println()
	fmt.Println(colorText(t.accent, "Keys:"))
	fmt.Print(colorText(t.text, `
  Space  Play/Pause
  Left   Previous song (Ctrl+Left: Rewind 10s)
  Right  Next song (Ctrl+Right: Forward 10s)
  Up     Show previous playlist items
  Down   Show next playlist items
  F1     Show help
  F4     Toggle Repeat Playlist
  F6     Toggle Interactive Lyrics
  F7     Toggle Shuffle
  F8     Toggle Auto Recommendation
  F9     Toggle Auto Thumbnail
  F10    Toggle Walkman Orange Mode

System media keys (work even when window is not focused):
  Play/Pause, Stop, Next Track, Previous Track
`))
}
