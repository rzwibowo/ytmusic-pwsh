//go:build windows

package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	roInitSingleThreaded = 0

	smtcAppUserModelID = "ytplayer.go"
	smtcAppDisplayName = "ytplayer go"
	ticksPerSecond     = int64(10_000_000)

	hkeyCurrentUser = uintptr(0x80000001)
	keySetValue     = 0x0002
	keyCreateSubKey = 0x0004
	regSZ           = 1

	wmClose      = 0x0010
	wmDestroy    = 0x0002
	wmSMTCUpdate = 0x8001

	smtcPlaybackClosed  = 0
	smtcPlaybackStopped = 2
	smtcPlaybackPlaying = 3
	smtcPlaybackPaused  = 4

	smtcMediaTypeMusic = 1

	smtcButtonPlay     = 0
	smtcButtonPause    = 1
	smtcButtonStop     = 2
	smtcButtonNext     = 6
	smtcButtonPrevious = 7
)

var (
	combase                                    = syscall.NewLazyDLL("combase.dll")
	procRoInitialize                           = combase.NewProc("RoInitialize")
	procRoUninitialize                         = combase.NewProc("RoUninitialize")
	procRoGetActivationFactory                 = combase.NewProc("RoGetActivationFactory")
	procRoActivateInstance                     = combase.NewProc("RoActivateInstance")
	procWindowsCreateString                    = combase.NewProc("WindowsCreateString")
	procWindowsDeleteString                    = combase.NewProc("WindowsDeleteString")
	shell32                                    = syscall.NewLazyDLL("shell32.dll")
	procSetCurrentProcessExplicitAppUserModelID = shell32.NewProc("SetCurrentProcessExplicitAppUserModelID")
	advapi32                                   = syscall.NewLazyDLL("advapi32.dll")
	procRegCreateKeyExW                        = advapi32.NewProc("RegCreateKeyExW")
	procRegSetValueExW                         = advapi32.NewProc("RegSetValueExW")
	procRegCloseKey                            = advapi32.NewProc("RegCloseKey")
	procRegisterClassExW                       = user32.NewProc("RegisterClassExW")
	procCreateWindowExW                        = user32.NewProc("CreateWindowExW")
	procDestroyWindow                          = user32.NewProc("DestroyWindow")
	procDefWindowProcW                         = user32.NewProc("DefWindowProcW")
	procPostMessageW                           = user32.NewProc("PostMessageW")
	procPostQuitMessage                        = user32.NewProc("PostQuitMessage")
	procTranslateMessage                       = user32.NewProc("TranslateMessage")
	procDispatchMessageW                       = user32.NewProc("DispatchMessageW")
	procGetModuleHandleW                       = kernel32.NewProc("GetModuleHandleW")
)

type windowsGUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	iidIUnknown                   = windowsGUID{0x00000000, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidIAgileObject               = windowsGUID{0x94EA2B94, 0xE9CC, 0x49E0, [8]byte{0xC0, 0xFF, 0xEE, 0x64, 0xCA, 0x8F, 0x5B, 0x90}}
	iidSMTCInterop                = windowsGUID{0xDDB0472D, 0xC911, 0x4A1F, [8]byte{0x86, 0xD9, 0xDC, 0x3D, 0x71, 0xA9, 0x5F, 0x5A}}
	iidSMTC                       = windowsGUID{0x99FA3FF4, 0x1742, 0x42A6, [8]byte{0x90, 0x2E, 0x08, 0x7D, 0x41, 0xF9, 0x65, 0xEC}}
	iidSMTC2                      = windowsGUID{0xEA98D2F6, 0x7F3C, 0x4AF2, [8]byte{0xA5, 0x86, 0x72, 0x88, 0x98, 0x08, 0xEF, 0xB1}}
	iidSMTCTimelineProperties     = windowsGUID{0x5125316A, 0xC3A2, 0x475B, [8]byte{0x85, 0x07, 0x93, 0x53, 0x4D, 0xC8, 0x8F, 0x15}}
	iidSMTCButtonPressedHandler   = windowsGUID{0x0557E996, 0x7B23, 0x5BAE, [8]byte{0xAA, 0x81, 0xEA, 0x0D, 0x67, 0x11, 0x43, 0xA4}}
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type comPtr struct {
	vtbl *[64]uintptr
}

func comCall(obj *comPtr, slot int, args ...uintptr) uintptr {
	callArgs := make([]uintptr, 0, len(args)+1)
	callArgs = append(callArgs, uintptr(unsafe.Pointer(obj)))
	callArgs = append(callArgs, args...)
	hr, _, _ := syscall.SyscallN(obj.vtbl[slot], callArgs...)
	return hr
}

func comRelease(obj *comPtr) {
	if obj != nil {
		comCall(obj, 2)
	}
}

func hrFailed(hr uintptr) bool {
	return int32(hr) < 0
}

func hstringFromString(s string) (uintptr, error) {
	if s == "" {
		return 0, nil
	}
	u16, err := syscall.UTF16FromString(s)
	if err != nil {
		return 0, err
	}
	var hs uintptr
	hr, _, _ := procWindowsCreateString.Call(
		uintptr(unsafe.Pointer(&u16[0])),
		uintptr(len(u16)-1),
		uintptr(unsafe.Pointer(&hs)),
	)
	if hrFailed(hr) {
		return 0, fmt.Errorf("WindowsCreateString failed: 0x%08x", uint32(hr))
	}
	return hs, nil
}

func deleteHString(hs uintptr) {
	if hs != 0 {
		_, _, _ = procWindowsDeleteString.Call(hs)
	}
}

type smtcState struct {
	title       string
	artist      string
	state       string
	positionSec int
	lengthSec   int
}

type smtcButtonHandler struct {
	vtbl    *[4]uintptr
	session *windowsMediaSession
}

type windowsMediaSession struct {
	commands chan<- string

	mu            sync.Mutex
	pending       smtcState
	hasPending    bool
	applied       smtcState
	hasApplied    bool
	lastUpdateErr error
	closed        bool

	hwnd         uintptr
	smtc         *comPtr
	smtc2        *comPtr
	buttonToken  int64
	hasToken     bool
	handler      *smtcButtonHandler
	handlerVtbl  [4]uintptr
	pinner       runtime.Pinner
	initErr      error
	appliedCount atomic.Int32
	appliedCh    chan struct{}
	ready        chan struct{}
	done         chan struct{}
}

var (
	smtcClassOnce      sync.Once
	smtcClassNamePtr   *uint16
	smtcClassErr       error
	smtcWndProcPtr     uintptr
	smtcCallbackOnce   sync.Once
	smtcQICallback     uintptr
	smtcAddRefCallback uintptr
	smtcRelCallback    uintptr
	smtcInvCallback    uintptr

	smtcSessionsMu sync.Mutex
	smtcSessions   = make(map[uintptr]*windowsMediaSession)
)

func initSMTCCallbacks() {
	smtcCallbackOnce.Do(func() {
		smtcWndProcPtr = syscall.NewCallback(smtcWndProc)
		smtcQICallback = syscall.NewCallback(smtcButtonQueryInterface)
		smtcAddRefCallback = syscall.NewCallback(smtcButtonAddRef)
		smtcRelCallback = syscall.NewCallback(smtcButtonRelease)
		smtcInvCallback = syscall.NewCallback(smtcButtonInvoke)
	})
}

func registerSMTCWindowClass(hInstance uintptr) error {
	initSMTCCallbacks()
	smtcClassOnce.Do(func() {
		name, err := syscall.UTF16PtrFromString("ytplayer_smtc_window")
		if err != nil {
			smtcClassErr = err
			return
		}
		smtcClassNamePtr = name
		wc := wndClassExW{
			cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			lpfnWndProc:   smtcWndProcPtr,
			hInstance:     hInstance,
			lpszClassName: smtcClassNamePtr,
		}
		atom, _, callErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		if atom == 0 {
			smtcClassErr = callErr
		}
	})
	return smtcClassErr
}

func smtcWndProc(hwnd, message, wParam, lParam uintptr) uintptr {
	smtcSessionsMu.Lock()
	s := smtcSessions[hwnd]
	smtcSessionsMu.Unlock()

	switch message {
	case wmSMTCUpdate:
		if s != nil {
			s.applyPending()
		}
		return 0
	case wmClose:
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	default:
		ret, _, _ := procDefWindowProcW.Call(hwnd, message, wParam, lParam)
		return ret
	}
}

func smtcButtonQueryInterface(this *smtcButtonHandler, riid *windowsGUID, ppv **smtcButtonHandler) uintptr {
	if ppv == nil {
		return 0x80004003 // E_POINTER
	}
	if riid != nil && (*riid == iidIUnknown || *riid == iidIAgileObject || *riid == iidSMTCButtonPressedHandler) {
		*ppv = this
		return 0 // S_OK
	}
	*ppv = nil
	return 0x80004002 // E_NOINTERFACE
}

func smtcButtonAddRef(_ *smtcButtonHandler) uintptr {
	return 1
}

func smtcButtonRelease(_ *smtcButtonHandler) uintptr {
	return 1
}

func smtcButtonInvoke(this *smtcButtonHandler, _ *comPtr, args *comPtr) uintptr {
	if this == nil || this.session == nil || args == nil {
		return 0
	}
	var button int32
	hr := comCall(args, 6, uintptr(unsafe.Pointer(&button)))
	if hrFailed(hr) {
		return 0
	}
	var cmd string
	switch button {
	case smtcButtonPlay:
		cmd = "__media_play"
	case smtcButtonPause:
		cmd = "pause"
	case smtcButtonStop:
		cmd = "stop"
	case smtcButtonNext:
		cmd = "next"
	case smtcButtonPrevious:
		cmd = "prev"
	default:
		return 0
	}
	select {
	case this.session.commands <- cmd:
	default:
	}
	return 0
}

func startWindowsMediaSession(commands chan<- string) *windowsMediaSession {
	s := &windowsMediaSession{
		commands:  commands,
		appliedCh: make(chan struct{}, 1),
		ready:     make(chan struct{}),
		done:      make(chan struct{}),
	}
	go s.run()
	<-s.ready
	return s
}

func (s *windowsMediaSession) run() {
	defer close(s.done)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	roHR, _, _ := procRoInitialize.Call(roInitSingleThreaded)
	// S_OK (0) or S_FALSE (1) both require RoUninitialize.
	if !hrFailed(roHR) {
		defer procRoUninitialize.Call()
	}

	if err := s.initSMTC(); err != nil {
		s.initErr = err
		close(s.ready)
		return
	}
	close(s.ready)

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	s.cleanupSMTC()
}

func registerAppUserModelID(aumid, displayName string) error {
	subKey, err := syscall.UTF16PtrFromString(`Software\Classes\AppUserModelId\` + aumid)
	if err != nil {
		return err
	}
	var hKey uintptr
	r0, _, _ := procRegCreateKeyExW.Call(
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(subKey)),
		0, 0, 0,
		keySetValue|keyCreateSubKey,
		0,
		uintptr(unsafe.Pointer(&hKey)),
		0,
	)
	var regErr error
	if r0 == 0 && hKey != 0 {
		valName, err1 := syscall.UTF16PtrFromString("DisplayName")
		valData, err2 := syscall.UTF16FromString(displayName)
		if err1 != nil {
			regErr = err1
		} else if err2 != nil {
			regErr = err2
		} else {
			r1, _, _ := procRegSetValueExW.Call(
				hKey,
				uintptr(unsafe.Pointer(valName)),
				0,
				regSZ,
				uintptr(unsafe.Pointer(&valData[0])),
				uintptr(len(valData)*2),
			)
			if r1 != 0 {
				regErr = fmt.Errorf("RegSetValueExW failed: %d", r1)
			}
		}
		_, _, _ = procRegCloseKey.Call(hKey)
	} else if r0 != 0 {
		regErr = fmt.Errorf("RegCreateKeyExW failed: %d", r0)
	}

	aumidPtr, err := syscall.UTF16PtrFromString(aumid)
	if err != nil {
		return err
	}
	hr, _, _ := procSetCurrentProcessExplicitAppUserModelID.Call(uintptr(unsafe.Pointer(aumidPtr)))
	if hrFailed(hr) {
		return fmt.Errorf("SetCurrentProcessExplicitAppUserModelID failed: 0x%08x", uint32(hr))
	}
	return regErr
}

func (s *windowsMediaSession) initSMTC() error {
	_ = registerAppUserModelID(smtcAppUserModelID, smtcAppDisplayName)

	hInstance, _, _ := procGetModuleHandleW.Call(0)
	if err := registerSMTCWindowClass(hInstance); err != nil {
		return err
	}
	titlePtr, err := syscall.UTF16PtrFromString("ytplayer go")
	if err != nil {
		return err
	}
	hwnd, _, callErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(smtcClassNamePtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		0,
		0, 0, 0, 0,
		0, 0, hInstance, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW: %w", callErr)
	}
	s.hwnd = hwnd
	smtcSessionsMu.Lock()
	smtcSessions[hwnd] = s
	smtcSessionsMu.Unlock()

	classHS, err := hstringFromString("Windows.Media.SystemMediaTransportControls")
	if err != nil {
		s.destroyWindowOnly()
		return err
	}
	defer deleteHString(classHS)

	var interop *comPtr
	hr, _, _ := procRoGetActivationFactory.Call(
		classHS,
		uintptr(unsafe.Pointer(&iidSMTCInterop)),
		uintptr(unsafe.Pointer(&interop)),
	)
	if hrFailed(hr) || interop == nil {
		s.destroyWindowOnly()
		return fmt.Errorf("RoGetActivationFactory failed: 0x%08x", uint32(hr))
	}
	defer comRelease(interop)

	var smtc *comPtr
	hr = comCall(interop, 6, hwnd, uintptr(unsafe.Pointer(&iidSMTC)), uintptr(unsafe.Pointer(&smtc)))
	if hrFailed(hr) || smtc == nil {
		s.destroyWindowOnly()
		return fmt.Errorf("GetForWindow failed: 0x%08x", uint32(hr))
	}
	s.smtc = smtc

	var smtc2 *comPtr
	if hr := comCall(smtc, 0, uintptr(unsafe.Pointer(&iidSMTC2)), uintptr(unsafe.Pointer(&smtc2))); !hrFailed(hr) {
		s.smtc2 = smtc2
	}

	for _, slot := range []int{11, 13, 15, 17, 25, 27} {
		if hr := comCall(smtc, slot, 1); hrFailed(hr) {
			s.cleanupSMTC()
			return fmt.Errorf("SMTC enable slot %d failed: 0x%08x", slot, uint32(hr))
		}
	}

	s.handlerVtbl = [4]uintptr{
		smtcQICallback,
		smtcAddRefCallback,
		smtcRelCallback,
		smtcInvCallback,
	}
	s.handler = &smtcButtonHandler{
		vtbl:    &s.handlerVtbl,
		session: s,
	}
	s.pinner.Pin(&s.handlerVtbl)
	s.pinner.Pin(s.handler)

	var token int64
	hr = comCall(smtc, 32, uintptr(unsafe.Pointer(s.handler)), uintptr(unsafe.Pointer(&token)))
	if hrFailed(hr) {
		s.cleanupSMTC()
		return fmt.Errorf("add_ButtonPressed failed: 0x%08x", uint32(hr))
	}
	s.buttonToken = token
	s.hasToken = true
	return nil
}

func (s *windowsMediaSession) destroyWindowOnly() {
	if s.hwnd != 0 {
		smtcSessionsMu.Lock()
		delete(smtcSessions, s.hwnd)
		smtcSessionsMu.Unlock()
		_, _, _ = procDestroyWindow.Call(s.hwnd)
		s.hwnd = 0
	}
}

func (s *windowsMediaSession) cleanupSMTC() {
	if s.smtc != nil {
		if s.hasToken {
			comCall(s.smtc, 33, uintptr(s.buttonToken))
			s.hasToken = false
		}
		var updater *comPtr
		if hr := comCall(s.smtc, 8, uintptr(unsafe.Pointer(&updater))); !hrFailed(hr) && updater != nil {
			comCall(updater, 16) // ClearAll
			comCall(updater, 17) // Update
			comRelease(updater)
		}
		comCall(s.smtc, 7, smtcPlaybackClosed)
		comCall(s.smtc, 11, 0) // put_IsEnabled(false)
		comRelease(s.smtc2)
		s.smtc2 = nil
		comRelease(s.smtc)
		s.smtc = nil
	}
	s.pinner.Unpin()
	s.handler = nil
	if s.hwnd != 0 {
		smtcSessionsMu.Lock()
		delete(smtcSessions, s.hwnd)
		smtcSessionsMu.Unlock()
		s.hwnd = 0
	}
}

func (s *windowsMediaSession) update(title, artist, state string, positionSec, lengthSec int) {
	if s == nil {
		return
	}
	s.mu.Lock()
	if s.closed || s.initErr != nil || s.hwnd == 0 {
		s.mu.Unlock()
		return
	}
	pos, dur := positionSec, lengthSec
	if dur < 0 {
		pos, dur = s.pending.positionSec, s.pending.lengthSec
	} else {
		dur = maxInt(0, dur)
		pos = clamp(pos, 0, dur)
	}
	next := smtcState{title: title, artist: artist, state: state, positionSec: pos, lengthSec: dur}
	if s.hasPending && s.pending == next {
		s.mu.Unlock()
		return
	}
	s.pending = next
	s.hasPending = true
	hwnd := s.hwnd
	s.mu.Unlock()

	_, _, _ = procPostMessageW.Call(hwnd, wmSMTCUpdate, 0, 0)
}

func (s *windowsMediaSession) applyPending() {
	s.mu.Lock()
	target := s.pending
	prev := s.applied
	firstApply := !s.hasApplied
	if s.closed || s.smtc == nil || (!firstApply && target == prev) {
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()

	var err error
	if firstApply || target.title != prev.title || target.artist != prev.artist || target.state != prev.state {
		err = s.writeSMTCMetadata(target)
	}
	if err == nil && s.smtc2 != nil && (firstApply || target.positionSec != prev.positionSec || target.lengthSec != prev.lengthSec || target.title != prev.title || target.state != prev.state) {
		err = s.writeSMTCTimeline(target)
	}

	s.mu.Lock()
	s.lastUpdateErr = err
	if err == nil {
		s.applied = target
		s.hasApplied = true
		s.appliedCount.Add(1)
	}
	s.mu.Unlock()

	select {
	case s.appliedCh <- struct{}{}:
	default:
	}
}

func (s *windowsMediaSession) writeSMTCMetadata(target smtcState) error {
	var updater *comPtr
	hr := comCall(s.smtc, 8, uintptr(unsafe.Pointer(&updater)))
	if hrFailed(hr) || updater == nil {
		return fmt.Errorf("get_DisplayUpdater failed: 0x%08x", uint32(hr))
	}
	defer comRelease(updater)

	if hr := comCall(updater, 7, smtcMediaTypeMusic); hrFailed(hr) {
		return fmt.Errorf("put_Type failed: 0x%08x", uint32(hr))
	}

	var musicProps *comPtr
	hr = comCall(updater, 12, uintptr(unsafe.Pointer(&musicProps)))
	if hrFailed(hr) || musicProps == nil {
		return fmt.Errorf("get_MusicProperties failed: 0x%08x", uint32(hr))
	}
	defer comRelease(musicProps)

	titleHS, err := hstringFromString(target.title)
	if err != nil {
		return err
	}
	defer deleteHString(titleHS)
	if hr := comCall(musicProps, 7, titleHS); hrFailed(hr) {
		return fmt.Errorf("put_Title failed: 0x%08x", uint32(hr))
	}

	artistHS, err := hstringFromString(target.artist)
	if err != nil {
		return err
	}
	defer deleteHString(artistHS)
	if hr := comCall(musicProps, 11, artistHS); hrFailed(hr) {
		return fmt.Errorf("put_Artist failed: 0x%08x", uint32(hr))
	}

	if hr := comCall(updater, 17); hrFailed(hr) {
		return fmt.Errorf("updater.Update failed: 0x%08x", uint32(hr))
	}

	status := smtcPlaybackStopped
	switch target.state {
	case "playing":
		status = smtcPlaybackPlaying
	case "paused":
		status = smtcPlaybackPaused
	}
	if hr := comCall(s.smtc, 7, uintptr(status)); hrFailed(hr) {
		return fmt.Errorf("put_PlaybackStatus failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (s *windowsMediaSession) writeSMTCTimeline(target smtcState) error {
	classHS, err := hstringFromString("Windows.Media.SystemMediaTransportControlsTimelineProperties")
	if err != nil {
		return err
	}
	defer deleteHString(classHS)

	var inst *comPtr
	hr, _, _ := procRoActivateInstance.Call(classHS, uintptr(unsafe.Pointer(&inst)))
	if hrFailed(hr) || inst == nil {
		return fmt.Errorf("RoActivateInstance timeline failed: 0x%08x", uint32(hr))
	}
	defer comRelease(inst)

	var props *comPtr
	hr = comCall(inst, 0, uintptr(unsafe.Pointer(&iidSMTCTimelineProperties)), uintptr(unsafe.Pointer(&props)))
	if hrFailed(hr) || props == nil {
		return fmt.Errorf("QueryInterface timeline failed: 0x%08x", uint32(hr))
	}
	defer comRelease(props)

	endTicks := int64(maxInt(0, target.lengthSec)) * ticksPerSecond
	posTicks := int64(clamp(target.positionSec, 0, maxInt(0, target.lengthSec))) * ticksPerSecond

	for _, call := range []struct {
		slot int
		val  int64
	}{
		{7, 0},
		{9, endTicks},
		{11, 0},
		{13, endTicks},
		{15, posTicks},
	} {
		if hr := comCall(props, call.slot, uintptr(call.val)); hrFailed(hr) {
			return fmt.Errorf("timeline slot %d failed: 0x%08x", call.slot, uint32(hr))
		}
	}

	if hr := comCall(s.smtc2, 12, uintptr(unsafe.Pointer(props))); hrFailed(hr) {
		return fmt.Errorf("UpdateTimelineProperties failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (s *windowsMediaSession) close() {
	if s == nil {
		return
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	hwnd := s.hwnd
	s.mu.Unlock()

	if hwnd != 0 {
		_, _, _ = procPostMessageW.Call(hwnd, wmClose, 0, 0)
	}
	select {
	case <-s.done:
	case <-time.After(1 * time.Second):
	}
}
