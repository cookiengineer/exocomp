package sidebar

import "testing"
import "time"

func TestBuildAgents(t *testing.T) {

	model := BuildAgents([]Agent{
		{Name: "Tester", Role: "tester", Status: "finished"},
		{Name: "Lead", Role: "software-lead", Active: true, Waiting: true},
		{Name: "Coder", Role: "coder", Status: "working"},
	}, "Coder")

	if len(model.Sections) != 1 || len(model.Sections[0].Entries) != 3 {
		t.Fatalf("unexpected model: %#v", model)
	}

	entries := model.Sections[0].Entries

	if entries[0].Title != "Lead" || entries[0].Status != "thinking" {
		t.Errorf("expected active lead first with thinking status: %#v", entries[0])
	}

	if entries[1].Title != "Coder" || entries[1].Selected == false || entries[1].Tone != ToneSelected {
		t.Errorf("expected selected coder second: %#v", entries[1])
	}

	if entries[2].Title != "Tester" {
		t.Errorf("expected alphabetical remaining agents: %#v", entries)
	}

}

func TestBuildActivity(t *testing.T) {

	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	model := BuildActivity([]ActivityEntry{
		{Kind: "changelog", Date: now.Add(-time.Hour), Type: "added", File: "a.go", Symbol: "A", Description: "older"},
		{Kind: "bug", File: "b.go", Symbol: "B", Description: "broken"},
		{Kind: "bug", File: "c.go", Symbol: "C", Description: "fixed", Fixed: true},
		{Kind: "changelog", Date: now, Type: "fixed", File: "d.go", Description: "newer"},
	})

	if model.Title != "Activity" {
		t.Fatalf("expected fixed Activity title, got %q", model.Title)
	}

	if len(model.Sections) != 2 || model.Sections[0].Heading != "CHANGELOG" || model.Sections[1].Heading != "OPEN BUGS" {
		t.Fatalf("unexpected sections: %#v", model)
	}

	if model.Sections[0].Entries[0].Title != "2026-12-15 fixed d.go" {
		t.Errorf("expected newest changelog first: %#v", model.Sections[0].Entries)
	}

	if len(model.Sections[1].Entries) != 1 || model.Sections[1].Entries[0].Title != "b.go:B" {
		t.Errorf("expected only the open bug: %#v", model.Sections[1].Entries)
	}

	empty := BuildActivity(nil)

	if empty.Title != "Activity" || empty.Empty == "" || len(empty.Sections) != 0 {
		t.Errorf("unexpected empty model: %#v", empty)
	}

}

func TestBuildPentestActivity(t *testing.T) {

	model := BuildProfile(ProfilePentest, []ActivityEntry{
		{ID: "A-1", Kind: "asset", Title: "https://example.test", AssetType: "url", Endpoint: "https://example.test", Status: "tested"},
		{ID: "F-1", Kind: "finding", Title: "SQL injection", Severity: "high", Endpoint: "/login", Status: "verified"},
		{Kind: "changelog", File: "ignored.go", Description: "not part of this profile"},
	})

	if len(model.Sections) != 2 || model.Sections[0].Heading != "ASSETS" || model.Sections[1].Heading != "FINDINGS" {
		t.Fatalf("unexpected pentest sections: %#v", model)
	}

	if model.Sections[0].Entries[0].Title != "https://example.test" {
		t.Errorf("unexpected asset entry: %#v", model.Sections[0].Entries[0])
	}

	if model.Sections[1].Entries[0].Title != "high SQL injection" || model.Sections[1].Entries[0].Tone != ToneError {
		t.Errorf("unexpected finding entry: %#v", model.Sections[1].Entries[0])
	}

	if ProfileForRole("pentest-lead") != ProfilePentest || ProfileForRole("software-lead") != ProfileDevelopment {
		t.Error("unexpected role profiles")
	}

	empty := BuildProfile(ProfilePentest, nil)

	if empty.Empty != "No assets or findings yet." {
		t.Errorf("unexpected pentest empty state: %q", empty.Empty)
	}

}
