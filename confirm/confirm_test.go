package confirm

import (
	"testing"
)

func TestModelUpdateToggle(t *testing.T) {
	m := model{
		quitting:     false,
		confirmation: false,
		affirmative:  "Yes",
		negative:     "No",
		keys:         defaultKeymap("Yes", "No"),
	}

	m.confirmation = !m.confirmation

	if !m.confirmation {
		t.Error("Toggling confirmation should set it to true")
	}

	m.confirmation = !m.confirmation

	if m.confirmation {
		t.Error("Toggling confirmation again should set it to false")
	}
}
