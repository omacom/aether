package ipc

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
)

type dispatchFunc func(Request) Response

func (f dispatchFunc) HandleIPC(req Request) Response { return f(req) }

var answerOK = dispatchFunc(func(Request) Response { return Response{OK: true} })

// socketPath returns a short path. A socket path has a low length limit, which
// t.TempDir can pass.
func socketPath(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "srv")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return filepath.Join(dir, "aether.sock")
}

// leaveStaleSocket leaves the socket file of a window that crashed.
func leaveStaleSocket(t *testing.T, path string) {
	t.Helper()
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	ln.SetUnlinkOnClose(false)
	ln.Close()
}

// otherProcess returns the ID of a live process that is not Aether.
func otherProcess(t *testing.T) int {
	t.Helper()
	cmd := exec.Command("sleep", "60")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
	})
	return cmd.Process.Pid
}

// writePIDFile writes the PID file that an earlier version keeps.
func writePIDFile(t *testing.T, path string, pid int) {
	t.Helper()
	if err := os.WriteFile(path+".pid", []byte(strconv.Itoa(pid)), 0600); err != nil {
		t.Fatal(err)
	}
}

// serve starts a server and checks that it answers and leaves no PID file.
func serve(t *testing.T, path string) *Server {
	t.Helper()
	srv, err := NewServer(path, answerOK)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { srv.Close() })
	answers(t, path)
	if _, err := os.Lstat(path + ".pid"); !os.IsNotExist(err) {
		t.Errorf("PID file: %v, want none", err)
	}
	return srv
}

func answers(t *testing.T, path string) {
	t.Helper()
	if resp, err := Send(path, Request{Cmd: "status"}); err != nil || !resp.OK {
		t.Fatalf("status = %+v, %v", resp, err)
	}
}

// refused checks that a second server does not start and leaves the socket.
func refused(t *testing.T, path string) {
	t.Helper()
	before, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if srv, err := NewServer(path, answerOK); err == nil {
		srv.Close()
		t.Fatal("a second server starts")
	}
	after, err := os.Lstat(path)
	if err != nil || !os.SameFile(before, after) {
		t.Fatalf("the socket of the first server is gone: %v", err)
	}
}

func TestNewServerAfterCrash(t *testing.T) {
	// The ID in the PID file of a crashed window can belong to another process.
	t.Run("PID of another process", func(t *testing.T) {
		path := socketPath(t)
		leaveStaleSocket(t, path)
		writePIDFile(t, path, otherProcess(t))
		serve(t, path)
	})
	t.Run("no PID file", func(t *testing.T) {
		path := socketPath(t)
		leaveStaleSocket(t, path)
		serve(t, path)
	})
	t.Run("normal file at the socket path", func(t *testing.T) {
		path := socketPath(t)
		if err := os.WriteFile(path, []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
		writePIDFile(t, path, otherProcess(t))
		serve(t, path)
	})
	// Root owns the socket after a crash of "sudo aether".
	t.Run("socket without access", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root has access to each socket")
		}
		path := socketPath(t)
		leaveStaleSocket(t, path)
		if err := os.Chmod(path, 0); err != nil {
			t.Fatal(err)
		}
		serve(t, path)
	})
}

func TestNewServerKeepsALiveServer(t *testing.T) {
	path := socketPath(t)
	serve(t, path)
	refused(t, path)
	answers(t, path)
}

func TestNewServerKeepsASlowServer(t *testing.T) {
	path := socketPath(t)
	entered, release := make(chan struct{}), make(chan struct{})
	srv, err := NewServer(path, dispatchFunc(func(req Request) Response {
		if req.Cmd == "slow" {
			close(entered)
			<-release
		}
		return Response{OK: true}
	}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { srv.Close() })
	done := make(chan error, 1)
	go func() {
		_, err := Send(path, Request{Cmd: "slow"})
		done <- err
	}()
	<-entered

	refused(t, path)
	close(release)
	if err := <-done; err != nil {
		t.Fatalf("the slow request: %v", err)
	}
	answers(t, path)
}

// A server that accepts nothing and has a full queue gives EAGAIN, not
// ECONNREFUSED. It is alive.
func TestNewServerKeepsABusyServer(t *testing.T) {
	path := socketPath(t)
	fd, err := syscall.Socket(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Close(fd) })
	if err := syscall.Bind(fd, &syscall.SockaddrUnix{Name: path}); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Listen(fd, 0); err != nil {
		t.Fatal(err)
	}
	queued, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { queued.Close() })

	refused(t, path)
}
