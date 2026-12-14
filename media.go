package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func (p *player) currentSongOrWarn() *Song {
	if p.currentSong == nil {
		fmt.Println("Nothing is playing")
		return nil
	}
	return p.currentSong
}

func (p *player) thumbnailFile(videoID string) string {
	path := filepath.Join(p.cfg.CacheDir, videoID+".thumbnail.jpg")
	if fileExists(path) {
		return path
	}
	stopSpinner := startSpinner("Loading thumbnail")
	resp, err := p.httpClient.Get("https://i.ytimg.com/vi/" + url.PathEscape(videoID) + "/hqdefault.jpg")
	if err != nil {
		stopSpinner()
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		stopSpinner()
		return ""
	}
	file, err := os.Create(path)
	if err != nil {
		stopSpinner()
		return ""
	}
	_, copyErr := io.Copy(file, resp.Body)
	closeErr := file.Close()
	stopSpinner()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(path)
		return ""
	}
	return path
}

func (p *player) showThumbnail() {
	song := p.currentSongOrWarn()
	if song == nil {
		return
	}
	path := p.thumbnailFile(song.ID)
	if path == "" {
		fmt.Println("Could not load thumbnail")
		return
	}
	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Could not load thumbnail:", err)
		return
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	if err != nil {
		fmt.Println("Could not render color thumbnail:", err)
		return
	}
	t := p.theme()
	width := clamp(p.cfg.ThumbnailWidth, 8, maxInt(8, terminalWidth()-2))
	availableRows := maxInt(4, terminalHeight()-p.expectedStatusLinesCount()-8)
	fmt.Printf("\n%s\n", t.paint(t.accent, "Thumbnail: "+song.nowPlayingTitle()))
	renderThumbnail(img, width, availableRows, p.themeMode == themeWalkmanBlack, t.reset)
}

func (p *player) showSearchThumbnail(raw string) {
	index, ok := oneBasedIndex(raw)
	if !ok || index >= len(p.searchResults) {
		fmt.Println("Invalid search result number")
		return
	}
	song := p.searchResults[index]
	img, err := p.fetchThumbnailImage(song.ID)
	if err != nil {
		fmt.Println("Could not load thumbnail:", err)
		return
	}
	t := p.theme()
	fmt.Printf("\n%s\n", t.paint(t.accent, "Thumbnail: "+song.Title))
	width := clamp(p.cfg.ThumbnailWidth, 8, maxInt(8, terminalWidth()-2))
	availableRows := maxInt(4, terminalHeight()-p.expectedStatusLinesCount()-8)
	renderThumbnail(img, width, availableRows, p.themeMode == themeWalkmanBlack, t.reset)
}

