//go:build unix

package window

import (
	"os/exec"
	"syscall"
)

func ownGroup(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func terminate(c *exec.Cmd) {
	_ = c.Process.Signal(syscall.SIGTERM)
}
