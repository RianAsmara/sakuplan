package security

import (
	"testing"
	"time"
)

func TestArgon2Hasher(t *testing.T) {
	h := NewArgon2Hasher(DefaultArgon2Config())
	encoded, err := h.Hash("very-long-password")
	if err != nil {
		t.Fatal(err)
	}
	if encoded == "very-long-password" {
		t.Fatal("password must not be stored as plain text")
	}
	if err := h.Verify(encoded, "very-long-password"); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if err := h.Verify(encoded, "wrong-password"); err == nil {
		t.Fatal("expected mismatch")
	}
}

// Each check takes 64 MB, so requests in parallel must wait instead of taking
// the memory of the whole process.
func TestArgon2HasherLimitsParallelWork(t *testing.T) {
	h := NewArgon2Hasher(Argon2Config{Memory: 64, Iterations: 1, Parallelism: 1, SaltLength: 16, KeyLength: 32})
	for range maxParallelHashes {
		h.slots <- struct{}{}
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		if _, err := h.Hash("very-long-password"); err != nil {
			t.Error(err)
		}
	}()
	select {
	case <-done:
		t.Fatal("hashed while every slot was taken")
	case <-time.After(50 * time.Millisecond):
	}
	<-h.slots
	<-done
}
