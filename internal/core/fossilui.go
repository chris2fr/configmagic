package core

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"sync"
	"time"
)

// Fossil's own web interface (timeline, wiki, tickets, forum, file browser)
// is served by `fossil ui`, one process per group, on 127.0.0.1 only. It
// stays up, and is reused, until StopFossilUIs is called at exit.
type fossilUI struct {
	cmd  *exec.Cmd
	port int
	done chan struct{}
}

var (
	uiMu sync.Mutex
	uis  = map[string]*fossilUI{} // by checkout folder
)

// StartFossilUI starts (or reuses) Fossil's web interface for the checkout in
// dir and returns its address. It does not open a browser.
func StartFossilUI(dir string) (string, error) {
	uiMu.Lock()
	defer uiMu.Unlock()
	if u, ok := uis[dir]; ok {
		select {
		case <-u.done: // it exited; start again below
			delete(uis, dir)
		default:
			return fmt.Sprintf("http://127.0.0.1:%d/", u.port), nil
		}
	}
	bin, env, err := fossilCommand(dir, nil)
	if err != nil {
		return "", err
	}
	port, err := localFreePort()
	if err != nil {
		return "", err
	}
	cmd := exec.Command(bin, "ui", "--nobrowser", "--port", fmt.Sprint(port))
	hideWindow(cmd)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = append(withFossilUser(os.Environ()), env...)
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	u := &fossilUI{cmd: cmd, port: port, done: make(chan struct{})}
	go func() { _ = cmd.Wait(); close(u.done) }()
	if err := waitListening(port, u.done); err != nil {
		_ = cmd.Process.Kill()
		return "", err
	}
	uis[dir] = u
	return fmt.Sprintf("http://127.0.0.1:%d/", port), nil
}

// StopFossilUIs stops every Fossil web interface this program started.
func StopFossilUIs() {
	uiMu.Lock()
	defer uiMu.Unlock()
	for d, u := range uis {
		_ = u.cmd.Process.Kill()
		delete(uis, d)
	}
}

func localFreePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

func waitListening(port int, exited <-chan struct{}) error {
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-exited:
			return errors.New("Fossil's web interface stopped right after starting")
		default:
		}
		if c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 200*time.Millisecond); err == nil {
			c.Close()
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("Fossil's web interface did not start in time")
}
