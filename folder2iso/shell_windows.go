//go:build windows

package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var createMutex = consoleDLL.NewProc("CreateMutexW")
var waitForSingleObject = consoleDLL.NewProc("WaitForSingleObject")
var releaseMutex = consoleDLL.NewProc("ReleaseMutex")

const queueExt = ".sel"

// coalesce queues selected and lets one process (the leader) convert everything queued.
// Explorer starts one process per selected folder; each writes its folder to a queue file,
// then tries to take a named mutex. The owner waits until the queue stops growing, converts
// the folders, and repeats until the queue is empty. Every other process exits at once.
// A queue file is always written before the mutex is tried, and the leader checks the queue
// again after releasing the mutex, so no folder can be left behind between the two steps.
func coalesce(selected string, run func([]string) int) (code int, leader bool) {
	dir := filepath.Join(os.TempDir(), "folder2iso-shell")
	if err := enqueue(dir, selected); err != nil {
		return run([]string{selected}), true
	}
	runtime.LockOSThread() // a mutex is owned by an OS thread; release it from the same one
	defer runtime.UnlockOSThread()
	name, _ := syscall.UTF16PtrFromString(`Local\Folder2IsoShellSelection`)
	h, _, _ := createMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return run(claim(dir)), true
	}
	defer syscall.CloseHandle(syscall.Handle(h))
	for {
		// WAIT_OBJECT_0 or WAIT_ABANDONED (a previous leader died) both mean we own it.
		if r, _, _ := waitForSingleObject.Call(h, 0); r != 0 && r != 0x80 {
			return code, leader
		}
		leader = true
		for {
			folders := settle(dir)
			if len(folders) == 0 {
				break
			}
			if c := run(folders); c != 0 {
				code = c
			}
		}
		releaseMutex.Call(h)
		if len(queued(dir)) == 0 {
			return code, leader
		}
	}
}

func enqueue(dir, folder string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "*.tmp")
	if err != nil {
		return err
	}
	_, err = f.WriteString(folder)
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(f.Name(), strings.TrimSuffix(f.Name(), ".tmp")+queueExt) // complete files only
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}

func queued(dir string) []string {
	m, _ := filepath.Glob(filepath.Join(dir, "*"+queueExt))
	return m
}

// settle waits until no more processes of the same click are adding folders, then claims them.
func settle(dir string) []string {
	n := -1
	for {
		time.Sleep(400 * time.Millisecond)
		if c := len(queued(dir)); c != n {
			n = c
			continue
		}
		return claim(dir)
	}
}

func claim(dir string) []string {
	seen := map[string]bool{}
	var folders []string
	for _, q := range queued(dir) {
		b, err := os.ReadFile(q)
		if err != nil || os.Remove(q) != nil {
			continue // another leader claimed it
		}
		key := strings.ToLower(filepath.Clean(string(b)))
		if !seen[key] {
			seen[key] = true
			folders = append(folders, string(b))
		}
	}
	sort.Strings(folders)
	return folders
}

//go:embed folder2iso.ico
var shellIcon []byte

var advapi = syscall.NewLazyDLL("advapi32.dll")
var regCreateKey = advapi.NewProc("RegCreateKeyExW")
var regSetValue = advapi.NewProc("RegSetValueExW")
var regDeleteTree = advapi.NewProc("RegDeleteTreeW")
var sendMessageTimeout = syscall.NewLazyDLL("user32.dll").NewProc("SendMessageTimeoutW")

// Per-user (HKCU) keys: no administrator rights needed.
const shellClasses = `Software\Classes`
const shellEnv = `Environment`

