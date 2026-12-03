/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */
package argus

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

// everyTagOn opens every namespace through the tag list (SetTags with "*") and,
// when out is not nil, points the loggers at it; both are restored when the test
// ends.
func everyTagOn(tb testing.TB, out io.Writer) {
	tb.Helper()
	SetTags([]string{"*"})
	SetOutput(out)
	tb.Cleanup(func() { SetTags(nil); SetOutput(os.Stderr) })
}

func TestDebugLogger(t *testing.T) {
	t.Run("disabled by default without env var", func(t *testing.T) {
		t.Setenv("DEBUG", "")
		SetTags(nil)

		var buf bytes.Buffer
		SetOutput(&buf)
		t.Cleanup(func() { SetOutput(os.Stderr) })

		logger := New("test")
		logger.Printf("test message")

		if buf.Len() > 0 {
			t.Errorf("expected no output when disabled, got: %s", buf.String())
		}
	})

	t.Run("enabled when configured", func(t *testing.T) {
		var buf bytes.Buffer
		everyTagOn(t, &buf)

		logger := New("test.namespace")
		logger.Printf("test message: %s", "value")

		output := buf.String()
		if !strings.Contains(output, "[DEBUG:test.namespace]") {
			t.Errorf("expected namespace in output, got: %s", output)
		}
		if !strings.Contains(output, "test message: value") {
			t.Errorf("expected message in output, got: %s", output)
		}
	})

	t.Run("namespace caching", func(t *testing.T) {
		everyTagOn(t, nil)

		logger1 := New("cached.namespace")
		logger2 := New("cached.namespace")

		if logger1 != logger2 {
			t.Error("expected same logger instance for same namespace")
		}
	})

	t.Run("multiple namespaces", func(t *testing.T) {
		var buf bytes.Buffer
		everyTagOn(t, &buf)

		logger1 := New("ns1")
		logger2 := New("ns2")

		logger1.Printf("message 1")
		logger2.Printf("message 2")

		output := buf.String()
		if !strings.Contains(output, "[DEBUG:ns1]") {
			t.Error("expected ns1 in output")
		}
		if !strings.Contains(output, "[DEBUG:ns2]") {
			t.Error("expected ns2 in output")
		}
	})

	t.Run("println method", func(t *testing.T) {
		var buf bytes.Buffer
		everyTagOn(t, &buf)

		logger := New("println.test")
		logger.Println("message", "with", "args")

		output := buf.String()
		// fmt.Sprint doesn't add spaces between args without explicit formatting
		if !strings.Contains(output, "[DEBUG:println.test]") {
			t.Errorf("expected namespace in output, got: %s", output)
		}
		if !strings.Contains(output, "message") {
			t.Errorf("expected message in output, got: %s", output)
		}
	})
}

func TestIsEnabled(t *testing.T) {
	t.Cleanup(func() { SetTags(nil) })

	SetTags([]string{"*"})
	if !IsEnabled() {
		t.Error("expected IsEnabled to return true")
	}

	SetTags([]string{})
	if IsEnabled() {
		t.Error("expected IsEnabled to return false")
	}
}

func TestBenchmark(t *testing.T) {
	var buf bytes.Buffer
	everyTagOn(t, &buf)

	logger := New("benchmark.test")
	start := time.Now()
	time.Sleep(10 * time.Millisecond)
	logger.Benchmark("test operation", start)

	output := buf.String()
	if !strings.Contains(output, "[BENCHMARK]") {
		t.Error("expected benchmark marker in output")
	}
	if !strings.Contains(output, "test operation") {
		t.Error("expected operation name in output")
	}
}

func TestTrace(t *testing.T) {
	var buf bytes.Buffer
	everyTagOn(t, &buf)

	logger := New("trace.test")

	func() {
		defer logger.Trace("testFunction")()
		time.Sleep(5 * time.Millisecond)
	}()

	output := buf.String()
	if !strings.Contains(output, "[TRACE] → testFunction") {
		t.Error("expected trace entry in output")
	}
	if !strings.Contains(output, "[TRACE] ← testFunction") {
		t.Error("expected trace exit in output")
	}
	if !strings.Contains(output, "duration:") {
		t.Error("expected duration in trace output")
	}
}

func TestGetNamespaces(t *testing.T) {
	// Clear loggers
	mu.Lock()
	loggers = make(map[string]*Logger)
	mu.Unlock()

	everyTagOn(t, nil)

	New("ns1")
	New("ns2")
	New("ns3")

	namespaces := GetNamespaces()
	if len(namespaces) != 3 {
		t.Errorf("expected 3 namespaces, got %d", len(namespaces))
	}
}

func TestDebugInfo(t *testing.T) {
	// Clear loggers
	mu.Lock()
	loggers = make(map[string]*Logger)
	mu.Unlock()

	everyTagOn(t, nil)

	New("info.test1")
	New("info.test2")

	info := DebugInfo()
	if !strings.Contains(info, "DEBUG tags: [*]") {
		t.Errorf("expected the effective tag list in info, got: %s", info)
	}
	if !strings.Contains(info, "info.test1") {
		t.Error("expected namespace info.test1 in info")
	}
	if !strings.Contains(info, "info.test2") {
		t.Error("expected namespace info.test2 in info")
	}
}

func BenchmarkLoggerDisabled(b *testing.B) {
	SetTags([]string{})
	b.Cleanup(func() { SetTags(nil) })
	logger := New("bench")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Printf("benchmark message %d", i)
	}
}

func BenchmarkLoggerEnabled(b *testing.B) {
	var buf bytes.Buffer
	everyTagOn(b, &buf)
	logger := New("bench")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Printf("benchmark message %d", i)
	}
}
