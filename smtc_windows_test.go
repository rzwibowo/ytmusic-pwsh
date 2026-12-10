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
	if err := registerAppUserModelID(smtcAppUserModelID, smtcAppDisplayName); err != nil {
		t.Fatalf("registerAppUserModelID() = %v, want nil", err)
	}

	s := startWindowsMediaSession(make(chan string, 4))
	defer s.close()

	if s.initErr != nil {
		t.Fatalf("initErr = %v, want nil", s.initErr)
	}
	if s.smtc2 == nil {
		t.Fatal("smtc2 = nil, want non-nil ISystemMediaTransportControls2")
	}

	s.update("I do know why...", "Nelixon", "playing", 30, 237)
	waitSMTCApplied(t, s, 1)
	s.mu.Lock()
	err1 := s.lastUpdateErr
	s.mu.Unlock()
	if err1 != nil {
		t.Fatalf("playing update error = %v, want nil", err1)
	}

	s.update("I do know why...", "Nelixon", "playing", 35, 237)
	waitSMTCApplied(t, s, 2)
	s.mu.Lock()
	err2 := s.lastUpdateErr
	s.mu.Unlock()
	if err2 != nil {
		t.Fatalf("timeline update error = %v, want nil", err2)
	}

	s.update("I do know why...", "Nelixon", "paused", -1, -1)
	waitSMTCApplied(t, s, 3)
	s.mu.Lock()
	err3 := s.lastUpdateErr
	applied := s.applied
	s.mu.Unlock()
	if err3 != nil {
		t.Fatalf("paused update error = %v, want nil", err3)
	}
	if applied.positionSec != 35 || applied.lengthSec != 237 {
		t.Fatalf("paused timeline = (%d, %d), want (35, 237)", applied.positionSec, applied.lengthSec)
	}
}
