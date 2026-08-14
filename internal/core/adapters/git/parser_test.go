package git

import (
	"strings"
	"testing"
)

func TestParseTodo_BasicValidInput(t *testing.T) {
	input := `Task One
Update one
[DONE] completed`

	result, err := ParseTodo(input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(result) == 0 {
		t.Fatal("expected at least one task")
	}

	ids := result.IDs()
	task := result[ids[0]]
	if task.title != "Task One" {
		t.Errorf("expected title 'Task One', got %q", task.title)
	}
	if !task.finished {
		t.Error("expected task to be finished")
	}
}

func TestParseTodo_MultipleTasks(t *testing.T) {
	input := `Task One
Update one

Task Two
Update two

Task Three
Update three`

	result, err := ParseTodo(input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(result) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(result))
	}
}

func TestParseTodo_EmptyString(t *testing.T) {
	_, err := ParseTodo("")
	if err == nil {
		t.Fatal("expected error for empty string")
	}
}

func TestParseTodo_CategoryWithTasks(t *testing.T) {
	input := `********************************
Category One
********************************

Task One
Update one

    Subtask
    Child update

Task Two
Update two`

	result, err := ParseTodo(input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	for _, task := range result {
		if task.category != "Category One" {
			t.Errorf("expected category 'Category One', got %q for task %q", task.category, task.title)
		}
	}
}

func TestParseTodo_InconsistentIndentation(t *testing.T) {
	input := `Task One
  Not four spaces
    Four spaces`

	_, err := ParseTodo(input)
	if err == nil {
		t.Fatal("expected error for inconsistent indentation")
	}
}

func TestParseTodo_UnicodeAndEmojis(t *testing.T) {
	input := `≡ƒÜÇ Unicode Task ΓÇö Σ╕¡µûçµ╡ïΦ»ò
Subtask with emoji ≡ƒÄë`

	result, err := ParseTodo(input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(result) == 0 {
		t.Fatal("expected tasks")
	}
}

func TestParseTodo_CarriageReturns(t *testing.T) {
	input := "Task One\r\nUpdate one\r\n"

	result, err := ParseTodo(input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(result) == 0 {
		t.Fatal("expected at least one task")
	}
}

func TestParseTodo_UpdateLines(t *testing.T) {
	input := `Task with updates
Update 1
Update 2
Update 3`

	result, err := ParseTodo(input)
	if err != nil {
		t.Fatalf("expected no error, %v", err)
	}

	ids := result.IDs()
	task := result[ids[0]]
	if len(task.updates) != 3 {
		t.Errorf("expected 3 updates, got %d", len(task.updates))
	}
}

func FuzzParseTodo(f *testing.F) {
	// Seed corpus: well-formed single todo
	f.Add("Sample Task\nUpdate one")

	// Malformed block: missing closing border (only opening, no matching closing)
	f.Add("************************************************************\nBroken Task\n    Has updates")

	// Inconsistent indentation
	f.Add("Task One\n    Level 1\n  Level 2")

	// Single task with no category
	f.Add("Naked Task\nUpdate one")

	// Empty string
	f.Add("")

	// Unicode and emojis
	f.Add("≡ƒÜÇ Unicode Task ΓÇö Σ╕¡µûçµ╡ïΦ»ò\n    Subtask with emoji ≡ƒÄë")
	f.Add("Emoji subtask ≡ƒÄë≡ƒÄè\n    Update ≡ƒÅü")

	// Very long line (over 10KB)
	longLine := strings.Repeat("A", 11*1024)
	f.Add(longLine)

	// Binary-like input
	f.Add("\x00\x01\x02\xff\xfe\xfd")
	f.Add("\x00\x80\xff")

	// Multiple empty lines between blocks
	f.Add("\n\n\n")

	// Single border line
	f.Add("************************************************************")

	// Block with only border and text, no closing border
	f.Add("************************************************************\nOrphan Task")

	// Deeply nested hierarchy
	f.Add("Root\n    Level 1\n        Level 2\n            Level 3\n                Level 4\n                    Level 5")

	// Multiple categories
	f.Add("Cat One\n    Task A\n\nCat Two\n    Task B")

	// Mixed finished and unfinished
	f.Add("Finished Task\n[DONE] done\n\nActive Task\n    Work in progress")

	// All whitespace
	f.Add("   \t  \n\n\t  ")

	// Repeated borders
	f.Add("************************************************************\n\n************************************************************")

	// Task title only with no closing
	f.Add("Title Only")

	// Unicode block separator
	f.Add("Task with \u2028 line break")

	// Zero-width characters
	f.Add("\u200b\u200c\u200dZero width\u200b")

	// Null bytes embedded in text
	f.Add("Null\x00byte task")

	// Single character task title
	f.Add("A\nUpdate one")

	// Task with trailing spaces and tabs
	f.Add("  Task with spaces  \t ")

	// Very deep nesting with 20 levels
	deepInput := strings.Repeat("        Level ", 20)
	f.Add(deepInput)

	// Repeated task titles
	f.Add("Same Title\n    Same Title again")

	// Category followed by no tasks
	f.Add("Empty Category\n************************************************************")

	f.Fuzz(func(t *testing.T, data string) {
		result, err := ParseTodo(data)

		if err != nil {
			return
		}

		if result == nil {
			t.Fatal("ParseTodo returned nil map without error")
		}

		for id, task := range result {
			if id == "" {
				t.Error("task ID should not be empty")
			}
			if len(task.parentTasks) > 0 && task.category == "" {
				t.Error("subtask should have category set")
			}
		}
	})
}
