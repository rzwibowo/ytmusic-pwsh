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
	keyF3        = 0x72
	keyF4        = 0x73
	keyF5        = 0x74
	keyF6        = 0x75
	keyF7        = 0x76
	keyF8        = 0x77
	keyF9        = 0x78
	keyF10       = 0x79
)

const (
	themeOriginal      = 1
	themeWalkmanBlack  = 2
	themeWalkmanOrange = 3

	walkmanLogo = "⢳⡜⡷⠛●"
)

const (
	ansiReset          = "\x1b[0m"
	ansiRed            = "\x1b[31m"
	ansiGreen          = "\x1b[32m"
	ansiYellow         = "\x1b[33m"
	ansiCyan           = "\x1b[36m"
	ansiDarkGray       = "\x1b[90m"
	ansiLightGreen     = "\x1b[92m"
	ansiBrightYellow   = "\x1b[93m"
	walkmanOrangeHot   = "\x1b[38;2;255;102;0m"
	walkmanOrange      = "\x1b[38;2;255;140;0m"
	walkmanAmberBright = "\x1b[38;2;255;188;66m"
	walkmanAmberText   = "\x1b[38;2;232;146;54m"
	walkmanAmberDim    = "\x1b[38;2;166;88;24m"
	walkmanTrackDim    = "\x1b[38;2;94;47;10m"
	walkmanBgOrange    = "\x1b[48;2;184;67;0m"
	walkmanBgLight     = "\x1b[48;2;245;130;32m"
	walkmanBgError     = "\x1b[48;2;176;24;24m"
	walkmanWhite       = "\x1b[38;2;255;255;255m"
	walkmanBoldWht     = "\x1b[1m\x1b[38;2;255;255;255m"
	walkmanCream       = "\x1b[38;2;255;232;204m"
	walkmanInkDark     = "\x1b[38;2;30;11;0m"
	walkmanBarGroov    = "\x1b[38;2;122;44;0m"
	walkmanCyan        = "\x1b[38;2;96;210;255m"
)

type keyPress struct {
	virtual uint16
	char    rune
	ctrl    bool
}

