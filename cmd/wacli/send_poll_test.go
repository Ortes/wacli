package main

import (
	"reflect"
	"testing"
)

func TestValidatePollOptionsRequiresQuestion(t *testing.T) {
	if _, _, err := validatePollOptions("", []string{"a", "b"}, 1); err == nil {
		t.Fatal("expected error for empty question")
	}
}

func TestValidatePollOptionsTrimsQuestion(t *testing.T) {
	q, _, err := validatePollOptions("  Pizza?  ", []string{"Yes", "No"}, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q != "Pizza?" {
		t.Fatalf("question = %q, want %q", q, "Pizza?")
	}
}

func TestValidatePollOptionsTrimsAndRejectsDuplicates(t *testing.T) {
	if _, _, err := validatePollOptions("Q?", []string{"Yes", "  Yes  "}, 1); err == nil {
		t.Fatal("expected duplicate option error")
	}
	_, cleaned, err := validatePollOptions("Q?", []string{" Yes ", "No", ""}, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(cleaned, []string{"Yes", "No"}) {
		t.Fatalf("cleaned = %v", cleaned)
	}
}

func TestValidatePollOptionsBoundsCheck(t *testing.T) {
	if _, _, err := validatePollOptions("Q?", []string{"a"}, 1); err == nil {
		t.Fatal("expected error for <2 options")
	}
	tooMany := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13"}
	if _, _, err := validatePollOptions("Q?", tooMany, 1); err == nil {
		t.Fatal("expected error for >12 options")
	}
}

func TestValidatePollOptionsMultiBounds(t *testing.T) {
	if _, _, err := validatePollOptions("Q?", []string{"a", "b"}, 0); err == nil {
		t.Fatal("expected error for multi=0")
	}
	if _, _, err := validatePollOptions("Q?", []string{"a", "b"}, 3); err == nil {
		t.Fatal("expected error for multi > options")
	}
	if _, _, err := validatePollOptions("Q?", []string{"a", "b", "c"}, 2); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRequirePollOptionsExist(t *testing.T) {
	if err := requirePollOptionsExist([]string{"Yes", "No"}, []string{"Yes"}); err != nil {
		t.Fatalf("expected ok: %v", err)
	}
	if err := requirePollOptionsExist([]string{"Yes", "No"}, []string{"Maybe"}); err == nil {
		t.Fatal("expected error for unknown option")
	}
}

func TestCleanVoteOptionsDedupAndTrim(t *testing.T) {
	cleaned, err := cleanVoteOptions([]string{"  A ", "B", "A", ""})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(cleaned, []string{"A", "B"}) {
		t.Fatalf("cleaned = %v", cleaned)
	}
	if _, err := cleanVoteOptions(nil); err == nil {
		t.Fatal("expected error for empty options")
	}
}
