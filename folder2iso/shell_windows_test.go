//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mustGet(t *testing.T, key, name string) string {
	t.Helper()
	v, err := regGet(key, name)
	if err != nil || v == "" {
		t.Fatalf("%s %q = %q: %v", key, name, v, err)
	}
	return v
}

// Uses scratch keys instead of Software\Classes and Environment so the real menu and PATH are untouched.
func TestRegisterShellWritesEntriesAndPath(t *testing.T) {
	const root = `Software\Folder2IsoTest`
	classes, env := root+`\Classes`, root+`\Environment`
	defer regDeleteKey(root)
	if err := regSet(env, "Path", `%USERPROFILE%\bin;C:\Other`, 2); err != nil {
		t.Fatal(err)
	}
	exe, err := registerShell(classes, env)
	if err != nil {
		t.Fatal(err)
	}
	if cmd := mustGet(t, classes+`\Directory\shell\Folder2Iso\command`, ""); cmd != `"`+exe+`" shell --selected "%1"` {
		t.Fatal(cmd)
	}
	if got := mustGet(t, classes+`\Directory\Background\shell\Folder2Iso\command`, ""); !strings.HasSuffix(got, `" shell --source "%V"`) {
		t.Fatal(got)
	}
	if got := mustGet(t, classes+`\Directory\shell\Folder2Iso`, "MultiSelectModel"); got != "Player" {
		t.Fatal(got)
	}
	icon := mustGet(t, classes+`\Directory\Background\shell\Folder2Iso`, "Icon")
	if b, err := os.ReadFile(icon); err != nil || len(b) != len(shellIcon) {
		t.Fatalf("icon %s: %v", icon, err)
	}
	want := `%USERPROFILE%\bin;C:\Other;` + filepath.Dir(exe)
	if got := mustGet(t, env, "Path"); got != want {
		t.Fatalf("PATH %q, want %q", got, want)
	}
	if _, err := registerShell(classes, env); err != nil { // registering twice adds no duplicate
		t.Fatal(err)
	}
	if got := mustGet(t, env, "Path"); got != want {
		t.Fatalf("PATH after re-register %q", got)
	}
	if err := updateUserPath(env, filepath.Dir(exe), false); err != nil {
		t.Fatal(err)
	}
	if got := mustGet(t, env, "Path"); got != `%USERPROFILE%\bin;C:\Other` {
		t.Fatalf("PATH after removal %q", got)
	}
	if err := regDeleteKey(root); err != nil {
		t.Fatal(err)
	}
	if err := regDeleteKey(root); err != nil { // already gone is fine
		t.Fatal(err)
	}
}
