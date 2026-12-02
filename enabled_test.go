/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

package argus

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// Enabled follows the logger's own switch: off while no tag names the
// namespace, on once one does (an exact tag or its prefix pattern), off again
// when the tag list drops it, and in step with what Printf writes each time.
func TestEnabledFollowsTheNamespacesSwitch(t *testing.T) {
	t.Cleanup(func() { SetTags(nil); SetEnabled(false) })
	SetTags(nil)
	SetEnabled(false)
	t.Setenv("DEBUG", "")
	var buf bytes.Buffer
	Configure(false, &buf)
	t.Cleanup(func() { Configure(false, os.Stderr) })
	l := New("argus.test.enabled")
	check := func(want bool, why string) {
		t.Helper()
		buf.Reset()
		l.Printf("probe")
		if got := l.Enabled(); got != want {
			t.Fatalf("Enabled() = %v %s, want %v", got, why, want)
		}
		if wrote := strings.Contains(buf.String(), "probe"); wrote != want {
			t.Fatalf("Printf wrote = %v %s, but Enabled() = %v", wrote, why, want)
		}
	}
	check(false, "with no tag set")
	SetTags([]string{"argus.test.enabled"})
	check(true, "with the namespace's own tag set")
	SetTags([]string{"other.ns"})
	check(false, "with only another namespace's tag set")
	SetTags([]string{"argus.test.*"})
	check(true, "under its prefix pattern")
	SetTags(nil)
	check(false, "after the tag list was cleared")
}
