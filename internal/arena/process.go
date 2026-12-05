package arena

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Process is a player run as a program. Its stdin is written by a
// goroutine, so a player that doesn't read can't block the game, and its
// stdout is read line by line into a queue: lines it prints early or in
// excess are kept for the next turn, as on CodinGame.
type Process struct {
	cmd    *exec.Cmd
	input  chan []string
	lines  chan string
	stderr *prefixWriter

	stopOnce sync.Once
	done     chan struct{}
}

// StartProcess starts a player from a command line, split on white space
// and run without a shell (like Java's Runtime.exec). A player that can't
// be started is reported on stderr and behaves as one that stopped at
// once: it loses its first turn.
func StartProcess(command string, stderr io.Writer) *Process {
	p := &Process{
		input: make(chan []string, 1024),
		lines: make(chan string, 1024),
		done:  make(chan struct{}),
	}
	pw, ok := stderr.(*prefixWriter)
	if !ok {
		pw = &prefixWriter{w: stderr}
	}
	p.stderr = pw

	fields := strings.Fields(command)
	if len(fields) == 0 {
		fmt.Fprintln(pw, "empty player command")
		close(p.lines)
		return p
	}
	p.cmd = exec.Command(fields[0], fields[1:]...)
	p.cmd.Stderr = pw
	p.cmd.WaitDelay = time.Second // don't wait on children holding stderr open
	stdin, err1 := p.cmd.StdinPipe()
	stdout, err2 := p.cmd.StdoutPipe()
	if err1 != nil || err2 != nil {
		fmt.Fprintln(pw, "cannot start:", err1, err2)
		close(p.lines)
		p.cmd = nil
		return p
	}
	if err := p.cmd.Start(); err != nil {
		fmt.Fprintln(pw, "cannot start:", err)
		close(p.lines)
		p.cmd = nil
		return p
	}

	go func() { // writer
		defer stdin.Close()
		for {
			select {
			case lines := <-p.input:
				if _, err := io.WriteString(stdin, strings.Join(lines, "\n")+"\n"); err != nil {
					return
				}
			case <-p.done:
				return
			}
		}
	}()
	go func() { // reader
		defer close(p.lines)
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 1<<20), 1<<26)
		for sc.Scan() {
			select {
			case p.lines <- strings.TrimSuffix(sc.Text(), "\r"):
			case <-p.done:
				return
			}
		}
	}()
	return p
}

// Send queues input lines for the player.
func (p *Process) Send(lines []string) {
	if p.cmd == nil {
		return
	}
	select {
	case p.input <- lines:
	case <-p.done:
	}
}

// Receive waits up to timeout for n lines.
func (p *Process) Receive(n int, timeout time.Duration) ([]string, bool) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	out := make([]string, 0, n)
	for len(out) < n {
		select {
		case l, ok := <-p.lines:
			if !ok {
				return nil, false
			}
			out = append(out, l)
		case <-timer.C:
			return nil, false
		}
	}
	return out, true
}

// Stop kills the player and waits for it.
func (p *Process) Stop() {
	p.stopOnce.Do(func() {
		close(p.done)
		if p.cmd != nil {
			_ = p.cmd.Process.Kill()
			_ = p.cmd.Wait()
		}
		p.stderr.Flush()
	})
}
