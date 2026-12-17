package todo

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// ---------- helpers ----------

func task(id int, text string, done bool) Task {
	return Task{
		ID:      id,
		Text:    text,
		Done:    done,
		Created: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
	}
}

func list(tasks ...Task) TaskList {
	return TaskList{TaskList: tasks}
}

func ids(l TaskList) []int {
	out := make([]int, len(l.TaskList))
	for i, t := range l.TaskList {
		out[i] = t.ID
	}
	return out
}

func texts(l TaskList) []string {
	out := make([]string, len(l.TaskList))
	for i, t := range l.TaskList {
		out[i] = t.Text
	}
	return out
}

func dones(l TaskList) []bool {
	out := make([]bool, len(l.TaskList))
	for i, t := range l.TaskList {
		out[i] = t.Done
	}
	return out
}

// ---------- table runner ----------

type opCase struct {
	name           string
	initial        TaskList
	op             func(TaskList) (TaskList, error)
	wantIDs        []int
	wantTexts      []string // nil = skip check
	wantDones      []bool   // nil = skip check
	wantErr        bool
	wantErrContain string // "" = skip check
}

func runCases(t *testing.T, cases []opCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.op(tc.initial)

			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if tc.wantErrContain != "" && !strings.Contains(err.Error(), tc.wantErrContain) {
					t.Fatalf("error %q does not contain %q", err.Error(), tc.wantErrContain)
				}
				// Errors must never mutate the list.
				if !slices.Equal(ids(got), ids(tc.initial)) {
					t.Fatalf("list mutated on error: got IDs %v, initial %v", ids(got), ids(tc.initial))
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(ids(got), tc.wantIDs) {
				t.Errorf("IDs = %v, want %v", ids(got), tc.wantIDs)
			}
			if tc.wantTexts != nil && !slices.Equal(texts(got), tc.wantTexts) {
				t.Errorf("Texts = %v, want %v", texts(got), tc.wantTexts)
			}
			if tc.wantDones != nil && !slices.Equal(dones(got), tc.wantDones) {
				t.Errorf("Dones = %v, want %v", dones(got), tc.wantDones)
			}
		})
	}
}

// ---------- Add ----------

func TestAdd(t *testing.T) {
	runCases(t, []opCase{
		{
			name:      "add to empty",
			initial:   list(),
			op:        func(l TaskList) (TaskList, error) { return Add(l, "buy milk") },
			wantIDs:   []int{1},
			wantTexts: []string{"buy milk"},
			wantDones: []bool{false},
		},
		{
			name:      "add to non-empty",
			initial:   list(task(1, "first", false), task(2, "second", false)),
			op:        func(l TaskList) (TaskList, error) { return Add(l, "third") },
			wantIDs:   []int{1, 2, 3},
			wantTexts: []string{"first", "second", "third"},
			wantDones: []bool{false, false, false},
		},
		{
			name:      "add after gap uses max+1",
			initial:   list(task(1, "one", false), task(3, "three", false)),
			op:        func(l TaskList) (TaskList, error) { return Add(l, "four") },
			wantIDs:   []int{1, 3, 4},
			wantTexts: []string{"one", "three", "four"},
			wantDones: []bool{false, false, false},
		},
		{
			name:    "empty text rejected",
			initial: list(task(1, "keep me", false)),
			op:      func(l TaskList) (TaskList, error) { return Add(l, "") },
			wantErr: true,
		},
		{
			name:    "whitespace-only text rejected",
			initial: list(task(1, "keep me", false)),
			op:      func(l TaskList) (TaskList, error) { return Add(l, "   \t ") },
			wantErr: true,
		},
	})
}

func TestAddSetsCreated(t *testing.T) {
	before := time.Now().Add(-time.Second)
	got, err := Add(list(), "first")
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if len(got.TaskList) != 1 {
		t.Fatalf("len = %d, want 1", len(got.TaskList))
	}
	c := got.TaskList[0].Created
	if c.IsZero() {
		t.Fatal("Created is zero")
	}
	if c.Before(before) || c.After(time.Now().Add(time.Second)) {
		t.Fatalf("Created %v is not around now", c)
	}
}

// ---------- MarkDone ----------

func TestMarkDone(t *testing.T) {
	runCases(t, []opCase{
		{
			name:      "marks the right task",
			initial:   list(task(1, "one", false), task(2, "two", false), task(3, "three", false)),
			op:        func(l TaskList) (TaskList, error) { return MarkDone(l, 2) },
			wantIDs:   []int{1, 2, 3},
			wantDones: []bool{false, true, false},
		},
		{
			name:      "marks first task",
			initial:   list(task(1, "one", false), task(2, "two", false)),
			op:        func(l TaskList) (TaskList, error) { return MarkDone(l, 1) },
			wantIDs:   []int{1, 2},
			wantDones: []bool{true, false},
		},
		{
			name:           "missing id",
			initial:        list(task(1, "one", false)),
			op:             func(l TaskList) (TaskList, error) { return MarkDone(l, 99) },
			wantErr:        true,
			wantErrContain: "99",
		},
		{
			name:    "id zero",
			initial: list(task(1, "one", false)),
			op:      func(l TaskList) (TaskList, error) { return MarkDone(l, 0) },
			wantErr: true,
		},
		{
			name:    "negative id",
			initial: list(task(1, "one", false)),
			op:      func(l TaskList) (TaskList, error) { return MarkDone(l, -3) },
			wantErr: true,
		},
		{
			// If you chose "already done is an error", set wantErr: true instead.
			name:      "already done is idempotent",
			initial:   list(task(2, "two", true)),
			op:        func(l TaskList) (TaskList, error) { return MarkDone(l, 2) },
			wantIDs:   []int{2},
			wantDones: []bool{true},
		},
	})
}

// ---------- Remove ----------

func TestRemove(t *testing.T) {
	runCases(t, []opCase{
		{
			name:      "removes middle preserving order",
			initial:   list(task(1, "one", false), task(2, "two", true), task(3, "three", false)),
			op:        func(l TaskList) (TaskList, error) { return Remove(l, 2) },
			wantIDs:   []int{1, 3},
			wantTexts: []string{"one", "three"},
			wantDones: []bool{false, false},
		},
		{
			name:      "removes first",
			initial:   list(task(1, "one", false), task(2, "two", false)),
			op:        func(l TaskList) (TaskList, error) { return Remove(l, 1) },
			wantIDs:   []int{2},
			wantTexts: []string{"two"},
		},
		{
			name:      "removes last",
			initial:   list(task(1, "one", false), task(2, "two", false)),
			op:        func(l TaskList) (TaskList, error) { return Remove(l, 2) },
			wantIDs:   []int{1},
			wantTexts: []string{"one"},
		},
		{
			name:    "removes only element",
			initial: list(task(1, "only", false)),
			op:      func(l TaskList) (TaskList, error) { return Remove(l, 1) },
			wantIDs: []int{},
		},
		{
			name:           "missing id",
			initial:        list(task(1, "one", false)),
			op:             func(l TaskList) (TaskList, error) { return Remove(l, 99) },
			wantErr:        true,
			wantErrContain: "99",
		},
		{
			name:    "id zero",
			initial: list(task(1, "one", false)),
			op:      func(l TaskList) (TaskList, error) { return Remove(l, 0) },
			wantErr: true,
		},
		{
			name:    "negative id",
			initial: list(task(1, "one", false)),
			op:      func(l TaskList) (TaskList, error) { return Remove(l, -1) },
			wantErr: true,
		},
	})
}
