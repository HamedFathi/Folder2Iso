package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// shellCommand serves the Explorer context-menu entries the Windows installer registers.
// --source DIR converts every subfolder of DIR (right-click on a folder's background);
// --selected DIR converts DIR together with the other folders selected in the same click:
// Explorer starts one process per selected folder, and coalesce merges them into one run.
// --register / --unregister add or remove those entries for the current user (Windows).
// Folders are converted in parallel (--jobs 0). The console closes on success and waits
// for Enter after a failure so the error stays readable.
func shellCommand(ctx context.Context, args []string, out io.Writer) int {
	fs := flag.NewFlagSet("shell", flag.ContinueOnError)
	fs.SetOutput(out)
	source := fs.String("source", "", "convert every subfolder of this folder")
	selected := fs.String("selected", "", "convert this folder, merged with the rest of the Explorer selection")
	register := fs.Bool("register", false, "Windows: add the right-click entries and this exe's folder to PATH (current user)")
	unregister := fs.Bool("unregister", false, "Windows: remove the right-click entries and the PATH entry")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	set := 0
	for _, b := range []bool{*source != "", *selected != "", *register, *unregister} {
		if b {
			set++
		}
	}
	if fs.NArg() != 0 || set != 1 {
		return usageError(out, "shell needs exactly one of --register, --unregister, --source DIR or --selected DIR")
	}
	if *register {
		exe, err := registerShell(shellClasses, shellEnv)
		if err != nil {
			fmt.Fprintln(out, "ERROR:", err)
			return 1
		}
		fmt.Fprintf(out, "Right-click entries added for %s\nRight-click folders: Convert to ISO | inside a folder: Convert all subfolders to ISO\nAdded %s to your PATH; open a new terminal to use folder2iso.\nIf you move the exe, run this again. Remove with: folder2iso shell --unregister\n", exe, filepath.Dir(exe))
		return 0
	}
	if *unregister {
		if err := unregisterShell(shellClasses, shellEnv); err != nil {
			fmt.Fprintln(out, "ERROR:", err)
			return 1
		}
		fmt.Fprintln(out, "Right-click entries and PATH entry removed.")
		return 0
	}
	var code int
	if *source != "" {
		code = runAt(ctx, []string{"batch", "--source", *source, "--jobs", "0"}, out, *source)
	} else {
		var leader bool
		code, leader = coalesce(*selected, func(folders []string) int { return convertSelected(ctx, folders, out) })
		if !leader {
			return 0 // another process of the same click converts this folder
		}
	}
	if code != 0 {
		fmt.Fprint(out, "\nPress Enter to close...")
		fmt.Fscanln(os.Stdin)
	}
	return code
}

// convertSelected runs one parallel batch per parent folder, limited to exactly the selected names.
func convertSelected(ctx context.Context, folders []string, out io.Writer) int {
	byParent := map[string][]string{}
	for _, f := range folders {
		f = filepath.Clean(f)
		byParent[filepath.Dir(f)] = append(byParent[filepath.Dir(f)], filepath.Base(f))
	}
	parents := make([]string, 0, len(byParent))
	for p := range byParent {
		parents = append(parents, p)
	}
	sort.Strings(parents)
	code := 0
	for _, p := range parents {
		if ctx.Err() != nil {
			return 130
		}
		args := []string{"batch", "--source", p, "--jobs", "0"}
		for _, n := range byParent[p] {
			args = append(args, "--include-folder", escapeGlob(n))
		}
		if c := runAt(ctx, args, out, p); c != 0 {
			code = c
		}
	}
	return code
}

// editPath adds dir to (or removes it from) a ;-separated PATH value, comparing case-insensitively
// and ignoring a trailing slash; empty entries are dropped and other entries keep their order.
func editPath(old, dir string, add bool) string {
	norm := func(p string) string { return strings.ToLower(strings.TrimRight(p, `\/`)) }
	var parts []string
	for _, p := range strings.Split(old, ";") {
		if p != "" && norm(p) != norm(dir) {
			parts = append(parts, p)
		}
	}
	if add {
		parts = append(parts, dir)
	}
	return strings.Join(parts, ";")
}

// escapeGlob makes a folder name match only itself under path.Match, which --include-folder uses.
func escapeGlob(n string) string {
	var b strings.Builder
	for _, r := range n {
		if strings.ContainsRune(`\*?[`, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}
