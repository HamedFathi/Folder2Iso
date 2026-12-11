//go:build !windows

package main

import "errors"

const shellClasses, shellEnv = "", ""

func registerShell(string, string) (string, error) {
	return "", errors.New("right-click entries are Windows-only")
}
func unregisterShell(string, string) error { return errors.New("right-click entries are Windows-only") }

// coalesce only merges Explorer selections on Windows; elsewhere each call converts its own folder.
func coalesce(selected string, run func([]string) int) (int, bool) {
	return run([]string{selected}), true
}
