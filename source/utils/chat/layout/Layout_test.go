package layout

import "testing"

func TestTerminalLayout(t *testing.T) {

	metrics := TerminalMetrics()

	compact := Compute(100, metrics, true, true)

	if compact.Class != ClassCompact || compact.AgentVisible == true || compact.ActivityVisible == true || compact.AgentWidth != 0 {
		t.Errorf("unexpected compact layout: %#v", compact)
	}

	standard := Compute(110, metrics, true, true)

	if standard.Class != ClassStandard || standard.AgentVisible == false || standard.ActivityVisible == true || standard.AgentWidth != 22 {
		t.Errorf("unexpected standard layout: %#v", standard)
	}

	wide := Compute(160, metrics, true, true)

	if wide.Class != ClassWide || wide.AgentVisible == false || wide.ActivityVisible == false || wide.AgentWidth != 32 || wide.ActivityWidth != 40 {
		t.Errorf("unexpected wide layout: %#v", wide)
	}

	toggled := Compute(200, metrics, false, false)

	if toggled.AgentVisible == true || toggled.ActivityVisible == true || toggled.AgentWidth != 0 || toggled.ActivityWidth != 0 {
		t.Errorf("expected disabled sidebars to have no space: %#v", toggled)
	}

}

func TestWebLayoutUsesSameClasses(t *testing.T) {

	metrics := WebMetrics()

	if Compute(700, metrics, true, true).Class != ClassCompact {
		t.Error("expected compact below agent breakpoint")
	}

	if Compute(800, metrics, true, true).Class != ClassStandard {
		t.Error("expected standard between breakpoints")
	}

	wide := Compute(1200, metrics, true, true)

	if wide.Class != ClassWide || wide.AgentWidth != 240 || wide.ActivityWidth != 300 {
		t.Errorf("unexpected wide Web layout: %#v", wide)
	}

}
