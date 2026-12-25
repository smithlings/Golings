// Command try is the last step of setup: it checks that a program here can be
// asked to stop, which is what the last exercise is about.
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"
)

const child = "GOLINGS_TRY_CHILD"

func main() {
	if os.Getenv(child) != "" {
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
		defer stop()
		fmt.Println("ready")
		select {
		case <-ctx.Done():
		case <-time.After(20 * time.Second):
			os.Exit(1)
		}
		return
	}
	if runtime.GOOS == "windows" {
		fmt.Println("Go works. Windows cannot send SIGTERM, and the exercises do without it.")
		return
	}
	if err := try(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Go works, and a program that gets SIGTERM can end in its own way.")
}

func try() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(self)
	cmd.Env = append(os.Environ(), child+"=1")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	if _, err := out.Read(make([]byte, 1)); err != nil {
		return err
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		return err
	}
	return cmd.Wait()
}
