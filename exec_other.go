//go:build !unix

package main

import (
	"os"
	"os/exec"

	"github.com/shiftgeist/oc-logline/internal/logline"
)

func handover(sess logline.Session) error {
	cmd := exec.Command("opencode", "--session", sess.ID)
	if sess.Directory != "" {
		if info, statErr := os.Stat(sess.Directory); statErr == nil && info.IsDir() {
			cmd.Dir = sess.Directory
		}
	}
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
