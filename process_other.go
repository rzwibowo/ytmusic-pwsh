//go:build !windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
)

func attachProcessToJob(_ *os.Process) error { return nil }
func hideProcessWindow(_ *exec.Cmd)          {}

func acquireInstanceLock(name string) (func(), bool, error) {
	if name == "" {
		name = "ytplayergo_instance"
	}
	safe := strings.NewReplacer("\\", "_", "/", "_", ":", "_").Replace(name)
	file, err := os.OpenFile(filepath.Join(os.TempDir(), safe+".lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, false, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, false, nil
		}
		return nil, false, err
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
			_ = file.Close()
		})
	}, true, nil
}
