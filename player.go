package main

import (
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func (p *player) playSong(index int) bool {
	if index < 0 || index >= len(p.playlist) {
		fmt.Println("Invalid song number")
		return false
	}
	song := p.playlist[index]
	if p.currentIndex != index {
		p.streamRetried = false
	}
	p.currentSong = &p.playlist[index]
	p.currentIndex = index
	p.autoAdvanceArmed = false
	p.playbackPending = false
	p.currentLyrics = nil
	vid := youtubeVideoID(&song)
	p.setSkipSegments(vid, nil)
	if p.sponsorBlock && vid != "" {
		go p.fetchSponsorBlock(vid)
	}
	if p.showSyncedLyrics {
		p.lyricsLoading = true
		go p.fetchLyricsSilent(&song)
	}
	nowTitle := song.nowPlayingTitle()
	p.setPlaybackTitle(">", nowTitle)
	if p.isWalkmanTheme() {
		t := p.theme()
		fmt.Printf("\n%s\n%s\n", t.paint(t.accent, "Now Playing:"), t.paint(t.playing, nowTitle))
	} else {
		fmt.Printf("\nNow Playing:\n%s\n", nowTitle)
	}
	cached := p.cacheFile(song.ID)
	if cached != "" {
		now := time.Now()
		_ = os.Chtimes(cached, now, now)
		fmt.Println("[CACHE]")
		if absolute, err := filepath.Abs(cached); err == nil {
			cached = absolute
		}
		if err := p.playStream(cached); err != nil {
			fmt.Println("VLC playback failed:", err)
			return false
		}
	} else {
		stream := p.streamURL(song.ID, song.SourceURL)
		if stream == "" {
			fmt.Println("Failed to get stream")
			return false
		}
		if err := p.playStream(stream); err != nil {
			fmt.Println("VLC playback failed:", err)
			return false
		}
		if song.SourceURL == "" {
			p.backgroundCache(song.ID)
		}
	}
	p.playbackPending = true
	p.playbackStartedAt = time.Now()
	p.updateWindowsMediaTimeline("playing", 0, 0)
	p.preloadNext()
	p.saveState()
	return true
}

func (p *player) mediaPlay() {
	status, err := p.getVLCStatus()
	if err == nil && status.State == "playing" {
		return
	}
	if err == nil && status.State == "paused" {
		p.resume()
		return
	}
	if p.currentIndex >= 0 {
		p.playSong(p.currentIndex)
	} else if len(p.playlist) > 0 {
		p.playSong(0)
	} else {
		fmt.Println("Playlist is empty")
	}
}

func (p *player) togglePlayback() {
	status, err := p.getVLCStatus()
	if err != nil {
		fmt.Println("VLC is not responding")
		return
	}
	switch status.State {
	case "playing":
		_ = p.vlcRequest("pl_pause", nil)
		title := p.currentTitle()
		p.setPlaybackTitle("||", title)
		fmt.Println("Paused:", title)
		p.updateWindowsMedia("paused")
	case "paused":
		_ = p.vlcRequest("pl_pause", nil)
		title := p.currentTitle()
		p.setPlaybackTitle(">", title)
		fmt.Println("Playing:", title)
		p.updateWindowsMedia("playing")
	default:
		if p.currentIndex >= 0 {
			p.playSong(p.currentIndex)
		} else if len(p.playlist) > 0 {
			p.playSong(0)
		} else {
			fmt.Println("Playlist is empty")
		}
	}
}

func (p *player) nextIndex() int {
	if len(p.playlist) == 0 {
		return -1
	}
	if len(p.queue) > 0 {
		song := p.queue[0]
		p.queue = p.queue[1:]
		for i := range p.playlist {
			if p.playlist[i].ID == song.ID {
				return i
			}
		}
	}
	if p.shuffle {
		return rand.Intn(len(p.playlist))
	}
	if p.currentIndex+1 < len(p.playlist) {
		return p.currentIndex + 1
	}
	if p.autoRecommend && p.currentSong != nil && youtubeVideoID(p.currentSong) != "" {
		if recommendation := p.popRecommendation(); recommendation != nil {
			p.playlist = append(p.playlist, *recommendation)
			fmt.Printf("Recommended:\n%s\n", recommendation.Title)
			return len(p.playlist) - 1
		}
	}
	if p.repeatPlaylist {
		return 0
	}
	return -1
}

func (p *player) popRecommendation() *Song {
	known := make(map[string]bool, len(p.playlist)*2)
	for _, song := range p.playlist {
		known[song.ID] = true
		if vid := youtubeVideoID(&song); vid != "" {
			known[vid] = true
		}
	}
	for len(p.recQueue) > 0 {
		candidate := p.recQueue[0]
		p.recQueue = p.recQueue[1:]
		if !known[candidate.ID] {
			return &candidate
		}
	}
	seedID := youtubeVideoID(p.currentSong)
	p.recQueue = p.recommendations(seedID)
	if len(p.recQueue) == 0 && len(p.playlist) > 0 {
		firstID := youtubeVideoID(&p.playlist[0])
		if firstID != "" && firstID != seedID {
			p.recQueue = p.recommendations(firstID)
		}
	}
	if len(p.recQueue) == 0 {
		return nil
	}
	candidate := p.recQueue[0]
	p.recQueue = p.recQueue[1:]
	return &candidate
}

func (p *player) playNextWithFallback() bool {
	for attempt := 0; attempt < 3; attempt++ {
		next := p.nextIndex()
		if next < 0 {
			return false
		}
		if p.playSong(next) {
			return true
		}
		if !p.autoRecommend {
			return false
		}
	}
	return false
}

func (p *player) consoleTitle(prefix, songTitle string) string {
	brand := "ytplayer go"
	if p.isWalkmanTheme() {
		brand = walkmanLogo + " Walkman"
	}
	if songTitle != "" {
		if prefix != "" {
			return prefix + " " + songTitle + " — " + brand
		}
		return songTitle + " — " + brand
	}
	if prefix != "" {
		return prefix + " " + brand
	}
	if p.isWalkmanTheme() {
		return walkmanLogo + " Walkman — ytplayer go"
	}
	return brand
}

func (p *player) setPlaybackTitle(prefix, songTitle string) {
	setConsoleTitle(p.consoleTitle(prefix, songTitle))
}

func (p *player) finishPlaylist(message string) {
	p.autoAdvanceArmed = false
	p.playbackPending = false
	p.streamFailRetries = 0
	p.streamRetried = false
	p.setPlaybackTitle("[]", "")
	p.updateWindowsMedia("stopped")
	fmt.Println(message)
}

func (p *player) nextSong() {
	if len(p.playlist) == 0 {
		return
	}
	if !p.playNextWithFallback() {
		_ = p.vlcRequest("pl_stop", nil)
		p.finishPlaylist("End of playlist")
	}
}

func (p *player) prevSong() {
	if len(p.playlist) == 0 {
		return
	}
	index := p.currentIndex - 1
	if index < 0 {
		index = len(p.playlist) - 1
	}
	p.playSong(index)
}

func (p *player) preloadNext() {
	next := p.currentIndex + 1
	if next >= len(p.playlist) {
		if !p.repeatPlaylist || p.autoRecommend {
			return
		}
		next = 0
	}
	if next < 0 || next == p.currentIndex || p.cacheFile(p.playlist[next].ID) != "" {
		return
	}
	fmt.Printf("\nPreloading:\n%s\n", p.playlist[next].Title)
	p.backgroundCache(p.playlist[next].ID)
}

func (p *player) advanceAutoNext(reason string) bool {
	p.streamRetried = false
	p.clearScreen()
	fmt.Println(reason)
	if !p.playNextWithFallback() {
		p.finishPlaylist("Playlist finished.")
		return true
	}
	if p.autoThumbnail {
		p.showThumbnail()
	}
	return true
}

func (p *player) autoNext(status *vlcStatus) bool {
	if p.currentSong == nil || status == nil {
		return false
	}
	if status.State == "playing" {
		if statusHasPlaybackProgress(status) {
			p.autoAdvanceArmed = true
			p.playbackPending = false
			p.streamFailRetries = 0
			p.streamRetried = false
		}
		return false
	}
	if status.State != "stopped" {
		return false
	}
	if p.autoAdvanceArmed {
		p.autoAdvanceArmed = false
		p.playbackPending = false
		p.streamFailRetries = 0
		return p.advanceAutoNext("Song finished. Playing next...")
	}
	if p.playbackPending && time.Since(p.playbackStartedAt) >= 1500*time.Millisecond {
		p.playbackPending = false
		if !p.streamRetried && p.currentIndex >= 0 && p.currentIndex < len(p.playlist) {
			p.streamRetried = true
			p.clearScreen()
			fmt.Println("Stream stopped unexpectedly. Retrying...")
			if p.playSong(p.currentIndex) {
				return true
			}
		}
		canAdvance := p.autoRecommend || p.currentIndex+1 < len(p.playlist) || p.repeatPlaylist
		if p.streamFailRetries < 2 && canAdvance {
			p.streamFailRetries++
			return p.advanceAutoNext("Stream stopped unexpectedly. Trying next...")
		}
		p.streamFailRetries = 0
		p.streamRetried = false
	}
	return false
}

func statusHasPlaybackProgress(status *vlcStatus) bool {
	return status.Length > 0 || status.Time > 0 || status.Position > 0
}

func (p *player) loadYouTubePlaylist(rawURL string) {
	rawURL = sanitizeInput(rawURL)
	u, err := url.Parse(rawURL)
	if err != nil || !u.IsAbs() || (u.Scheme != "http" && u.Scheme != "https") {
		fmt.Println("Invalid playlist URL")
		return
	}
	fmt.Println("\nLoading playlist...")
	stopSpinner := startSpinner("Loading playlist")
	source, err := p.youtubePlaylist(rawURL)
	stopSpinner()
	if err != nil {
		fmt.Println("Failed to load playlist:", err)
		return
	}
	p.playlist = source.Songs
	p.currentSource = source
	p.currentIndex, p.currentSong, p.recQueue = -1, nil, nil
	p.savePlaylist()
	fmt.Printf("\nPlaylist loaded:\n%d songs\n", len(p.playlist))
}

func (p *player) playSingleURL(rawURL string) {
	rawURL = sanitizeInput(rawURL)
	u, err := url.Parse(rawURL)
	if err != nil || !u.IsAbs() || (u.Scheme != "http" && u.Scheme != "https") {
		fmt.Println("Invalid media URL")
		return
	}
	song := Song{ID: u.String(), Title: u.String(), SourceURL: u.String()}
	p.playlist, p.currentSource, p.currentSong, p.currentIndex, p.recQueue = []Song{song}, nil, nil, -1, nil
	p.playSong(0)
}

func (p *player) saveLoadedPlaylist() {
	if p.currentSource == nil {
		fmt.Println("No URL playlist to save. Use playlist load <url> first.")
		return
	}
	id := p.currentSource.ID
	if id == "" {
		id = strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	fileName := safeID(id) + ".json"
	if err := writeJSON(filepath.Join(p.cfg.PlaylistLibraryDir, fileName), p.playlist); err != nil {
		fmt.Println("Could not save local playlist:", err)
		return
	}
	p.restoreLibrary()
	title := p.currentSource.Title
	if title == "" {
		title = "YouTube Playlist"
	}
	entry := PlaylistEntry{
		ID: id, Title: title, URL: p.currentSource.URL, File: fileName,
		SongCount: len(p.playlist), ImportedAt: time.Now().Format(time.RFC3339Nano),
	}
	updated := false
	for i := range p.library {
		if p.library[i].ID == id {
			p.library[i], updated = entry, true
			break
		}
	}
	if !updated {
		p.library = append(p.library, entry)
	}
	p.saveLibrary()
	if updated {
		fmt.Println("Updated local playlist:", title)
	} else {
		fmt.Println("Saved local playlist:", title)
	}
}

func (p *player) importProfilePlaylist(index int) bool {
	if index < 0 || index >= len(p.profileResults) {
		fmt.Println("Invalid profile playlist number")
		return false
	}
	item := p.profileResults[index]
	fmt.Printf("\nImporting playlist:\n%s\n", item.Title)
	stopSpinner := startSpinner("Importing playlist")
	source, err := p.youtubePlaylist(item.URL)
	stopSpinner()
	if err != nil {
		fmt.Println("Playlist was not added:", err)
		return false
	}
	fileName := safeID(item.ID) + ".json"
	if err := writeJSON(filepath.Join(p.cfg.PlaylistLibraryDir, fileName), source.Songs); err != nil {
		fmt.Println("Playlist was not added:", err)
		return false
	}
	p.restoreLibrary()
	entry := PlaylistEntry{
		ID: item.ID, Title: item.Title, URL: item.URL, File: fileName,
		SongCount: len(source.Songs), ImportedAt: time.Now().Format(time.RFC3339Nano),
	}
	updated := false
	for i := range p.library {
		if p.library[i].ID == item.ID {
			p.library[i], updated = entry, true
			break
		}
	}
	if !updated {
		p.library = append(p.library, entry)
	}
	p.saveLibrary()
	fmt.Printf("Added local playlist: %d songs\n", len(source.Songs))
	return true
}

func (p *player) useLocalPlaylist(index int, play bool) {
	p.restoreLibrary()
	if index < 0 || index >= len(p.library) {
		fmt.Println("Invalid local playlist number")
		return
	}
	item := p.library[index]
	var songs []Song
	if err := readJSON(filepath.Join(p.cfg.PlaylistLibraryDir, item.File), &songs); err != nil {
		fmt.Println("Could not read local playlist:", err)
		return
	}
	if len(songs) == 0 {
		fmt.Println("Local playlist is empty")
		return
	}
	p.playlist, p.currentSource, p.currentSong, p.currentIndex, p.queue, p.recQueue = songs, nil, nil, -1, nil, nil
	p.savePlaylist()
	p.saveState()
	fmt.Printf("\nSelected playlist:\n%s (%d songs)\n", item.Title, len(songs))
	if play {
		p.playSong(0)
	}
}

func (p *player) deleteLocalPlaylist(index int) {
	p.restoreLibrary()
	if index < 0 || index >= len(p.library) {
		fmt.Println("Invalid local playlist number")
		return
	}
	item := p.library[index]
	fmt.Printf("\nDelete '%s' from local library? (y/N): ", item.Title)
	confirmed := false
	if p.console != nil {
		for {
			key, ok := p.console.readKey(30 * time.Second)
			if !ok || key.virtual == keyEnter {
				break
			}
			if key.char == 'y' || key.char == 'Y' {
				fmt.Println("y")
				confirmed = true
				break
			}
			if key.char == 'n' || key.char == 'N' {
				fmt.Println("n")
				break
			}
		}
	}
	if !confirmed {
		fmt.Println("Delete cancelled")
		return
	}
	_ = os.Remove(filepath.Join(p.cfg.PlaylistLibraryDir, item.File))
	p.library = append(p.library[:index], p.library[index+1:]...)
	p.saveLibrary()
	fmt.Println("Deleted local playlist:", item.Title)
}

func (p *player) currentTitle() string {
	if p.currentSong == nil {
		return "Nothing playing"
	}
	return p.currentSong.nowPlayingTitle()
}

func (p *player) updateWindowsMedia(state string) {
	if state == "stopped" {
		p.updateWindowsMediaTimeline(state, 0, 0)
		return
	}
	p.updateWindowsMediaTimeline(state, -1, -1)
}

func (p *player) updateWindowsMediaTimeline(state string, positionSec, lengthSec int) {
	if p.windowsMedia == nil {
		return
	}
	if p.currentSong == nil {
		p.windowsMedia.update("", "", "stopped", 0, 0)
		return
	}
	title, artist := p.currentSong.mediaMetadata()
	p.windowsMedia.update(title, artist, state, positionSec, lengthSec)
}

func (s Song) mediaMetadata() (string, string) {
	title := strings.TrimSpace(s.Track)
	if title == "" {
		title = strings.TrimSpace(s.Title)
	}
	artist := strings.TrimSpace(s.Artist)
	if artist == "" {
		artist = strings.TrimSpace(s.Channel)
	}
	return title, artist
}

func (s Song) nowPlayingTitle() string {
	title := strings.TrimSpace(s.Track)
	if title == "" {
		title = strings.TrimSpace(s.Title)
	}
	artist := strings.TrimSpace(s.Artist)
	if artist == "" {
		return title
	}
	return fmt.Sprintf("%s - %s", title, artist)
}
