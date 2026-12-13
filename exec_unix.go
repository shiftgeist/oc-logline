//go:build unix

package main

import (
	"os"
	"os/exec"
	"syscall"

	"github.com/shiftgeist/oc-logline/internal/logline"
)

func handover(sess logline.Session) error {
	bin, err := exec.LookPath("opencode")
	if err != nil {
		return err
	}
	if sess.Directory != "" {
		if info, statErr := os.Stat(sess.Directory); statErr == nil && info.IsDir() {
			_ = os.Chdir(sess.Directory)
		}
	}
	return syscall.Exec(bin, []string{"opencode", "--session", sess.ID}, os.Environ())
}
