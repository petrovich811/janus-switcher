//go:build linux

package main

import "testing"

func TestEnvSessionKey(t *testing.T) {
	key := envSessionKey("XAUTHORITY=/run/user/1000/xauth-A\x00DISPLAY=:0\x00XDG_SESSION_ID=4\x00DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus")
	for _, want := range []string{"xauth=/run/user/1000/xauth-A", "display=:0", "session=4", "dbus=unix:path=/run/user/1000/bus"} {
		if !contains(key, want) {
			t.Errorf("key %q does not contain %q", key, want)
		}
	}
	if key == envSessionKey("XAUTHORITY=/run/user/1000/xauth-B\x00DISPLAY=:0") {
		t.Error("different XAUTHORITY must produce a different key")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
