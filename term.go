package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type terminalSession struct {
	savedTTY string
}

func beginTerminalSession() *terminalSession {
	ts := &terminalSession{
		savedTTY: ttyState(),
	}
	ts.setTTY("-echo", "-icanon", "min", "1")
	fmt.Print(altScreenOn, hideCursor)
	return ts
}

func (ts *terminalSession) restore() {
	if ts == nil {
		return
	}
	fmt.Print(showCursor, altScreenOff)
	if ts.savedTTY != "" {
		ts.setTTY(ts.savedTTY)
	} else {
		ts.setTTY("echo", "icanon")
	}
}

func (ts *terminalSession) setTTY(args ...string) {
	cmd := exec.Command("stty", args...)
	cmd.Stdin = os.Stdin
	_ = cmd.Run()
}

func termSize() (rows, cols int) {
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		return 0, 0
	}
	_, _ = fmt.Sscanf(string(out), "%d %d", &rows, &cols)
	return rows, cols
}

func ttyState() string {
	cmd := exec.Command("stty", "-g")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func readKeys(out chan<- string) {
	buf := make([]byte, 8)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			return
		}
		b := buf[:n]
		var k string
		switch {
		case n >= 3 && b[0] == 27 && b[1] == '[':
			switch b[2] {
			case 'A':
				k = "up"
			case 'B':
				k = "down"
			case 'H':
				k = "home"
			case 'F':
				k = "end"
			case '5':
				k = "pgup"
			case '6':
				k = "pgdn"
			}
		case b[0] == 'k':
			k = "up"
		case b[0] == 'j':
			k = "down"
		case b[0] == ' ':
			k = "pgdn"
		case b[0] == 'b':
			k = "pgup"
		case b[0] == 'g':
			k = "home"
		case b[0] == 'G':
			k = "end"
		case b[0] == 'c':
			k = "cat"
		case b[0] == 'q':
			k = "q"
		}
		if k != "" {
			select {
			case out <- k:
			default:
			}
		}
	}
}