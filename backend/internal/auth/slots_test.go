package auth

import (
	"errors"
	"testing"
)

// TestHashSlotsSayBusyWhenFull checks that hashing and verifying fail fast with ErrBusy when every
// slot is taken, and work again once a slot is freed.
func TestHashSlotsSayBusyWhenFull(t *testing.T) {
	hash, err := HashPassword("a password for the busy test")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	for range MaxConcurrentHashes {
		if !acquireHashSlot() {
			t.Fatal("a slot was not free")
		}
	}

	t.Cleanup(func() {
		// Frees the slots that the test did not release.
		for len(hashSlots) > 0 {
			releaseHashSlot()
		}
	})

	if acquireHashSlot() {
		t.Fatal("acquired a slot beyond the limit")
	}

	_, err = HashPassword("another")
	if !errors.Is(err, ErrBusy) {
		t.Errorf("HashPassword err = %v, want ErrBusy", err)
	}

	_, err = VerifyPassword("another", hash)
	if !errors.Is(err, ErrBusy) {
		t.Errorf("VerifyPassword err = %v, want ErrBusy", err)
	}

	releaseHashSlot()

	ok, err := VerifyPassword("a password for the busy test", hash)
	if err != nil || !ok {
		t.Errorf("VerifyPassword after a free slot = %v, %v, want true, nil", ok, err)
	}
}
