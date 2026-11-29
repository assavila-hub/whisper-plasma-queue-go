package ipc

import (
	"bufio"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func socketPath() string {
	return filepath.Join(os.TempDir(), "whisper_plasma_queue_go.sock")
}

// SendToRunningInstance forwards paths to an already-running Whisper AI - GO window.
func SendToRunningInstance(paths []string) bool {
	conn, err := net.DialTimeout("unix", socketPath(), 350*time.Millisecond)
	if err != nil {
		return false
	}
	defer conn.Close()
	_, _ = conn.Write([]byte(strings.Join(paths, "\n") + "\n"))
	return true
}

// StartServer listens for incoming file paths from secondary launches.
func StartServer(onPaths func([]string)) net.Listener {
	sock := socketPath()
	_ = os.Remove(sock)
	ln, err := net.Listen("unix", sock)
	if err != nil {
		return nil
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				var paths []string
				sc := bufio.NewScanner(c)
				for sc.Scan() {
					line := strings.TrimSpace(sc.Text())
					if line != "" {
						paths = append(paths, line)
					}
				}
				if onPaths != nil {
					onPaths(paths)
				}
			}(conn)
		}
	}()
	return ln
}
