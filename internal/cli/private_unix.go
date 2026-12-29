// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package cli

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func private(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode().Perm()&0o077 != 0 || (!info.IsDir() && !info.Mode().IsRegular()) {
		return errors.New("use private files (0600) and directories (0700)")
	}
	return nil
}
func secure(path string) error { return private(path) }

func lock(f *os.File) error {
	return unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
}
