package logger

import (
	"testing"
)

func TestInitLogger_DoesNotPanic(t *testing.T) {
	// InitLogger should be safe to call multiple times.
	InitLogger()
	InitLogger()
}

func TestL_ReturnsNonNil(t *testing.T) {
	l := L()
	if l == nil {
		t.Fatal("expected non-nil logger")
	}
}

func TestL_ReturnsSameInstance(t *testing.T) {
	a := L()
	b := L()
	if a != b {
		t.Error("expected L() to return the same logger instance")
	}
}

func BenchmarkL(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = L()
		}
	})
}
