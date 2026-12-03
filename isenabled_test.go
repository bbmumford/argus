/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

package argus

import "testing"

// IsEnabled reports whether every tag is on: the effective DEBUG list, the env var or the SetTags override, holds "*".
func TestIsEnabledReportsEveryTagOn(t *testing.T) {
	t.Cleanup(func() { SetTags(nil) })
	SetTags(nil)
	t.Setenv("DEBUG", "pprof")
	if IsEnabled() {
		t.Fatal("IsEnabled with DEBUG=pprof = true, want false")
	}
	t.Setenv("DEBUG", "pprof, *")
	if !IsEnabled() {
		t.Fatal("IsEnabled with DEBUG holding * = false, want true")
	}
	t.Setenv("DEBUG", "")
	SetTags([]string{"*"})
	if !IsEnabled() {
		t.Fatal("IsEnabled under an override holding * = false, want true")
	}
	SetTags([]string{})
	t.Setenv("DEBUG", "*")
	if IsEnabled() {
		t.Fatal("IsEnabled under an empty override with DEBUG=* = true, want false")
	}
}
