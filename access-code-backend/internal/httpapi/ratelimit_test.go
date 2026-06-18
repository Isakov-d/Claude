package httpapi

import (
	"testing"
	"time"
)

func TestLimiterBlocksAfterMax(t *testing.T) {
	l := newLimiter(3, time.Minute)
	key := "ip:1.2.3.4"

	if l.Limited(key) {
		t.Fatal("should not be limited initially")
	}
	l.Fail(key)
	l.Fail(key)
	if l.Limited(key) {
		t.Fatal("should not be limited after 2 failures (max 3)")
	}
	l.Fail(key) // count now 3 == max
	if !l.Limited(key) {
		t.Fatal("should be limited after reaching max")
	}
}

func TestLimiterWindowResets(t *testing.T) {
	l := newLimiter(2, 20*time.Millisecond)
	key := "test:abc"
	l.Fail(key)
	l.Fail(key)
	if !l.Limited(key) {
		t.Fatal("should be limited")
	}
	time.Sleep(30 * time.Millisecond)
	if l.Limited(key) {
		t.Fatal("window should have reset")
	}
}

func TestLimiterKeysIndependent(t *testing.T) {
	l := newLimiter(1, time.Minute)
	l.Fail("ip:a")
	if !l.Limited("ip:a") {
		t.Fatal("a should be limited")
	}
	if l.Limited("ip:b") {
		t.Fatal("b must be independent of a")
	}
}
