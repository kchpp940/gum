package input

import (
	"testing"
)

func TestModelSubmitted(t *testing.T) {
	m := model{submitted: false}
	if m.Submitted() {
		t.Error("Submitted() should return false when submitted is false")
	}

	m.submitted = true
	if !m.Submitted() {
		t.Error("Submitted() should return true when submitted is true")
	}
}
