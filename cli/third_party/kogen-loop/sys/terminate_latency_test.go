package sys

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const terminateHangGuard = time.Minute

func TestTerminateEndsPromptlyWhenTheGroupExitsOnSIGTERM(t *testing.T) {
	const runs = 5
	for i := 0; i < runs; i++ {
		cmd := exec.Command("/bin/sh", "-c", "sleep 30 >/dev/null & sleep 30 >/dev/null & echo ready; wait")
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		out, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		pgid := cmd.Process.Pid
		if line, err := bufio.NewReader(out).ReadString('\n'); err != nil || line != "ready\n" {
			syscall.Kill(-pgid, syscall.SIGKILL)
			t.Fatalf("group did not start: %q %v", line, err)
		}
		reaped := make(chan struct{})
		go func() { cmd.Wait(); close(reaped) }()
		Terminate([]int{pgid})
		// An unreaped leader keeps the group visible to kill (EPERM on macOS), so let the parent reap it first.
		select {
		case <-reaped:
		case <-time.After(terminateHangGuard):
			t.Fatalf("group %d leader was not reaped after Terminate", pgid)
		}
		if ws, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); !ok || !ws.Signaled() || ws.Signal() != syscall.SIGTERM {
			t.Fatalf("group %d leader ended with %v, want SIGTERM", pgid, cmd.ProcessState)
		}
		if gone, err := latencyGroupGone(pgid); !gone {
			t.Fatalf("group %d is not gone after Terminate: %v", pgid, err)
		}
	}
}

// latencyGroupGone also accepts groups containing only exiting or zombie members,
// which can transiently keep kill reporting success or EPERM.
func latencyGroupGone(pgid int) (bool, error) {
	return latencyGroupGoneIn(pgid, "/proc")
}

func latencyGroupGoneIn(pgid int, procDir string) (bool, error) {
	err := syscall.Kill(-pgid, 0)
	if err == syscall.ESRCH {
		return true, err
	}
	entries, rerr := os.ReadDir(procDir)
	if rerr != nil {
		out, perr := exec.Command("ps", "-A", "-o", "pid=,pgid=,stat=").Output()
		if perr != nil {
			return false, perr
		}
		pgidStr := strconv.Itoa(pgid)
		for _, line := range strings.Split(string(out), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 3 || fields[1] != pgidStr {
				continue
			}
			state := fields[2]
			if strings.ContainsRune("ZX", rune(state[0])) || strings.ContainsRune(state, 'E') {
				continue
			}
			return false, err
		}
		return true, err
	}
	members := 0
	for _, entry := range entries {
		if _, perr := strconv.Atoi(entry.Name()); perr != nil {
			continue
		}
		b, rerr := os.ReadFile(filepath.Join(procDir, entry.Name(), "stat"))
		if rerr != nil {
			continue
		}
		// The command name may contain closing parentheses; state and pgrp
		// are the first and third fields after the last closing parenthesis.
		s := string(b)
		fields := strings.Fields(s[strings.LastIndex(s, ")")+1:])
		if len(fields) < 3 {
			continue
		}
		group, perr := strconv.Atoi(fields[2])
		if perr != nil || group != pgid {
			continue
		}
		if state := fields[0]; state != "Z" && state != "X" && state != "x" {
			return false, err
		}
		members++
	}
	if members == 0 {
		err = syscall.Kill(-pgid, 0)
		return err == syscall.ESRCH, err
	}
	return true, err
}

func TestLatencyGroupGoneWithoutProc(t *testing.T) {
	noProc := filepath.Join(t.TempDir(), "no-proc")

	live := exec.Command("sleep", "30")
	live.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := live.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Kill(-live.Process.Pid, syscall.SIGKILL); live.Wait() })
	if gone, err := latencyGroupGoneIn(live.Process.Pid, noProc); gone {
		t.Fatalf("latencyGroupGoneIn reported live group %d gone (%v)", live.Process.Pid, err)
	}

	zombie := exec.Command("/bin/sh", "-c", "exit 0")
	zombie.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := zombie.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { zombie.Wait() })
	deadline := time.Now().Add(terminateHangGuard)
	for {
		out, err := exec.Command("ps", "-p", strconv.Itoa(zombie.Process.Pid), "-o", "stat=").Output()
		state := strings.TrimSpace(string(out))
		if err == nil && state != "" && (strings.ContainsRune("ZX", rune(state[0])) || strings.ContainsRune(state, 'E')) {
			break
		}
		if !time.Now().Before(deadline) {
			t.Fatalf("zombie child %d never entered exiting/zombie state (last: %q, %v)", zombie.Process.Pid, state, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if gone, err := latencyGroupGoneIn(zombie.Process.Pid, noProc); !gone {
		t.Fatalf("latencyGroupGoneIn reported zombie-only group %d live (%v)", zombie.Process.Pid, err)
	}
}

func TestBackoffDoublesToTheCap(t *testing.T) {
	const cap = 100 * time.Millisecond
	want := []time.Duration{
		4 * time.Millisecond,
		8 * time.Millisecond,
		16 * time.Millisecond,
		32 * time.Millisecond,
		64 * time.Millisecond,
		100 * time.Millisecond,
		100 * time.Millisecond,
	}
	var b backoff
	for i, w := range want {
		if ok := b.sleep(cap, time.Time{}); !ok {
			t.Fatalf("step %d returned false with no deadline", i+1)
		}
		if b.step != w {
			t.Fatalf("after step %d, b.step = %v, want %v", i+1, b.step, w)
		}
	}
}

func TestBackoffKeepsSleepingTheCapAfterManySteps(t *testing.T) {
	const most = time.Millisecond
	var b backoff
	for i := 1; i <= 100; i++ {
		start := time.Now()
		b.sleep(most, time.Time{})
		if took := time.Since(start); i > 1 && took < most {
			t.Fatalf("sleep %d took %v, want the %v cap", i, took, most)
		}
	}
}
