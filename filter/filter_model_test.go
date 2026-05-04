package filter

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

func TestModelSelectAndDeselectAll(t *testing.T) {
	m := model{
		selected:    make(map[string]struct{}),
		limit:       5,
		numSelected: 0,
	}

	m = m.selectAll()

	if m.numSelected != 0 {
		t.Errorf("selectAll with no matches should select 0 items, got %d", m.numSelected)
	}

	m = m.deselectAll()

	if m.numSelected != 0 {
		t.Errorf("deselectAll should deselect all items, got %d selected", m.numSelected)
	}
}

func TestMatchAll(t *testing.T) {
	options := []string{"a", "b", "c"}
	matches := matchAll(options)

	if len(matches) != 3 {
		t.Errorf("matchAll should return 3 matches, got %d", len(matches))
	}
	for i, opt := range options {
		if matches[i].Str != opt {
			t.Errorf("match %d should be %q, got %q", i, opt, matches[i].Str)
		}
	}
}
