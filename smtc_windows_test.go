//go:build windows

package main

import (
	"testing"
	"time"
)

func waitSMTCApplied(t *testing.T, s *windowsMediaSession, wantCount int32) {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		if s.appliedCount.Load() >= wantCount {
			return
		}
		select {
		case <-s.appliedCh:
		case <-deadline:
			t.Fatalf("timed out waiting for SMTC update %d (got %d)", wantCount, s.appliedCount.Load())
		}
	}
}

func TestWindowsSMTCInitAndUpdate(t *testing.T) {
	s := startWindowsMediaSession(make(chan string, 4))
	defer s.close()

	if s.initErr != nil {
		t.Fatalf("initErr = %v, want nil", s.initErr)
	}

	s.update("I do know why...", "Nelixon", "playing")
	waitSMTCApplied(t, s, 1)
	s.mu.Lock()
	err1 := s.lastUpdateErr
	s.mu.Unlock()
	if err1 != nil {
		t.Fatalf("playing update error = %v, want nil", err1)
	}

	s.update("I do know why...", "Nelixon", "paused")
	waitSMTCApplied(t, s, 2)
	s.mu.Lock()
	err2 := s.lastUpdateErr
	s.mu.Unlock()
	if err2 != nil {
		t.Fatalf("paused update error = %v, want nil", err2)
	}
}