func (p *player) fetchThumbnailImage(videoID string) (image.Image, error) {
	stopSpinner := startSpinner("Loading thumbnail")
	resp, err := p.httpClient.Get("https://i.ytimg.com/vi/" + url.PathEscape(videoID) + "/hqdefault.jpg")
	if err != nil {
		stopSpinner()
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		stopSpinner()
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	img, _, err := image.Decode(resp.Body)
	stopSpinner()
	return img, err
}

func thumbnailPixelRGB(c interface{ RGBA() (uint32, uint32, uint32, uint32) }, orangeMode bool) (uint8, uint8, uint8) {
	r, g, b, _ := c.RGBA()
	r8, g8, b8 := uint8(r>>8), uint8(g>>8), uint8(b>>8)
	if !orangeMode {
		return r8, g8, b8
	}
	lum := (299*int(r8) + 587*int(g8) + 114*int(b8)) / 1000
	return uint8(lum), uint8(lum * 48 / 100), uint8(lum * 5 / 100)
}

func renderThumbnail(img image.Image, width, rows int, amberTint bool, reset string) {
	if reset == "" {
		reset = ansiReset
	}
	width, pixelHeight := thumbnailRenderSize(img.Bounds(), width, rows)
	for y := 0; y < pixelHeight; y += 2 {
		for x := 0; x < width; x++ {
			tr, tg, tb := thumbnailPixelRGB(sampleImage(img, x, y, width, pixelHeight), amberTint)
			br, bg, bb := thumbnailPixelRGB(sampleImage(img, x, y+1, width, pixelHeight), amberTint)
			fmt.Printf("\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀",
				tr, tg, tb, br, bg, bb)
		}
		fmt.Print(reset + "\n")
	}
}

func thumbnailRenderSize(bounds image.Rectangle, width, rows int) (int, int) {
	pixelHeight := maxInt(2, int(math.Round(float64(bounds.Dy())/float64(bounds.Dx())*float64(width))))
	if pixelHeight%2 != 0 {
		pixelHeight++
	}
	if rows > 0 && (pixelHeight/2) > rows {
		pixelHeight = maxInt(2, rows*2)
		derivedWidth := int(math.Round(float64(bounds.Dx()) / float64(bounds.Dy()) * float64(pixelHeight)))
		return maxInt(8, minInt(width, derivedWidth)), pixelHeight
	}
	return width, pixelHeight
}

func sampleImage(img image.Image, x, y, width, height int) interface {
	RGBA() (uint32, uint32, uint32, uint32)
} {
	b := img.Bounds()
	srcX := b.Min.X + x*b.Dx()/width
	srcY := b.Min.Y + y*b.Dy()/height
	return img.At(srcX, srcY)
}

var (
	titleNoise = regexp.MustCompile(`(?i)\s*[\(\[][^(\[]*(official|audio|video|lyrics?|visuali[sz]er|live)[^)\]]*[\)\]]`)
	timeTag    = regexp.MustCompile(`(?m)^\[(?:\d{2}:)?\d{2}:\d{2}(?:\.\d+)?\]\s*`)
	wordNoise  = regexp.MustCompile(`[^\p{L}\p{N}]+`)
	spaceRun   = regexp.MustCompile(`\s+`)
)

const lyricsSearchTimeout = 10 * time.Second

func lyricsSearchTitle(title string) string {
	return strings.TrimSpace(spaceRun.ReplaceAllString(titleNoise.ReplaceAllString(title, ""), " "))
}

func lyricsQuery(title string, metadata *ytEntry) string {
	if metadata != nil && metadata.Artist != "" {
		track := metadata.Track
		if track == "" {
			track = metadata.Title
		}
		if track != "" {
			return lyricsSearchTitle(metadata.Artist + " " + track)
		}
	}
	return lyricsSearchTitle(title)
}

func lyricsMatchScore(query string, result lyricsResult) float64 {
	queryWords := strings.Fields(wordNoise.ReplaceAllString(strings.ToLower(query), " "))
	if len(queryWords) == 0 {
		return 0
	}
	resultWords := strings.Fields(wordNoise.ReplaceAllString(
		strings.ToLower(result.ArtistName+" "+result.TrackName), " "))
	available := make(map[string]int, len(resultWords))
	for _, word := range resultWords {
		available[word]++
	}
	matches := 0
	for _, word := range queryWords {
		if available[word] > 0 {
			matches++
			available[word]--
		}
	}
	return float64(matches) / float64(len(queryWords))
}

func bestLyricsResult(query string, results []lyricsResult) *lyricsResult {
	bestIndex, bestScore := -1, 0.0
	for i := range results {
		if results[i].PlainLyrics == "" && results[i].SyncedLyrics == "" {
			continue
		}
		score := lyricsMatchScore(query, results[i])
		if score > bestScore {
			bestIndex, bestScore = i, score
		}
	}
	if bestIndex < 0 || bestScore < 0.6 {
		return nil
	}
	return &results[bestIndex]
}

func (p *player) showLyrics() {
	song := p.currentSongOrWarn()
	if song == nil {
		return
	}
	stopSpinner := startSpinner("Loading YouTube metadata")
	metadata, err := p.videoMetadata(song.ID, song.SourceURL)
	stopSpinner()
	if err != nil {
		metadata = nil
	}
	query := lyricsQuery(song.Title, metadata)
	fmt.Printf("\nLyrics: %s\n", query)
	ctx, cancel := context.WithTimeout(context.Background(), lyricsSearchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.cfg.LyricsAPI+"?q="+url.QueryEscape(query), nil)
	if err != nil {
		fmt.Println("Could not load lyrics:", err)
		return
	}
	req.Header.Set("User-Agent", "ytmusic-cli-go/1.0")
	stopSpinner = startSpinner("Searching LRCLIB")
	resp, err := p.httpClient.Do(req)
	if err != nil {
		stopSpinner()
		if errors.Is(err, context.DeadlineExceeded) {
			fmt.Println("Lyrics search timed out")
			return
		}
		fmt.Println("Could not load lyrics:", err)
		return
	}
	defer resp.Body.Close()
	var results []lyricsResult
	if err := decodeJSON(resp.Body, &results); err != nil {
		stopSpinner()
		if errors.Is(err, context.DeadlineExceeded) {
			fmt.Println("Lyrics search timed out")
			return
		}
		fmt.Println("Could not load lyrics:", err)
		return
	}
	stopSpinner()
	result := bestLyricsResult(query, results)
	if result == nil {
		fmt.Println("Lyrics not found")
		return
	}
	if result.SyncedLyrics != "" {
		p.currentLyrics = parseSyncedLyrics(result.SyncedLyrics)
	}

	lyrics := result.PlainLyrics
	if lyrics == "" {
		lyrics = timeTag.ReplaceAllString(result.SyncedLyrics, "")
	}
	t := p.theme()
	fmt.Printf("\n%s\n\n%s\n\n%s\n",
		t.paint(t.accent, result.TrackName+" - "+result.ArtistName),
		t.paint(t.text, strings.TrimSpace(lyrics)),
		t.paint(t.lyricDim, "Lyrics provided by LRCLIB"))
}

func (p *player) fetchLyricsSilent(song *Song) {
	if song == nil {
		return
	}
	p.lyricsLoading = true
	defer func() { p.lyricsLoading = false }()
	metadata, err := p.videoMetadata(song.ID, song.SourceURL)
	if err != nil {
		metadata = nil
	}
	query := lyricsQuery(song.Title, metadata)
	ctx, cancel := context.WithTimeout(context.Background(), lyricsSearchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.cfg.LyricsAPI+"?q="+url.QueryEscape(query), nil)
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", "ytmusic-cli-go/1.0")
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	var results []lyricsResult
	if err := decodeJSON(resp.Body, &results); err != nil {
		return
	}
	result := bestLyricsResult(query, results)
	if result != nil && result.SyncedLyrics != "" {
		p.currentLyrics = parseSyncedLyrics(result.SyncedLyrics)
	}
}

func parseSyncedLyrics(lrc string) []LyricLine {
	var lines []LyricLine
	for _, line := range strings.Split(lrc, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "[") {
			continue
		}
		endIdx := strings.Index(line, "]")
		if endIdx == -1 {
			continue
		}
		timeStr := line[1:endIdx]
		text := strings.TrimSpace(line[endIdx+1:])
		
		parts := strings.Split(timeStr, ":")
		if len(parts) >= 2 {
			minStr := parts[len(parts)-2]
			secStr := parts[len(parts)-1]
			if dotIdx := strings.Index(secStr, "."); dotIdx != -1 {
				secStr = secStr[:dotIdx]
			}
			min, err1 := strconv.Atoi(minStr)
			sec, err2 := strconv.Atoi(secStr)
			if err1 == nil && err2 == nil {
				lines = append(lines, LyricLine{TimeSeconds: min*60 + sec, Text: text})
			}
		}
	}
	return lines
}
