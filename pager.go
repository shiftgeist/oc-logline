package main

import (
	"bufio"
	"errors"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
)

func writePaged(usePager bool, writeFn func(w io.Writer) error) error {
	if !usePager {
		bw := bufio.NewWriterSize(os.Stdout, 32*1024)
		err := writeFn(bw)
		if err == nil {
			err = bw.Flush()
		}
		if isBrokenPipe(err) {
			return nil
		}
		return err
	}

	pager := strings.TrimSpace(os.Getenv("PAGER"))
	if pager == "" {
		pager = "less"
	}
	if pager == "cat" {
		return writePaged(false, writeFn)
	}

	fields := strings.Fields(pager)
	if len(fields) == 0 {
		return writePaged(false, writeFn)
	}
	if _, err := exec.LookPath(fields[0]); err != nil {
		return writePaged(false, writeFn)
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command(fields[0], fields[1:]...)
	} else {
		cmd = exec.Command("sh", "-c", pager)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if os.Getenv("LESS") == "" {
		cmd.Env = append(os.Environ(), "LESS=FRX")
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return writePaged(false, writeFn)
	}
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		return writePaged(false, writeFn)
	}

	bw := bufio.NewWriterSize(stdin, 32*1024)
	writeErr := writeFn(bw)
	if writeErr == nil {
		writeErr = bw.Flush()
	}
	_ = stdin.Close()
	waitErr := cmd.Wait()

	if isBrokenPipe(writeErr) {
		return waitErr
	}
	if writeErr != nil {
		return writeErr
	}
	return waitErr
}

func isBrokenPipe(err error) bool {
	return errors.Is(err, syscall.EPIPE) || errors.Is(err, io.ErrClosedPipe)
}
