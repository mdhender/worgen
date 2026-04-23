// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunJSONIsDeterministic(t *testing.T) {
	args := []string{
		"-kind", "full",
		"-seed1", "101",
		"-seed2", "202",
		"-components", "2",
		"-planets", "2",
		"-map-stars", "2",
	}

	var left bytes.Buffer
	var leftErr bytes.Buffer
	if code := run(args, &left, &leftErr); code != 0 {
		t.Fatalf("run() code = %d, stderr = %s", code, leftErr.String())
	}

	var right bytes.Buffer
	var rightErr bytes.Buffer
	if code := run(args, &right, &rightErr); code != 0 {
		t.Fatalf("run() code = %d, stderr = %s", code, rightErr.String())
	}

	if left.String() != right.String() {
		t.Fatalf("JSON output was not deterministic:\nleft=%s\nright=%s", left.String(), right.String())
	}

	var document exportDocument
	if err := json.Unmarshal(left.Bytes(), &document); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if document.Schema != schemaVersion {
		t.Fatalf("document.Schema = %q, want %q", document.Schema, schemaVersion)
	}
	if document.Kind != "full" {
		t.Fatalf("document.Kind = %q, want full", document.Kind)
	}
	if document.StarMap == nil || len(document.StarMap.Stars) != 2 {
		t.Fatalf("unexpected star map: %+v", document.StarMap)
	}
	if document.StarSystem == nil || len(document.StarSystem.Components) != 2 {
		t.Fatalf("unexpected star system: %+v", document.StarSystem)
	}
	if document.PlanetarySystem == nil || len(document.PlanetarySystem.Planets) != 2 {
		t.Fatalf("unexpected planetary system: %+v", document.PlanetarySystem)
	}
	if len(document.Worlds) != 2 {
		t.Fatalf("len(document.Worlds) = %d, want 2", len(document.Worlds))
	}
}

func TestRunWorldForcesOnePlanet(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-kind", "world", "-planets", "0"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run() code = %d, stderr = %s", code, stderr.String())
	}

	var document exportDocument
	if err := json.Unmarshal(stdout.Bytes(), &document); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if document.PlanetarySystem == nil || len(document.PlanetarySystem.Planets) != 1 {
		t.Fatalf("unexpected planetary system: %+v", document.PlanetarySystem)
	}
	if len(document.Worlds) != 1 {
		t.Fatalf("len(document.Worlds) = %d, want 1", len(document.Worlds))
	}
}

func TestRunTextSmoke(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-format", "text", "-kind", "system", "-name", "Demo"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run() code = %d, stderr = %s", code, stderr.String())
	}
	output := stdout.String()
	for _, want := range []string{"worgen " + schemaVersion, "kind: system", "star system: Demo"} {
		if !strings.Contains(output, want) {
			t.Fatalf("text output = %q, want %q", output, want)
		}
	}
}

func TestRunRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "kind", args: []string{"-kind", "unknown"}, want: "unsupported kind"},
		{name: "components", args: []string{"-components", "0"}, want: "components"},
		{name: "format", args: []string{"-format", "xml"}, want: "unsupported format"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			if code := run(tt.args, &stdout, &stderr); code == 0 {
				t.Fatal("run() code = 0, want failure")
			}
			if !strings.Contains(stderr.String(), tt.want) {
				t.Fatalf("stderr = %q, want %q", stderr.String(), tt.want)
			}
		})
	}
}
