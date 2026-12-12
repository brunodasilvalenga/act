package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/x/term"
)

func TestADActionsTable(t *testing.T) {
	pairs := map[string]bool{}
	labels := map[string]bool{}
	for _, a := range adActions {
		if a.kind == "" || a.verb == "" || a.label == "" || a.run == nil {
			t.Errorf("incomplete action row: %+v", a)
		}
		pair := a.kind + " " + a.verb
		if pairs[pair] {
			t.Errorf("duplicate action %q", pair)
		}
		pairs[pair] = true
		if labels[a.label] {
			t.Errorf("duplicate label %q", a.label)
		}
		labels[a.label] = true
		if a.label == adMenuSwitchDirectory || a.label == adMenuQuit {
			t.Errorf("label %q collides with a fixed menu item", a.label)
		}
	}
}

func TestFindADAction(t *testing.T) {
	tests := []struct {
		kind, verb string
		want       bool
	}{
		{"user", "list", true},
		{"group", "members", true},
		{"user", "create", true},
		{"group", "remove-member", true},
		{"user", "members", false},
		{"group", "groups", false},
		{"bogus", "list", false},
		{"", "", false},
	}
	for _, tt := range tests {
		a, ok := findADAction(tt.kind, tt.verb)
		if ok != tt.want {
			t.Errorf("findADAction(%q, %q) ok = %v, want %v", tt.kind, tt.verb, ok, tt.want)
		}
		if ok && (a.kind != tt.kind || a.verb != tt.verb) {
			t.Errorf("findADAction(%q, %q) returned %s %s", tt.kind, tt.verb, a.kind, a.verb)
		}
	}
}

func TestFindADActionByLabel(t *testing.T) {
	for _, want := range adActions {
		got, ok := findADActionByLabel(want.label)
		if !ok || got.kind != want.kind || got.verb != want.verb {
			t.Errorf("findADActionByLabel(%q) = %+v, %v", want.label, got, ok)
		}
	}
	for _, label := range []string{"Quit", "Switch directory", ""} {
		if _, ok := findADActionByLabel(label); ok {
			t.Errorf("findADActionByLabel(%q) should not match", label)
		}
	}
}

func TestADMenuItems(t *testing.T) {
	items := adMenuItems(adActions)
	if len(items) != len(adActions)+2 {
		t.Fatalf("len(items) = %d, want %d", len(items), len(adActions)+2)
	}
	for i, a := range adActions {
		if items[i] != a.label {
			t.Errorf("items[%d] = %q, want %q", i, items[i], a.label)
		}
	}
	if items[len(items)-2] != adMenuSwitchDirectory || items[len(items)-1] != adMenuQuit {
		t.Errorf("last two items = %q, %q", items[len(items)-2], items[len(items)-1])
	}
}

func TestWaitForEnter(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"line", "\n"},
		{"eof", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			waitForEnter(strings.NewReader(tt.input), &out)
			if !strings.Contains(out.String(), "Press Enter") {
				t.Errorf("prompt = %q, want it to contain %q", out.String(), "Press Enter")
			}
		})
	}
}

func TestFirstArg(t *testing.T) {
	if got := firstArg(nil); got != "" {
		t.Errorf("firstArg(nil) = %q, want empty", got)
	}
	if got := firstArg([]string{"a", "b"}); got != "a" {
		t.Errorf("firstArg([a b]) = %q, want a", got)
	}
}

func TestExitOnADErrorNil(t *testing.T) {
	exitOnADError(nil)
}

// These actions fail on bad arguments before any AWS call, so they are safe
// to run with an empty context.
func TestADWriteActionsUsageErrors(t *testing.T) {
	c := adContext{}
	tests := []struct {
		name string
		run  func(adContext, []string) error
		args []string
	}{
		{"user create no name", adUserCreate, nil},
		{"user create two names", adUserCreate, []string{"a", "b"}},
		{"user create conflicting flags", adUserCreate, []string{"a", "--no-password", "--password-stdin"}},
		{"user create unknown flag", adUserCreate, []string{"a", "--bogus"}},
		{"group create no name", adGroupCreate, nil},
		{"group add-member one name", adGroupAddMember, []string{"onlyone"}},
		{"group remove-member three names", adGroupRemoveMember, []string{"a", "b", "c"}},
		{"user delete two names", adUserDelete, []string{"a", "b"}},
		{"user disable two names", adUserDisable, []string{"a", "b"}},
		{"group delete two names", adGroupDelete, []string{"a", "b"}},
		{"reset-password two names", adUserResetPassword, []string{"a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.run(c, tt.args); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

// Without a terminal on stdin and without --yes, destructive actions refuse
// before any AWS call (the name is given, so no picker runs).
func TestADDestructiveRefusesWithoutTerminal(t *testing.T) {
	if term.IsTerminal(os.Stdin.Fd()) {
		t.Skip("stdin is a terminal")
	}
	for name, run := range map[string]func(adContext, []string) error{
		"user disable": adUserDisable, "user delete": adUserDelete, "group delete": adGroupDelete,
	} {
		err := run(adContext{}, []string{"jdoe"})
		if err == nil || !strings.Contains(err.Error(), "--yes") {
			t.Errorf("%s: err = %v, want a refusal mentioning --yes", name, err)
		}
	}
}