type uiTheme struct {
	reset        string
	accent       string
	playing      string
	paused       string
	stopped      string
	offline      string
	badgePlaying string
	badgePaused  string
	badgeStopped string
	badgeOffline string
	barFrame     string
	barFill      string
	barHead      string
	barEmpty     string
	barSkip      string
	timeText     string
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

func normalizeTheme(mode int) int {
	if mode >= themeOriginal && mode <= themeWalkmanOrange {
		return mode
	}
	return themeOriginal
}

func (p *player) isWalkmanTheme() bool {
	return p.themeMode == themeWalkmanBlack || p.themeMode == themeWalkmanOrange
}

func (p *player) themeName() string {
	switch normalizeTheme(p.themeMode) {
	case themeWalkmanBlack:
		return "Walkman Hitam"
	case themeWalkmanOrange:
		return "Walkman Orange"
	default:
		return "Original"
	}
}

func (p *player) themeShortLabel() string {
	switch normalizeTheme(p.themeMode) {
	case themeWalkmanBlack:
		return "2:W-Blk"
	case themeWalkmanOrange:
		return "3:W-Org"
	default:
		return "1:Orig"
	}
}

func (p *player) theme() uiTheme {
	switch normalizeTheme(p.themeMode) {
	case themeWalkmanBlack:
		return uiTheme{
			reset:        ansiReset,
			accent:       walkmanOrangeHot,
			playing:      walkmanAmberBright,
			paused:       walkmanOrange,
			stopped:      walkmanAmberDim,
			offline:      ansiRed,
			badgePlaying: walkmanInkDark + "\x1b[48;2;255;188;66m",
			badgePaused:  walkmanInkDark + "\x1b[48;2;255;140;0m",
			badgeStopped: walkmanAmberText + "\x1b[48;2;94;47;10m",
			badgeOffline: walkmanWhite + walkmanBgError,
			barFrame:     walkmanAmberDim,
			barFill:     walkmanOrange,
			barHead:     walkmanAmberBright,
			barEmpty:    walkmanTrackDim,
			barSkip:     walkmanCyan,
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
	case themeWalkmanOrange:
		return uiTheme{
			reset:        ansiReset + walkmanBgOrange + walkmanWhite,
			accent:       walkmanBgLight + walkmanInkDark,
			playing:      walkmanBoldWht,
			paused:       walkmanCream,
			stopped:      walkmanCream,
			offline:      walkmanBgError + walkmanWhite,
			badgePlaying: walkmanBgLight + walkmanInkDark,
			badgePaused:  walkmanBoldWht + "\x1b[48;2;122;44;0m",
			badgeStopped: walkmanCream + "\x1b[48;2;94;34;0m",
			badgeOffline: walkmanBgError + walkmanWhite,
			barFrame:     walkmanCream,
			barFill:     walkmanWhite,
			barHead:     walkmanBoldWht,
			barEmpty:    walkmanBarGroov,
			barSkip:     walkmanInkDark,
			timeText:    walkmanWhite,
			lyricActive: walkmanBoldWht,
			lyricDim:    walkmanCream,
			controls:    walkmanCream,
			keys:        walkmanCream,
			toggleOn:    walkmanBgLight + walkmanInkDark,
			toggleOff:   walkmanCream,
			prompt:      walkmanBgLight + walkmanInkDark,
			highlight:   walkmanBgLight + walkmanInkDark,
			text:        walkmanWhite,
		}
	default:
		return uiTheme{
			reset:        ansiReset,
			accent:       ansiYellow,
			playing:      ansiGreen,
			paused:       ansiYellow,
			stopped:      ansiDarkGray,
			offline:      ansiRed,
			badgePlaying: "\x1b[30;42m",
			badgePaused:  "\x1b[30;43m",
			badgeStopped: "\x1b[97;100m",
			badgeOffline: "\x1b[97;41m",
			barFrame:     ansiDarkGray,
			barFill:     ansiGreen,
			barHead:     ansiLightGreen,
			barEmpty:    ansiDarkGray,
			barSkip:     ansiBrightYellow,
			timeText:    ansiDarkGray,
			lyricActive: ansiBrightYellow,
			lyricDim:    ansiDarkGray,
			controls:    ansiCyan,
			keys:        ansiCyan,
			toggleOn:    ansiGreen,
			toggleOff:   ansiDarkGray,
			prompt:      ansiCyan,
			highlight:   ansiGreen,
		}
	}
}

func (t uiTheme) paint(color, text string) string {
	if color == "" {
		return text
	}
	return color + text + t.reset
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

func walkmanHeaderLine(currentIndex, total, width int, label string) string {
	left := "── " + walkmanLogo + " WALKMAN "
	right := " " + label + " ──"
	if total > 0 && currentIndex >= 0 {
		right = fmt.Sprintf(" %02d/%02d ──", currentIndex+1, total)
	}
	leftLen := len([]rune(left))
	rightLen := len([]rune(right))
	if leftLen+rightLen >= width {
		return truncateLine(walkmanLogo+" WALKMAN"+right, width)
	}
	return left + strings.Repeat("─", width-leftLen-rightLen) + right
}

func (p *player) statusLines(status *vlcStatus, width int) []string {
	t := p.theme()
	walkman := p.isWalkmanTheme()
	state, icon, position, elapsed, total := "VLC OFFLINE", "( [] )", 0, 0, 0
	if status != nil {
		state = strings.ToUpper(status.State)
		position = clamp(int(status.Position*100+0.5), 0, 100)
		elapsed, total = maxInt(status.Time, 0), maxInt(status.Length, 0)
		switch state {
		case "PLAYING":
			icon = "(  > )"
		case "PAUSED":
			icon = "( || )"
		case "STOPPED":
			icon = "( [] )"
		}
	}
	title := p.currentTitle()
	firstLine := fmt.Sprintf("%s %s | %s", icon, state, title)

	togglesLine := fmt.Sprintf(
		"F3 SB: %s | F4 Repeat: %s | F6 Lyrics: %s | F7 Shuffle: %s | F8 AutoRec: %s | F9 Thumb: %s | F10 Theme: {T}",
		onOffPlaceholder(p.sponsorBlock),
		onOffPlaceholder(p.repeatPlaylist),
		onOffPlaceholder(p.showSyncedLyrics),
		onOffPlaceholder(p.shuffle),
		onOffPlaceholder(p.autoRecommend),
		onOffPlaceholder(p.autoThumbnail),
	)
	keysLine := "Space Play/Pause | Left/Right Skip | F5/Up/Down List | F1 Help"

	lines := make([]string, 0, 8)
	if walkman {
		label := "HITAM"
		if p.themeMode == themeWalkmanOrange {
			label = "ORANGE"
		}
		lines = append(lines, walkmanHeaderLine(p.currentIndex, len(p.playlist), width, label))
	}
	lines = append(lines,
		truncateLine(firstLine, width),
		p.playbackProgressLine(position, elapsed, total, width, false, t),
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

		lyricIcon := " ♪ "
		lines = append(lines, truncateLine("   "+prevText, width))
		lines = append(lines, truncateLine(lyricIcon+currText, width))
		lines = append(lines, truncateLine("   "+nextText, width))
	}

	togglesLine = truncateLine(togglesLine, width)
	togglesLine = strings.ReplaceAll(togglesLine, "{1}", t.toggleOn+"ON "+t.reset+t.controls)
	togglesLine = strings.ReplaceAll(togglesLine, "{0}", t.toggleOff+"OFF"+t.reset+t.controls)
	themeBadge := t.toggleOff + p.themeShortLabel() + t.reset + t.controls
	if walkman {
		themeBadge = t.toggleOn + p.themeShortLabel() + t.reset + t.controls
	}
	togglesLine = strings.ReplaceAll(togglesLine, "{T}", themeBadge)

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

func (p *player) playbackProgressLine(position, elapsed, total, width int, colored bool, t uiTheme) string {
	elapsedTime := formatPlaybackTime(elapsed)
	totalTime := formatPlaybackTime(total)
	timeText := fmt.Sprintf(" %s / %s", elapsedTime, totalTime)
	barWidth := maxInt(5, width-len([]rune(timeText))-2)
	mask := p.skipMask(total, barWidth)
	if !colored {
		return truncateLine("["+seekBar(position, barWidth, mask)+"]"+timeText, width)
	}
	return coloredSeekBar(position, barWidth, mask, t) + t.timeText + timeText + t.reset
}

func seekBar(position, width int, skipMask []bool) string {
	if width <= 0 {
		return ""
	}
	filled := width
	head := -1
	if position < 100 {
		filled = clamp(position*width/100, 0, width-1)
		head = filled
	}
	var b strings.Builder
	b.Grow(width * 3)
	for i := 0; i < width; i++ {
		switch {
		case i == head:
			b.WriteRune('\u2588')
		case i < len(skipMask) && skipMask[i]:
			b.WriteRune('\u2592')
		case i < filled:
			b.WriteRune('\u2593')
		default:
			b.WriteRune('\u2591')
		}
	}
	return b.String()
}

func coloredSeekBar(position, width int, skipMask []bool, t uiTheme) string {
	if width <= 0 {
		return ""
	}
	filled := width
	head := -1
	if position < 100 {
		filled = clamp(position*width/100, 0, width-1)
		head = filled
	}
	var b strings.Builder
	b.WriteString(t.barFrame)
	b.WriteByte('[')
	lastColor := ""
	for i := 0; i < width; i++ {
		var color string
		var ch rune
		switch {
		case i == head:
			color, ch = t.barHead, '\u2588'
		case i < len(skipMask) && skipMask[i]:
			color, ch = t.barSkip, '\u2592'
		case i < filled:
			color, ch = t.barFill, '\u2588'
		default:
			color, ch = t.barEmpty, '\u2591'
		}
		if color != lastColor {
			b.WriteString(color)
			lastColor = color
		}
		b.WriteRune(ch)
	}
	b.WriteString(t.reset)
	b.WriteString(t.barFrame)
	b.WriteByte(']')
	return b.String()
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
	stateColor, badgeColor := t.stopped, t.badgeStopped
	if status == nil {
		stateColor, badgeColor = t.offline, t.badgeOffline
	} else {
		position = clamp(int(status.Position*100+0.5), 0, 100)
		elapsed, total = maxInt(status.Time, 0), maxInt(status.Length, 0)
		switch strings.ToLower(status.State) {
		case "playing":
			stateColor, badgeColor = t.playing, t.badgePlaying
		case "paused":
			stateColor, badgeColor = t.paused, t.badgePaused
		case "stopped":
			stateColor, badgeColor = t.stopped, t.badgeStopped
		}
	}

	linesCount := len(lines)
	if linesCount > 0 {
		fmt.Printf("\x1b7\x1b[%dA\r", linesCount)
	}

	walkman := p.isWalkmanTheme()
	offset := 0
	if walkman {
		offset = 1
	}
	for i, line := range lines {
		if i > 0 {
			fmt.Print("\n")
		}
		switch {
		case walkman && i == 0:
			writeStatusLine(t, t.accent, line)
		case i == offset:
			writeStatusLine(t, "", formatStatusTitleLine(t, badgeColor, stateColor, line))
		case i == offset+1:
			writeStatusLine(t, "", p.playbackProgressLine(position, elapsed, total, width, true, t))
		case p.showSyncedLyrics && i >= offset+2 && i <= offset+4:
			if i == offset+3 {
				writeStatusLine(t, t.lyricActive, line)
			} else {
				writeStatusLine(t, t.lyricDim, line)
			}
		case i == len(lines)-1:
			writeStatusLine(t, t.keys, line)
		default:
			writeStatusLine(t, t.controls, line)
		}
	}
	fmt.Print("\x1b8")
}

func formatStatusTitleLine(t uiTheme, badgeColor, stateColor, line string) string {
	if len(line) >= 6 && line[0] == '(' && line[5] == ')' {
		return t.paint(badgeColor, line[:6]) + stateColor + line[6:]
	}
	return stateColor + line
}

func writeStatusLine(t uiTheme, color, line string) {
	fmt.Printf("\x1b[2K\r%s%s%s", color, line, t.reset)
}

func (p *player) expectedStatusLinesCount() int {
	lines := 4
	if p.showSyncedLyrics {
		lines += 3
	}
	if p.isWalkmanTheme() {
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
	switch normalizeTheme(p.themeMode) {
	case themeWalkmanOrange:
		return t.paint(t.prompt, " "+walkmanLogo+" walkman ") + " "
	case themeWalkmanBlack:
		return t.paint(t.prompt, walkmanLogo+" walkman: ")
	default:
		return t.paint(t.prompt, "ytplayer: ")
	}
}

func (p *player) redrawPrompt(buffer []rune) {
	t := p.theme()
	fmt.Print("\r\x1b[2K", p.promptLabel(), t.paint(t.text, string(buffer)))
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
				case keyF3:
					return p.submitCommand([]rune("__toggle_sponsorblock"))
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
				t := p.theme()
				fmt.Print(t.paint(t.text, string(key.char)))
			}
		}
		if time.Since(lastStatus) >= refresh {
			lastStatus = time.Now()
			currentWidth := terminalWidth()
			if currentWidth != lastWidth {
				lastWidth = currentWidth
				p.clearScreen()
				linesCount := p.expectedStatusLinesCount()
				t := p.theme()
				fmt.Print(strings.Repeat("\n", linesCount), p.promptLabel(), t.paint(t.text, string(buffer)))
			}
			status, _ := p.getVLCStatus()
			if status != nil && p.currentSong != nil {
				p.updateWindowsMediaTimeline(status.State, maxInt(status.Time, 0), maxInt(status.Length, 0))
			}
			skipped := p.checkSponsorBlock(status)
			if skipped || p.playbackPending {
				refresh = 250 * time.Millisecond
			} else if status != nil && status.State == "playing" {
				refresh = 750 * time.Millisecond
			} else {
				refresh = 2500 * time.Millisecond
			}
			if len(buffer) == 0 {
				p.writeStatus(status)
			}
			if p.autoNext(status) {
				refresh = 400 * time.Millisecond
				linesCount := p.expectedStatusLinesCount()
				t := p.theme()
				fmt.Print(strings.Repeat("\n", linesCount), p.promptLabel(), t.paint(t.text, string(buffer)))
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
		fmt.Println(t.paint(t.text, line))
	}
}

func (p *player) showFullPlaylist() {
	t := p.theme()
	if len(p.playlist) == 0 {
		fmt.Println("Playlist is empty")
		return
	}
	fmt.Printf("\n%s\n", t.paint(t.accent, fmt.Sprintf("Playlist (%d songs):", len(p.playlist))))
	for i, song := range p.playlist {
		marker := " "
		title := song.Title
		if song.Channel != "" {
			title = song.Title + " - " + song.Channel
		}
		if i == p.currentIndex {
			fmt.Printf("%s %3d. %s\n", t.paint(t.highlight, ">"), i+1, t.paint(t.highlight, title))
		} else {
			fmt.Println(t.paint(t.text, fmt.Sprintf("%s %3d. %s", marker, i+1, title)))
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
	fmt.Printf("\n%s\n", t.paint(t.accent,
		fmt.Sprintf("Playlist (%d-%d of %d):", start+1, end, len(p.playlist))))
	for i := start; i < end; i++ {
		marker := " "
		if i == p.currentIndex {
			fmt.Printf("%s %3d. %s\n",
				t.paint(t.highlight, ">"), i+1, t.paint(t.highlight, p.playlist[i].Title))
			continue
		}
		fmt.Println(t.paint(t.text, fmt.Sprintf("%s %3d. %s", marker, i+1, p.playlist[i].Title)))
	}
}

func (p *player) showLibrary() {
	t := p.theme()
	p.restoreLibrary()
	fmt.Println("\n" + t.paint(t.accent, "Local Playlist Manager:"))
	if len(p.library) == 0 {
		fmt.Println(t.paint(t.text, "No local playlists. Use playlist save or profile add <number|all> first."))
		return
	}
	for i, item := range p.library {
		fmt.Println(t.paint(t.text, fmt.Sprintf("%3d. %s (%d songs)", i+1, item.Title, item.SongCount)))
	}
	fmt.Println("\n" + t.paint(t.accent, "Use: playlist play <number>"))
	fmt.Println(t.paint(t.accent, "Or : playlist use <number> (load without playing)"))
}

func (p *player) showProfileResults() {
	t := p.theme()
	fmt.Println("\n" + t.paint(t.accent, "Profile Public Playlists:"))
	if len(p.profileResults) == 0 {
		fmt.Println(t.paint(t.text, "No profile playlist results"))
		return
	}
	for i, item := range p.profileResults {
		fmt.Println(t.paint(t.text, fmt.Sprintf("%3d. %s", i+1, item.Title)))
	}
	fmt.Println("\n" + t.paint(t.accent, "Use: profile add <number>"))
	fmt.Println(t.paint(t.accent, "Or : profile add all"))
}

func (p *player) showHelp() {
	t := p.theme()
	fmt.Println()
	fmt.Println(t.paint(t.accent, "Commands:"))
	fmt.Print(t.paint(t.text, `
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
  sponsorblock on|off  (sb) Toggle SponsorBlock skip non-music segments
  theme <1|2|3>        (t) Switch theme (1: Original, 2: Walkman Hitam, 3: Walkman Orange)
  status               Show playback status
  lyrics               (ly) Show lyrics
  thumbnail | thumb    (tb) Toggle auto cover thumbnail (same as F9)
  thumb on|off         Enable or disable auto cover thumbnail
  thumb ascii|block    Switch cover art between ASCII art and blocks
  now                  Show thumbnail and lyrics
  cache                Show cache usage
  help                 Show this help
  quit                 Exit player
`))
	fmt.Println()
	fmt.Println(t.paint(t.accent, "Keys:"))
	fmt.Print(t.paint(t.text, `
  Space  Play/Pause
  Left   Previous song (Ctrl+Left: Rewind 10s)
  Right  Next song (Ctrl+Right: Forward 10s)
  Up     Show previous playlist items
  Down   Show next playlist items
  F1     Show help
  F3     Toggle SponsorBlock
  F4     Toggle Repeat Playlist
  F6     Toggle Interactive Lyrics
  F7     Toggle Shuffle
  F8     Toggle Auto Recommendation
  F9     Toggle Auto Thumbnail
  F10    Cycle Theme (1: Original / 2: Walkman Hitam / 3: Walkman Orange)

System media keys (work even when window is not focused):
  Play/Pause, Stop, Next Track, Previous Track
`))
}
