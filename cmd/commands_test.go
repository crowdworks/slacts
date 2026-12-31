package cmd

import (
	"slices"
	"testing"
)

func TestSlackCountArgs(t *testing.T) {
	count, _, err := RootCmd.Find([]string{"slack", "count"})
	if err != nil || count.Name() != "count" {
		t.Fatalf("find slack count: %v", err)
	}
	for _, args := range [][]string{nil, {"in:#general hello"}, {"one", "two"}} {
		if err := count.ValidateArgs(args); (err == nil) != (len(args) == 1) {
			t.Errorf("count %q: %v", args, err)
		}
	}
}

func TestTaskFileFlag(t *testing.T) {
	for _, args := range [][]string{nil, {"-f", "tasks.yml"}, {"--file=tasks.yml"}} {
		cmd := newTaskCmd()
		if err := cmd.ParseFlags(args); err != nil {
			t.Fatal(err)
		}
		if err := cmd.PreRunE(cmd, nil); (err == nil) != (len(args) > 0) {
			t.Errorf("task %q: %v", args, err)
		}
	}
}

func TestTaskFilterNames(t *testing.T) {
	for input, want := range map[string][]string{
		"": nil, "  ": nil, "one": {"one"}, "one,two": {"one", "two"},
	} {
		filter := taskFilter{namesStr: input}
		if got := filter.names(); !slices.Equal(got, want) {
			t.Errorf("names(%q) = %q, want %q", input, got, want)
		}
	}
}
