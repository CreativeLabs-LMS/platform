package redis

import "testing"

func TestQueueKey(t *testing.T) {
	if got := QueueKey("abc"); got != "pupil:abc:queue" {
		t.Fatalf("unexpected key: %s", got)
	}
}

func TestSessionKey(t *testing.T) {
	if got := SessionKey("abc"); got != "pupil:abc:session" {
		t.Fatalf("unexpected key: %s", got)
	}
}

func TestMTCSessionKey(t *testing.T) {
	if got := MTCSessionKey("sess"); got != "mtc:session:sess" {
		t.Fatalf("unexpected key: %s", got)
	}
}
