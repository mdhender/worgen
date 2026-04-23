// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateTableAcceptsSyntheticFixture(t *testing.T) {
	table := syntheticTable()

	if err := ValidateTable(table); err != nil {
		t.Fatalf("ValidateTable() error = %v", err)
	}
}

func TestValidateTableDetectsRangeGap(t *testing.T) {
	table := syntheticTable()
	table.Ranges = []TableRange{
		{ID: "low", Min: 1, Max: 2, IncludeMin: true},
		{ID: "high", Min: 2, Max: 3, IncludeMax: true},
	}

	err := ValidateTable(table)
	if !errors.Is(err, ErrInvalidTable) {
		t.Fatalf("ValidateTable() error = %v, want ErrInvalidTable", err)
	}
	if !strings.Contains(err.Error(), "gap") {
		t.Fatalf("ValidateTable() error = %v, want gap", err)
	}
}

func TestValidateTableDetectsRangeOverlap(t *testing.T) {
	table := syntheticTable()
	table.Ranges = []TableRange{
		{ID: "low", Min: 1, Max: 2, IncludeMin: true, IncludeMax: true},
		{ID: "high", Min: 2, Max: 3, IncludeMin: true, IncludeMax: true},
	}

	err := ValidateTable(table)
	if !errors.Is(err, ErrInvalidTable) {
		t.Fatalf("ValidateTable() error = %v, want ErrInvalidTable", err)
	}
	if !strings.Contains(err.Error(), "overlap") {
		t.Fatalf("ValidateTable() error = %v, want overlap", err)
	}
}

func TestValidateTableMetadata(t *testing.T) {
	table := syntheticTable()
	table.ID = "Synthetic.Table"
	table.Source.Page = 0
	table.Source.Step = "Synthetic.Step"
	table.Columns[0].Unit = ""

	err := ValidateTable(table)
	if !errors.Is(err, ErrInvalidTable) {
		t.Fatalf("ValidateTable() error = %v, want ErrInvalidTable", err)
	}
	for _, want := range []string{"table ID", "source page", "source step", "unit"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("ValidateTable() error = %v, want %q", err, want)
		}
	}
}

func TestValidSourceID(t *testing.T) {
	tests := []struct {
		id   string
		want bool
	}{
		{id: "stellar.primary-mass", want: true},
		{id: "world_step_30", want: true},
		{id: "Synthetic", want: false},
		{id: ".synthetic", want: false},
		{id: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			if got := ValidSourceID(tt.id); got != tt.want {
				t.Fatalf("ValidSourceID(%q) = %v, want %v", tt.id, got, tt.want)
			}
		})
	}
}

func TestValidUnitID(t *testing.T) {
	tests := []struct {
		unit string
		want bool
	}{
		{unit: "dimensionless", want: true},
		{unit: "km/s", want: true},
		{unit: "%", want: true},
		{unit: "EarthMass", want: false},
		{unit: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.unit, func(t *testing.T) {
			if got := ValidUnitID(tt.unit); got != tt.want {
				t.Fatalf("ValidUnitID(%q) = %v, want %v", tt.unit, got, tt.want)
			}
		})
	}
}

func syntheticTable() Table {
	return Table{
		ID: "synthetic.demo",
		Source: TraceEntry{
			Page:  1,
			Step:  "synthetic.step",
			Table: "synthetic.demo",
		},
		Columns: []TableColumn{
			{ID: "roll", Unit: "dimensionless", Role: TableColumnInput},
			{ID: "result", Unit: "dimensionless", Role: TableColumnOutput},
		},
		Ranges: []TableRange{
			{ID: "low", Min: 1, Max: 2, IncludeMin: true},
			{ID: "high", Min: 2, Max: 3, IncludeMin: true, IncludeMax: true},
		},
		Validation: TableValidationRules{
			RequireContiguousRanges: true,
		},
	}
}
