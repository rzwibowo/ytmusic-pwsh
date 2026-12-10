//go:build !windows

package main

type windowsMediaSession struct{}

func startWindowsMediaSession(commands chan<- string) *windowsMediaSession { return nil }
func (s *windowsMediaSession) update(title, artist, state string, positionSec, lengthSec int) {}
func (s *windowsMediaSession) close()                                      {}
