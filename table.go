// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// ErrInvalidTable identifies malformed table metadata or range data.
var ErrInvalidTable = errors.New("invalid table")

// Table stores metadata and one-dimensional ranges for generated data.
type Table struct {
	ID         string
	Source     TraceEntry
	Columns    []TableColumn
	Ranges     []TableRange
	Validation TableValidationRules
}

// TableColumnRole describes how a column is used by a table.
type TableColumnRole string

const (
	TableColumnInput  TableColumnRole = "input"
	TableColumnOutput TableColumnRole = "output"
)

// TableColumn stores a compact column definition.
type TableColumn struct {
	ID   string
	Unit string
	Role TableColumnRole
}

// TableRange stores a numeric interval in a table.
type TableRange struct {
	ID         string
	Min        float64
	Max        float64
	IncludeMin bool
	IncludeMax bool
	Source     TraceEntry
}

// TableValidationRules controls structural checks for a table.
type TableValidationRules struct {
	RequireContiguousRanges bool
	AllowOverlaps           bool
}

// ValidateTable checks metadata, source IDs, units, and range structure.
func ValidateTable(table Table) error {
	var problems []error
	if !ValidSourceID(table.ID) {
		problems = append(problems, fmt.Errorf("%w: table ID %q is not compact", ErrInvalidTable, table.ID))
	}
	if err := validateTableSource(table.Source, true); err != nil {
		problems = append(problems, err)
	}
	if err := validateTableColumns(table.Columns); err != nil {
		problems = append(problems, err)
	}
	if err := ValidateTableRanges(table.Ranges, table.Validation); err != nil {
		problems = append(problems, err)
	}
	return errors.Join(problems...)
}

// ValidateTableRanges checks interval ordering, gaps, and overlaps.
func ValidateTableRanges(ranges []TableRange, rules TableValidationRules) error {
	var problems []error
	if len(ranges) == 0 {
		return fmt.Errorf("%w: at least one range is required", ErrInvalidTable)
	}

	ordered := append([]TableRange(nil), ranges...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Min == ordered[j].Min {
			return ordered[i].Max < ordered[j].Max
		}
		return ordered[i].Min < ordered[j].Min
	})

	for i, row := range ordered {
		if row.ID != "" && !ValidSourceID(row.ID) {
			problems = append(problems, fmt.Errorf("%w: range ID %q is not compact", ErrInvalidTable, row.ID))
		}
		if row.Min > row.Max {
			problems = append(problems, fmt.Errorf("%w: range %q minimum is greater than maximum", ErrInvalidTable, row.ID))
		}
		if row.Min == row.Max && (!row.IncludeMin || !row.IncludeMax) {
			problems = append(problems, fmt.Errorf("%w: range %q point interval must include both endpoints", ErrInvalidTable, row.ID))
		}
		if err := validateTableSource(row.Source, false); err != nil {
			problems = append(problems, err)
		}
		if i == 0 {
			continue
		}

		prev := ordered[i-1]
		if rangesOverlap(prev, row) && !rules.AllowOverlaps {
			problems = append(problems, fmt.Errorf("%w: ranges %q and %q overlap", ErrInvalidTable, prev.ID, row.ID))
		}
		if rangesHaveGap(prev, row) && rules.RequireContiguousRanges {
			problems = append(problems, fmt.Errorf("%w: ranges %q and %q have a gap", ErrInvalidTable, prev.ID, row.ID))
		}
	}

	return errors.Join(problems...)
}

// ValidSourceID reports whether id is a compact lowercase source identifier.
func ValidSourceID(id string) bool {
	if id == "" {
		return false
	}
	if strings.HasPrefix(id, ".") || strings.HasSuffix(id, ".") {
		return false
	}
	for _, r := range id {
		if r >= 'a' && r <= 'z' {
			continue
		}
		if r >= '0' && r <= '9' {
			continue
		}
		if r == '.' || r == '-' || r == '_' {
			continue
		}
		return false
	}
	return true
}

func validateTableSource(source TraceEntry, required bool) error {
	if !required && source.Empty() {
		return nil
	}

	var problems []error
	if source.Page <= 0 {
		problems = append(problems, fmt.Errorf("%w: source page is required", ErrInvalidTable))
	}
	if !ValidSourceID(source.Step) {
		problems = append(problems, fmt.Errorf("%w: source step %q is not compact", ErrInvalidTable, source.Step))
	}
	if !ValidSourceID(source.Table) {
		problems = append(problems, fmt.Errorf("%w: source table %q is not compact", ErrInvalidTable, source.Table))
	}
	if source.Section != "" && !ValidSourceID(source.Section) {
		problems = append(problems, fmt.Errorf("%w: source section %q is not compact", ErrInvalidTable, source.Section))
	}
	if source.Formula != "" && !ValidSourceID(source.Formula) {
		problems = append(problems, fmt.Errorf("%w: source formula %q is not compact", ErrInvalidTable, source.Formula))
	}
	return errors.Join(problems...)
}

func validateTableColumns(columns []TableColumn) error {
	var problems []error
	if len(columns) == 0 {
		return fmt.Errorf("%w: at least one column is required", ErrInvalidTable)
	}
	seen := map[string]bool{}
	inputs := 0
	outputs := 0
	for _, column := range columns {
		if !ValidSourceID(column.ID) {
			problems = append(problems, fmt.Errorf("%w: column ID %q is not compact", ErrInvalidTable, column.ID))
		}
		if seen[column.ID] {
			problems = append(problems, fmt.Errorf("%w: column ID %q is duplicated", ErrInvalidTable, column.ID))
		}
		seen[column.ID] = true
		if !ValidUnitID(column.Unit) {
			problems = append(problems, fmt.Errorf("%w: column %q unit %q is not compact", ErrInvalidTable, column.ID, column.Unit))
		}
		switch column.Role {
		case TableColumnInput:
			inputs++
		case TableColumnOutput:
			outputs++
		default:
			problems = append(problems, fmt.Errorf("%w: column %q role %q is not supported", ErrInvalidTable, column.ID, column.Role))
		}
	}
	if inputs == 0 {
		problems = append(problems, fmt.Errorf("%w: at least one input column is required", ErrInvalidTable))
	}
	if outputs == 0 {
		problems = append(problems, fmt.Errorf("%w: at least one output column is required", ErrInvalidTable))
	}
	return errors.Join(problems...)
}

// ValidUnitID reports whether unit is a compact unit token.
func ValidUnitID(unit string) bool {
	if unit == "" {
		return false
	}
	for _, r := range unit {
		if r >= 'a' && r <= 'z' {
			continue
		}
		if r >= '0' && r <= '9' {
			continue
		}
		if r == '.' || r == '-' || r == '_' || r == '/' || r == '%' {
			continue
		}
		return false
	}
	return true
}

func rangesOverlap(left, right TableRange) bool {
	if right.Min < left.Max {
		return true
	}
	return right.Min == left.Max && left.IncludeMax && right.IncludeMin
}

func rangesHaveGap(left, right TableRange) bool {
	if right.Min > left.Max {
		return true
	}
	return right.Min == left.Max && !left.IncludeMax && !right.IncludeMin
}
