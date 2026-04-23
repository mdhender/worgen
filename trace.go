// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

import (
	"strconv"
	"strings"
)

// Trace records compact provenance for generated values.
type Trace struct {
	Entries []TraceEntry
}

func (t *Trace) Add(entry TraceEntry) {
	if entry.Empty() {
		return
	}
	t.Entries = append(t.Entries, entry)
}

// TraceEntry identifies a source location without reproducing source content.
type TraceEntry struct {
	Page    int
	Section string
	Step    string
	Table   string
	Formula string
}

func (e TraceEntry) Empty() bool {
	return e.Page == 0 && e.Section == "" && e.Step == "" && e.Table == "" && e.Formula == ""
}

func (e TraceEntry) String() string {
	parts := []string{"AOW"}
	if e.Page != 0 {
		parts = append(parts, "page="+strconv.Itoa(e.Page))
	}
	if e.Section != "" {
		parts = append(parts, "section="+e.Section)
	}
	if e.Step != "" {
		parts = append(parts, "step="+e.Step)
	}
	if e.Table != "" {
		parts = append(parts, "table="+e.Table)
	}
	if e.Formula != "" {
		parts = append(parts, "formula="+e.Formula)
	}
	return strings.Join(parts, " ")
}
