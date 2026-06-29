package apperrors

import "testing"

func TestMessage_KnownCode(t *testing.T) {
	if Message(CodeAdminUpdateFailed) != "update failed" {
		t.Fatal("unexpected message")
	}
}

func TestMessage_UnknownCode(t *testing.T) {
	if Message(Code("LMS-UNKNOWN")) != "unknown error" {
		t.Fatal("expected unknown error fallback")
	}
}
