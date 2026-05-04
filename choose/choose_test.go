package choose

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
		items: []item{
			{text: "a", selected: false},
			{text: "b", selected: false},
			{text: "c", selected: false},
		},
		limit:        5,
		numSelected:  0,
		currentOrder: 0,
	}

	m = m.selectAll()

	if m.numSelected != 3 {
		t.Errorf("selectAll should select all 3 items, got %d", m.numSelected)
	}
	for i, item := range m.items {
		if !item.selected {
			t.Errorf("item %d should be selected", i)
		}
	}

	m = m.deselectAll()

	if m.numSelected != 0 {
		t.Errorf("deselectAll should deselect all items, got %d selected", m.numSelected)
	}
	for i, item := range m.items {
		if item.selected {
			t.Errorf("item %d should be deselected", i)
		}
	}
}
