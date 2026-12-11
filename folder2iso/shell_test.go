package main

import (
	"bytes"
	"context"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

func TestEscapeGlobMatchesOnlyItself(t *testing.T) {
	for _, n := range []string{"plain", "a*b", "q?", "[x]", `back\slash`, "a**b"} {
		if ok, err := path.Match(escapeGlob(n), n); !ok || err != nil {
			t.Fatalf("%q does not match itself: %v", n, err)
		}
	}
	if ok, _ := path.Match(escapeGlob("a*"), "abc"); ok {
		t.Fatal("escaped * still a wildcard")
	}
}

func TestConvertSelectedOnlySelectedFolders(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"Keep[1]", "Keep1", "Other"} {
		put(t, filepath.Join(dir, n, "f"), []byte("x"))
	}
	var out bytes.Buffer
	sel := []string{filepath.Join(dir, "Keep[1]"), filepath.Join(dir, "Other")}
	if code := convertSelected(context.Background(), sel, &out); code != 0 {
		t.Fatal(out.String())
	}
	for n, want := range map[string]bool{"Keep[1].iso": true, "Other.iso": true, "Keep1.iso": false} {
		if _, err := os.Stat(filepath.Join(dir, n)); (err == nil) != want {
			t.Fatalf("%s exists=%v: %s", n, err == nil, out.String())
		}
	}
}

func TestShellSourceAndAutoJobs(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "A", "f"), []byte("x"))
	put(t, filepath.Join(dir, "B", "f"), []byte("y"))
	var out bytes.Buffer
	if code := runAt(context.Background(), []string{"shell", "--source", dir}, &out, dir); code != 0 || !strings.Contains(out.String(), "2 created") {
		t.Fatal(out.String())
	}
	if code, o := cli(t, dir, "shell"); code != 2 {
		t.Fatal(o)
	}
}

func TestEditPath(t *testing.T) {
	for _, c := range []struct {
		old, dir string
		add      bool
		want     string
	}{
		{"", `C:\T`, true, `C:\T`},
		{`A;;B;`, `C:\T`, true, `A;B;C:\T`},
		{`A;c:\t\;B`, `C:\T`, true, `A;B;C:\T`},
		{`A;C:\T;B`, `c:\t\`, false, `A;B`},
		{`A;B`, `C:\T`, false, `A;B`},
	} {
		if got := editPath(c.old, c.dir, c.add); got != c.want {
			t.Errorf("editPath(%q, %q, %v) = %q, want %q", c.old, c.dir, c.add, got, c.want)
		}
	}
}
