package main

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	sponsorBlockAPI        = "https://sponsor.ajay.app/api/skipSegments"
	sponsorBlockCategories = `["music_offtopic","sponsor","intro","outro","selfpromo","interaction","preview","filler"]`
	sponsorBlockTimeout    = 5 * time.Second
)

type skipSegment struct {
	Start    float64
	End      float64
	Category string
	Skipped  bool
}

type sponsorBlockEntry struct {
	Category   string    `json:"category"`
	ActionType string    `json:"actionType"`
	Segment    []float64 `json:"segment"`
}

func youtubeVideoID(song *Song) string {
	if song == nil {
		return ""
	}
	if song.SourceURL == "" {
		id := strings.TrimSpace(song.ID)
		if id != "" && !strings.ContainsAny(id, ":/?# ") {
			return id
		}
	}
	raw := strings.TrimSpace(song.SourceURL)
	if raw == "" {
		raw = strings.TrimSpace(song.ID)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	switch {
	case host == "youtu.be":
		return strings.Trim(strings.Split(strings.TrimPrefix(u.Path, "/"), "/")[0], "/")
	case host == "youtube.com" || strings.HasSuffix(host, ".youtube.com") || host == "youtube-nocookie.com" || strings.HasSuffix(host, ".youtube-nocookie.com"):
		if v := strings.TrimSpace(u.Query().Get("v")); v != "" {
			return v
		}
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) >= 2 {
			switch parts[0] {
			case "shorts", "embed", "live", "v":
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return ""
}

func mergeSkipSegments(entries []sponsorBlockEntry) []skipSegment {
	segments := make([]skipSegment, 0, len(entries))
	for _, e := range entries {
		if e.ActionType != "" && e.ActionType != "skip" {
			continue
		}
		if len(e.Segment) < 2 {
			continue
		}
		start, end := e.Segment[0], e.Segment[1]
		if start < 0 {
			start = 0
		}
		if end <= start {
			continue
		}
		segments = append(segments, skipSegment{Start: start, End: end, Category: e.Category})
	}
	if len(segments) == 0 {
		return nil
	}
	sort.Slice(segments, func(i, j int) bool {
		if segments[i].Start == segments[j].Start {
			return segments[i].End < segments[j].End
		}
		return segments[i].Start < segments[j].Start
	})
	merged := []skipSegment{segments[0]}
	for _, seg := range segments[1:] {
		last := &merged[len(merged)-1]
		if seg.Start <= last.End+0.5 {
			if seg.End > last.End {
				last.End = seg.End
			}
			continue
		}
		merged = append(merged, seg)
	}
	return merged
}

func (p *player) setSkipSegments(videoID string, segments []skipSegment) {
	p.skipMu.Lock()
	p.skipVideoID = videoID
	p.skipSegments = segments
	p.skipMu.Unlock()
}

func (p *player) fetchSponsorBlock(videoID string) {
	if videoID == "" {
		return
	}
	endpoint := p.sponsorBlockURL
	if endpoint == "" {
		endpoint = sponsorBlockAPI
	}
	client := p.httpClient
	if client == nil {
		client = &http.Client{Timeout: sponsorBlockTimeout}
	}
	ctx, cancel := context.WithTimeout(context.Background(), sponsorBlockTimeout)
	defer cancel()

	reqURL := endpoint + "?videoID=" + url.QueryEscape(videoID) + "&categories=" + url.QueryEscape(sponsorBlockCategories)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", "ytmusic-cli-go/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return
	}

	var entries []sponsorBlockEntry
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		return
	}
	merged := mergeSkipSegments(entries)
	p.skipMu.Lock()
	if p.skipVideoID == videoID {
		p.skipSegments = merged
	}
	p.skipMu.Unlock()
}

func (p *player) checkSponsorBlock(status *vlcStatus) bool {
	if !p.sponsorBlock || p.currentSong == nil || status == nil || status.State != "playing" || status.Length <= 0 {
		return false
	}
	videoID := youtubeVideoID(p.currentSong)
	if videoID == "" {
		return false
	}

	pos := float64(maxInt(status.Time, 0))
	var matched *skipSegment

	p.skipMu.Lock()
	if p.skipVideoID == videoID {
		for i := range p.skipSegments {
			seg := &p.skipSegments[i]
			if seg.Skipped {
				continue
			}
			if pos >= seg.Start-0.5 && pos < seg.End-0.5 {
				for j := 0; j <= i; j++ {
					p.skipSegments[j].Skipped = true
				}
				copySeg := *seg
				matched = &copySeg
				break
			}
		}
	}
	p.skipMu.Unlock()

	if matched == nil {
		return false
	}
	if matched.End >= float64(status.Length)-1.5 {
		_ = p.vlcRequest("pl_stop", nil)
		return true
	}
	target := int(math.Ceil(matched.End))
	p.seekTo(target)
	p.updateWindowsMediaTimeline("playing", target, status.Length)
	return true
}

func (p *player) skipMask(total, barWidth int) []bool {
	if !p.sponsorBlock || total <= 0 || barWidth <= 0 || p.currentSong == nil {
		return nil
	}
	videoID := youtubeVideoID(p.currentSong)
	if videoID == "" {
		return nil
	}
	p.skipMu.Lock()
	defer p.skipMu.Unlock()
	if p.skipVideoID != videoID || len(p.skipSegments) == 0 {
		return nil
	}
	mask := make([]bool, barWidth)
	hasSkip := false
	for _, seg := range p.skipSegments {
		if seg.End <= 0 || seg.Start >= float64(total) {
			continue
		}
		startCol := clamp(int(math.Floor(seg.Start*float64(barWidth)/float64(total))), 0, barWidth-1)
		endCol := clamp(int(math.Ceil(seg.End*float64(barWidth)/float64(total))), startCol+1, barWidth)
		for c := startCol; c < endCol; c++ {
			mask[c] = true
			hasSkip = true
		}
	}
	if !hasSkip {
		return nil
	}
	return mask
}
