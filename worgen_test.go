package worgen

import "testing"

func TestGenerateIsDeterministic(t *testing.T) {
	left := NewGenerator(Options{Seed: 1}).Generate(Input{})
	right := NewGenerator(Options{Seed: 1}).Generate(Input{})

	if left != right {
		t.Fatalf("Generate() is not deterministic: left=%+v right=%+v", left, right)
	}
}
