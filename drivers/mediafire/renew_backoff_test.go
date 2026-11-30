package mediafire

import (
	"testing"
	"time"
)

func TestRenewBackoffAllowsFirstAttempts(t *testing.T) {
	var b renewBackoff
	now := time.Now()

	for i := 0; i < renewFailureThreshold-1; i++ {
		if !b.allow(now) {
			t.Fatalf("attempt %d was blocked, expected it to run", i+1)
		}
		b.recordFailure(now)
	}
	if !b.allow(now) {
		t.Fatalf("attempt %d was blocked, expected it to run", renewFailureThreshold)
	}
}

func TestRenewBackoffBlocksAfterThreshold(t *testing.T) {
	var b renewBackoff
	now := time.Now()
	for i := 0; i < renewFailureThreshold; i++ {
		b.recordFailure(now)
	}

	if b.allow(now.Add(time.Minute)) {
		t.Fatal("renewal ran one minute after the threshold, expected backoff")
	}
	if b.allow(now.Add(renewFailureBackoff - time.Minute)) {
		t.Fatal("renewal ran just before the backoff expired")
	}
	if !b.allow(now.Add(renewFailureBackoff)) {
		t.Fatal("renewal stayed blocked after the backoff expired")
	}
}

func TestRenewBackoffSuccessResets(t *testing.T) {
	var b renewBackoff
	now := time.Now()
	for i := 0; i < renewFailureThreshold; i++ {
		b.recordFailure(now)
	}
	b.recordSuccess()

	if !b.allow(now) {
		t.Fatal("renewal stayed blocked after a successful renewal")
	}
}

func TestRenewBackoffFailuresAfterBackoffKeepBackingOff(t *testing.T) {
	var b renewBackoff
	now := time.Now()
	for i := 0; i < renewFailureThreshold; i++ {
		b.recordFailure(now)
	}

	later := now.Add(renewFailureBackoff)
	if !b.allow(later) {
		t.Fatal("renewal stayed blocked after the backoff expired")
	}
	b.recordFailure(later)
	if b.allow(later.Add(time.Minute)) {
		t.Fatal("a single failure after the backoff did not re-arm it")
	}
}
