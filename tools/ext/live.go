package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

// readyWithin is how long a started tool has to answer its handshake, as
// the app gives it (manifest §5).
const readyWithin = 15 * time.Second

// checkLive builds the extension's program (cmd/<id>), starts it on
// loopback with a fresh key, runs smidja extension check against the folder
// and the address, and stops it.
func (r repo) checkLive(smidja string, e extension) error {
	tmp, err := os.MkdirTemp("", "ext-check-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	exe := filepath.Join(tmp, e.ID)
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	if err := command(e.Dir, "go", "build", "-o", exe, "./cmd/"+e.ID); err != nil {
		return fmt.Errorf("go build: %w", err)
	}
	address, key, stop, err := start(exe, e.Dir)
	if err != nil {
		return err
	}
	defer stop()
	return command(r.root, smidja, "extension", "check", e.Dir, "--address", address, "--key", key)
}

// start runs the program on a free loopback port with a fresh key and
// waits for its handshake; stop ends it.
func start(exe, dir string) (address, key string, stop func(), err error) {
	port, err := freePort()
	if err != nil {
		return "", "", nil, err
	}
	key = randomKey()
	cmd := exec.Command(exe)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "SMIDJA_PORT="+strconv.Itoa(port), "SMIDJA_KEY="+key, "SMIDJA_HOST=127.0.0.1")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return "", "", nil, err
	}
	stop = func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
	address = "http://127.0.0.1:" + strconv.Itoa(port)
	if err := waitReady(address, key); err != nil {
		stop()
		return "", "", nil, err
	}
	return address, key, stop, nil
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = l.Close() }()
	return l.Addr().(*net.TCPAddr).Port, nil
}

func randomKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// waitReady waits until GET /extension answers 200.
func waitReady(address, key string) error {
	client := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(readyWithin)
	for time.Now().Before(deadline) {
		req, _ := http.NewRequest(http.MethodGet, address+"/extension", nil)
		req.Header.Set("X-Smidja-Key", key)
		if res, err := client.Do(req); err == nil {
			_ = res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("%s did not answer its handshake within %s", address, readyWithin)
}
