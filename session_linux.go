//go:build linux

package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/petrovich811/janus-switcher/internal/ipc"
)

// maybeTakeoverDaemon makes a new session able to replace a daemon left over
// from the previous graphical session. It never touches a daemon from the
// current session.
func maybeTakeoverDaemon() {
	cur := sessionKey()
	ans, err := ipc.Send("session")
	if err == nil {
		if ans == cur {
			return
		}
		if !strings.HasPrefix(ans, "err:") {
			logf("session changed; asking old daemon to quit")
			if _, err := ipc.Send("quit"); err == nil {
				waitNoDaemon()
			}
			return
		}
		// An older daemon does not know the session command; fall through to
		// the /proc comparison below.
	}

	pids := staleDaemonPIDs(cur)
	if len(pids) == 0 {
		return
	}
	for _, pid := range pids {
		logf("session changed; stopping stale daemon pid=%d", pid)
		if p, err := os.FindProcess(pid); err == nil {
			_ = p.Signal(syscall.SIGTERM)
		}
	}
	waitNoDaemon()
}

func waitNoDaemon() {
	for i := 0; i < 50; i++ {
		if _, err := ipc.Send("session"); err != nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func staleDaemonPIDs(cur string) []int {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	self := os.Getpid()
	var pids []int
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == self {
			continue
		}
		b, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
		if err != nil {
			continue
		}
		args := strings.Split(strings.TrimRight(string(b), "\x00"), "\x00")
		if len(args) < 2 || args[1] != "daemon" {
			continue
		}
		st, err := os.Stat(fmt.Sprintf("/proc/%d", pid))
		if err == nil {
			if sys, ok := st.Sys().(*syscall.Stat_t); ok && int(sys.Uid) != os.Getuid() {
				continue
			}
		}
		env, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid))
		if err != nil {
			continue
		}
		if envSessionKey(string(env)) != cur {
			pids = append(pids, pid)
		}
	}
	return pids
}

func envSessionKey(env string) string {
	m := map[string]string{}
	for _, kv := range strings.Split(env, "\x00") {
		if i := strings.IndexByte(kv, '='); i > 0 {
			m[kv[:i]] = kv[i+1:]
		}
	}
	return fmt.Sprintf("boot=%s display=%s xauth=%s dbus=%s session=%s",
		bootID(), m["DISPLAY"], m["XAUTHORITY"], m["DBUS_SESSION_BUS_ADDRESS"], m["XDG_SESSION_ID"])
}
