package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tarun-sri-sai/knotwork/internal/core/domain"
)

type fuzzMockRepo struct{}

func (f *fuzzMockRepo) ParseDate(dateStr string) (time.Time, error) {
	if dateStr == "" {
		return time.Time{}, nil
	}
	return time.Parse("2006-01-02", dateStr)
}

func (f *fuzzMockRepo) GetTasksBetween(startDateStr, endDateStr string) ([]domain.Task, error) {
	startDate, err := f.ParseDate(startDateStr)
	if err != nil {
		return nil, fmt.Errorf("parse start date: %w", err)
	}
	endDate, err := f.ParseDate(endDateStr)
	if err != nil {
		return nil, fmt.Errorf("parse end date: %w", err)
	}

	if startDate.IsZero() && endDate.IsZero() {
		return []domain.Task{}, nil
	}

	if !startDate.IsZero() && !endDate.IsZero() && startDate.After(endDate) {
		return []domain.Task{}, nil
	}

	return []domain.Task{
		{
			Id:          domain.TaskId("fuzz-task-1"),
			Title:       "Fuzz test task",
			Updates:     []string{"update 1"},
			Finished:    true,
			Category:    "test",
			ParentTasks: []string{},
			StartDate:   time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
			EndDate:     time.Date(2024, 7, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			Id:          domain.TaskId("fuzz-task-2"),
			Title:       "Another fuzz task",
			Updates:     []string{"update 1", "update 2"},
			Finished:    false,
			Category:    "test",
			ParentTasks: []string{},
			StartDate:   time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC),
			EndDate:     time.Date(2024, 5, 10, 0, 0, 0, 0, time.UTC),
		},
	}, nil
}

func TestFuzzTodosInputTypes(t *testing.T) {
	core = &Core{repository: &fuzzMockRepo{}}

	testCases := []struct {
		name    string
		input   TodosInput
		wantErr bool
	}{
		{
			name: "valid inputs",
			input: TodosInput{
				StartDate: "2024-01-01",
				EndDate:   "2024-12-31",
				MinDays:   5,
				Type:      "finished",
			},
			wantErr: false,
		},
		{
			name: "empty end date",
			input: TodosInput{
				StartDate: "2024-01-01",
				EndDate:   "",
				MinDays:   5,
				Type:      "finished",
			},
			wantErr: false,
		},
		{
			name: "zero min days",
			input: TodosInput{
				StartDate: "2024-01-01",
				EndDate:   "2024-12-31",
				MinDays:   0,
				Type:      "finished",
			},
			wantErr: false,
		},
		{
			name: "all type",
			input: TodosInput{
				StartDate: "2024-01-01",
				EndDate:   "2024-12-31",
				Type:      "",
			},
			wantErr: false,
		},
		{
			name: "abandoned type",
			input: TodosInput{
				StartDate: "2024-01-01",
				EndDate:   "2024-12-31",
				Type:      "abandoned",
			},
			wantErr: false,
		},
		{
			name:    "invalid date format",
			input:   TodosInput{StartDate: "2024/01/01", EndDate: "2024-12-31"},
			wantErr: true,
		},
		{
			name:    "invalid month",
			input:   TodosInput{StartDate: "2024-13-01", EndDate: "2024-12-31"},
			wantErr: true,
		},
		{
			name:    "negative min days",
			input:   TodosInput{StartDate: "2024-01-01", EndDate: "2024-12-31", MinDays: -1},
			wantErr: true,
		},
		{
			name:    "unknown task type",
			input:   TodosInput{StartDate: "2024-01-01", EndDate: "2024-12-31", Type: "banana"},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Todos(tc.input)
			if (err != nil) != tc.wantErr {
				t.Errorf("Todos(%+v) error = %v, wantErr = %v", tc.input, err, tc.wantErr)
			}
		})
	}
}

func FuzzTodos(f *testing.F) {
	seedInputs := []TodosInput{
		{"2024-01-01", "2024-12-31", 5, "finished"},
		{"2024-01-01", "", 0, ""},
		{"2024-06-01", "2024-06-30", 0, "abandoned"},
		{"2024-01-01", "2024-12-31", -100, "finished"},
	}

	for _, si := range seedInputs {
		f.Add(si.StartDate, si.EndDate, si.MinDays, si.Type)
	}

	invalidDates := []string{"not-a-date", "2024-13-01", "2024/01/01", "01-01-2024", "2024-00-01", "2024-01-32", "20x4-01-01", ""}
	invalidTypes := []string{"banana", "≡ƒìî", "unknown", "INVALID", "finished!", "abandoned_"}
	longStrings := strings.Repeat("a", 10000)

	for _, d := range invalidDates {
		f.Add(d, "2024-12-31", 5, "finished")
	}

	for _, d := range invalidDates {
		f.Add("2024-01-01", d, 5, "finished")
	}

	for _, tp := range invalidTypes {
		f.Add("2024-01-01", "2024-12-31", 5, tp)
	}

	f.Add(longStrings, longStrings, 0, "")
	f.Add("", "", -999, "")
	f.Add("2024-01-01", "2024-12-31", 0, "")
	f.Add("2024-01-01", "2024-12-31", -999, "finished")

	core = &Core{repository: &fuzzMockRepo{}}

	f.Fuzz(func(t *testing.T, startDateStr, endDateStr string, minDays int, taskType string) {
		input := TodosInput{
			StartDate: startDateStr,
			EndDate:   endDateStr,
			MinDays:   minDays,
			Type:      taskType,
		}

		output, err := Todos(input)

		taskTypeValid := taskType == "" || taskType == "finished" || taskType == "abandoned"

		if !taskTypeValid {
			if err == nil {
				t.Errorf("expected error for unknown task type %q, got output: %+v", taskType, output)
			}
			return
		}

		_, startErr := core.repository.ParseDate(startDateStr)
		_, endErr := core.repository.ParseDate(endDateStr)

		if startErr != nil || endErr != nil {
			if err == nil {
				t.Errorf("expected error for invalid date, got output: %+v", output)
			}
			return
		}

		if minDays < 0 {
			if err == nil {
				t.Errorf("expected error for negative minDays=%d, got output: %+v", minDays, output)
			}
		}

		if err != nil {
			errStr := err.Error()
			if len(errStr) == 0 {
				t.Error("error message is empty")
			}
		}

		if err == nil && len(output.TaskInfo.Tasks) > 0 {
			for _, task := range output.TaskInfo.Tasks {
				if len(string(task.Id)) == 0 {
					t.Error("task ID is empty")
				}
			}
		}
	})
}
