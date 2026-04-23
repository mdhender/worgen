// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

import "testing"

func TestTraceAddSkipsEmptyEntries(t *testing.T) {
	var trace Trace

	trace.Add(TraceEntry{})
	trace.Add(TraceEntry{Page: 31, Step: "stellar.primary-mass"})

	if got, want := len(trace.Entries), 1; got != want {
		t.Fatalf("len(trace.Entries) = %d, want %d", got, want)
	}
}

func TestTraceEntryString(t *testing.T) {
	entry := TraceEntry{
		Page:    56,
		Section: "planetary.disk",
		Step:    "planetary.disk",
		Table:   "planetary.disk.mass",
		Formula: "planetary.disk.mass",
	}

	got := entry.String()
	want := "AOW page=56 section=planetary.disk step=planetary.disk table=planetary.disk.mass formula=planetary.disk.mass"
	if got != want {
		t.Fatalf("TraceEntry.String() = %q, want %q", got, want)
	}
}
