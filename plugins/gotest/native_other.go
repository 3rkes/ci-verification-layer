//go:build !unix

package main

import (
	"os"
	"os/exec"
)

func openIDMap(path string) (*os.File, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, os.ErrInvalid
	}
	return os.Open(path)
}

func nativeExitCode(exit *exec.ExitError) int { return exit.ExitCode() }
