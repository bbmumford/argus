/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

package argus

import (
	"strings"
	"testing"
)

// TestDebugInfoNamesTheTagListAsTheOneEnableSource: DebugInfo reports the
// effective tag list, the one thing that turns namespaces and features on, and
// no second enable switch.
func TestDebugInfoNamesTheTagListAsTheOneEnableSource(t *testing.T) {
	t.Cleanup(func() { SetTags(nil) })
	SetTags([]string{"a.b"})
	info := DebugInfo()
	if !strings.Contains(info, "DEBUG tags: [a.b]") {
		t.Fatalf("DebugInfo does not report the tag list [a.b]:\n%s", info)
	}
	if strings.Contains(strings.ToLower(info), "force") {
		t.Fatalf("DebugInfo reports a second enable switch beside the tag list:\n%s", info)
	}
}