// registerShell adds the two context-menu entries for this executable, for the current user.
// The icon is embedded in the executable and written to %LOCALAPPDATA%\Folder2Iso, so a bare
// exe from the zip needs no other files. Explorer picks the entries up immediately.
// The exe's folder is also added to the user PATH.
func registerShell(classes, env string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	base, err := os.UserCacheDir() // %LOCALAPPDATA% on Windows
	if err != nil {
		return "", err
	}
	icon := filepath.Join(base, "Folder2Iso", "folder2iso.ico")
	if err := os.MkdirAll(filepath.Dir(icon), 0700); err != nil {
		return "", err
	}
	if err := os.WriteFile(icon, shellIcon, 0600); err != nil {
		return "", err
	}
	for _, k := range []struct{ key, label, args string }{
		{`Directory\shell\Folder2Iso`, "Convert to ISO", `shell --selected "%1"`},
		{`Directory\Background\shell\Folder2Iso`, "Convert all subfolders to ISO", `shell --source "%V"`},
	} {
		key := classes + `\` + k.key
		values := [][3]string{{key, "", k.label}, {key, "Icon", icon}, {key + `\command`, "", `"` + exe + `" ` + k.args}}
		if strings.Contains(k.key, `Directory\shell`) {
			values = append(values, [3]string{key, "MultiSelectModel", "Player"}) // allow more than 15 selected folders
		}
		for _, v := range values {
			if err := regSet(v[0], v[1], v[2], syscall.REG_SZ); err != nil {
				return "", fmt.Errorf("registry %s: %w", v[0], err)
			}
		}
	}
	return exe, updateUserPath(env, filepath.Dir(exe), true)
}

func unregisterShell(classes, env string) error {
	for _, k := range []string{`Directory\shell\Folder2Iso`, `Directory\Background\shell\Folder2Iso`} {
		if err := regDeleteKey(classes + `\` + k); err != nil {
			return fmt.Errorf("registry %s: %w", k, err)
		}
	}
	base, err := os.UserCacheDir()
	if err == nil {
		os.RemoveAll(filepath.Join(base, "Folder2Iso"))
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return updateUserPath(env, filepath.Dir(exe), false)
}

// updateUserPath adds or removes dir in the user PATH. The raw value is kept, so entries such as
// %USERPROFILE%\bin stay unexpanded, and it is written back as REG_EXPAND_SZ like Windows does.
func updateUserPath(env, dir string, add bool) error {
	old, err := regGet(env, "Path")
	if err != nil {
		return fmt.Errorf("reading user PATH: %w", err)
	}
	if updated := editPath(old, dir, add); updated != old {
		if err := regSet(env, "Path", updated, syscall.REG_EXPAND_SZ); err != nil {
			return fmt.Errorf("writing user PATH: %w", err)
		}
		env16, _ := syscall.UTF16PtrFromString("Environment")
		var result uintptr // tell Explorer and new terminals that PATH changed
		sendMessageTimeout.Call(0xffff, 0x1a, 0, uintptr(unsafe.Pointer(env16)), 2, 5000, uintptr(unsafe.Pointer(&result)))
	}
	return nil
}

// regGet reads a string value from HKCU without expanding it; a missing key or value reads as "".
func regGet(key, name string) (string, error) {
	k16, _ := syscall.UTF16PtrFromString(key)
	var h syscall.Handle
	if err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, k16, 0, syscall.KEY_QUERY_VALUE, &h); err != nil {
		if err == syscall.ERROR_FILE_NOT_FOUND {
			return "", nil
		}
		return "", err
	}
	defer syscall.RegCloseKey(h)
	n16, _ := syscall.UTF16PtrFromString(name)
	var size uint32
	if err := syscall.RegQueryValueEx(h, n16, nil, nil, nil, &size); err != nil {
		if err == syscall.ERROR_FILE_NOT_FOUND {
			return "", nil
		}
		return "", err
	}
	buf := make([]uint16, size/2+1)
	size = uint32(len(buf) * 2)
	if err := syscall.RegQueryValueEx(h, n16, nil, nil, (*byte)(unsafe.Pointer(&buf[0])), &size); err != nil {
		return "", err
	}
	return syscall.UTF16ToString(buf), nil
}

func regSet(key, name, value string, kind uint32) error {
	k16, _ := syscall.UTF16PtrFromString(key)
	var h syscall.Handle
	if r, _, _ := regCreateKey.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(k16)), 0, 0, 0, syscall.KEY_SET_VALUE|syscall.KEY_CREATE_SUB_KEY, 0, uintptr(unsafe.Pointer(&h)), 0); r != 0 {
		return syscall.Errno(r)
	}
	defer syscall.RegCloseKey(h)
	n16, _ := syscall.UTF16PtrFromString(name)
	v16, _ := syscall.UTF16FromString(value)
	if r, _, _ := regSetValue.Call(uintptr(h), uintptr(unsafe.Pointer(n16)), 0, uintptr(kind), uintptr(unsafe.Pointer(&v16[0])), uintptr(len(v16)*2)); r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

func regDeleteKey(key string) error {
	k16, _ := syscall.UTF16PtrFromString(key)
	if r, _, _ := regDeleteTree.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(k16))); r != 0 && syscall.Errno(r) != syscall.ERROR_FILE_NOT_FOUND {
		return syscall.Errno(r)
	}
	return nil
}
