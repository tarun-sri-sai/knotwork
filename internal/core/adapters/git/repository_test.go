package git

import (
	"encoding/binary"
	"fmt"
	"math/rand"
	"sort"
	"testing"
	"time"

	"github.com/tarun-sri-sai/knotwork/internal/core/domain"
)

type mockCommit struct {
	date  time.Time
	tasks []mockTask
}

type mockTask struct {
	taskID     string
	title      string
	category   string
	updates    []string
	finished   bool
	parentTasks []string
}

type mockRepo struct {
	history []mockCommit
}

func newMockRepo(commits []mockCommit) *mockRepo {
	sort.Slice(commits, func(i, j int) bool {
		return commits[i].date.Before(commits[j].date)
	})
	return &mockRepo{history: commits}
}

func (r *mockRepo) ParseDate(dateStr string) (time.Time, error) {
	if dateStr == "" {
		return time.Time{}, nil
	}
	return time.Parse("2006-01-02", dateStr)
}

func (r *mockRepo) GetTasksBetween(startDateStr, endDateStr string) ([]domain.Task, error) {
	startDate, err := r.ParseDate(startDateStr)
	if err != nil {
		return nil, fmt.Errorf("parse start date: %w", err)
	}
	endDate, err := r.ParseDate(endDateStr)
	if err != nil {
		return nil, fmt.Errorf("parse end date: %w", err)
	}

	var filtered []mockCommit
	for _, c := range r.history {
		if !c.date.Before(startDate) && !c.date.After(endDate) {
			filtered = append(filtered, c)
		}
	}

	tasks := make(map[domain.TaskId]domain.Task)

	for _, commit := range filtered {
		commitDate := commit.date
		currTasks := make(map[domain.TaskId]bool)
		for _, t := range commit.tasks {
			currTasks[domain.TaskId(t.taskID)] = true
		}

		for _, mTask := range commit.tasks {
			taskID := domain.TaskId(mTask.taskID)

			if existing, exists := tasks[taskID]; exists && !existing.EndDate.IsZero() {
				tasks[taskID] = domain.Task{
					Id:          taskID,
					Title:       existing.Title,
					Updates:     mTask.updates,
					Finished:    mTask.finished,
					Category:    mTask.category,
					ParentTasks: mTask.parentTasks,
					StartDate:   existing.StartDate,
					EndDate:     existing.EndDate,
				}
				continue
			}

			if _, exists := tasks[taskID]; !exists {
				tasks[taskID] = domain.Task{
					Id:          taskID,
					Title:       mTask.title,
					Updates:     mTask.updates,
					Finished:    mTask.finished,
					Category:    mTask.category,
					ParentTasks: mTask.parentTasks,
					StartDate:   commitDate,
				}
			} else {
				existing := tasks[taskID]
				tasks[taskID] = domain.Task{
					Id:          taskID,
					Title:       mTask.title,
					Updates:     mTask.updates,
					Finished:    mTask.finished,
					Category:    mTask.category,
					ParentTasks: mTask.parentTasks,
					StartDate:   existing.StartDate,
					EndDate:     existing.EndDate,
				}
			}

			if mTask.finished {
				t := tasks[taskID]
				t.EndDate = commitDate
				tasks[taskID] = t
			}
		}

		for taskID, task := range tasks {
			if !currTasks[taskID] && !task.Finished && task.EndDate.IsZero() {
				task.EndDate = commitDate
				tasks[taskID] = task
			}
		}
	}

	result := make([]domain.Task, 0, len(tasks))
	for _, td := range tasks {
		result = append(result, td)
	}

	return result, nil
}

func generateRandomTasks(r *rand.Rand) []mockCommit {
	numCommits := r.Intn(20) + 1

	baseDate := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	commits := make([]mockCommit, 0, numCommits)

	taskTitles := []string{"Implement parser", "Add tests", "Fix bug", "Refactor code", "Update docs"}
	categories := []string{"engineering", "design", "ops", "research"}

	for i := 0; i < numCommits; i++ {
		date := baseDate.AddDate(0, 0, i*r.Intn(30)+1)
		numTasks := r.Intn(5)
		if numTasks == 0 {
			numTasks = 1
		}

		taskList := make([]mockTask, 0, numTasks)
		for j := 0; j < numTasks; j++ {
			taskList = append(taskList, mockTask{
				taskID:     fmt.Sprintf("task-%d", j),
				title:      taskTitles[r.Intn(len(taskTitles))],
				category:   categories[r.Intn(len(categories))],
				updates:    []string{fmt.Sprintf("update %d", j)},
				finished:   r.Float64() < 0.3,
				parentTasks: []string{},
			})
		}

		commits = append(commits, mockCommit{date: date, tasks: taskList})
	}

	return commits
}

func encodeHistory(commits []mockCommit) []byte {
	if len(commits) == 0 {
		return []byte{}
	}

	var buf []byte
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(commits)))

	for _, c := range commits {
		dayOffset := int(c.date.Sub(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).UTC()) / (24 * time.Hour))
		buf = binary.BigEndian.AppendUint32(buf, uint32(dayOffset))

		buf = binary.BigEndian.AppendUint32(buf, uint32(len(c.tasks)))
		for _, t := range c.tasks {
			buf = append(buf, []byte(t.taskID)...)
			buf = append(buf, 0x01)
			buf = append(buf, []byte(t.title)...)
			buf = append(buf, 0x01)
			buf = append(buf, []byte(t.category)...)
			buf = append(buf, 0x01)
			buf = binary.BigEndian.AppendUint32(buf, uint32(len(t.updates)))
			for _, u := range t.updates {
				buf = append(buf, []byte(u)...)
				buf = append(buf, 0x02)
			}
			if t.finished {
				buf = append(buf, 0x01)
			} else {
				buf = append(buf, 0x00)
			}
			buf = binary.BigEndian.AppendUint32(buf, uint32(len(t.parentTasks)))
			for _, p := range t.parentTasks {
				buf = append(buf, []byte(p)...)
				buf = append(buf, 0x02)
			}
		}
	}

	return buf
}

func decodeHistory(data []byte) []mockCommit {
	if len(data) == 0 {
		return nil
	}

	pos := 0
	if pos+4 > len(data) {
		return nil
	}
	numCommits := minInt(int(binary.BigEndian.Uint32(data[pos:])), 100)
	pos += 4

	baseDate := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	commits := make([]mockCommit, 0, numCommits)

	for i := 0; i < numCommits; i++ {
		if pos+4 > len(data) {
			return nil
		}
		dayOffset := minInt(int(binary.BigEndian.Uint32(data[pos:])), 365*100)
		pos += 4
		date := baseDate.AddDate(0, 0, dayOffset)

		if pos+4 > len(data) {
			return nil
		}
		numTasks := minInt(int(binary.BigEndian.Uint32(data[pos:])), 100)
		pos += 4

		taskList := make([]mockTask, 0, numTasks)
		for j := 0; j < numTasks; j++ {
			if pos >= len(data) {
				return nil
			}
			endIdx := bytesUntil(data, pos, 0x01)
			taskID := string(data[pos:endIdx])
			pos = endIdx + 1

			if pos >= len(data) {
				return nil
			}
			endIdx = bytesUntil(data, pos, 0x01)
			title := string(data[pos:endIdx])
			pos = endIdx + 1

			if pos >= len(data) {
				return nil
			}
			endIdx = bytesUntil(data, pos, 0x01)
			category := string(data[pos:endIdx])
			pos = endIdx + 1

			if pos+4 > len(data) {
				return nil
			}
			numUpdates := minInt(int(binary.BigEndian.Uint32(data[pos:])), 100)
			pos += 4

			updates := make([]string, 0, numUpdates)
			for k := 0; k < numUpdates; k++ {
				endIdx = bytesUntil(data, pos, 0x02)
				if endIdx+1 > len(data) {
					return nil
				}
				updates = append(updates, string(data[pos:endIdx]))
				pos = endIdx + 1
			}

			if pos >= len(data) {
				return nil
			}
			finished := data[pos] == 0x01
			pos++

			if pos+4 > len(data) {
				return nil
			}
			numParents := minInt(int(binary.BigEndian.Uint32(data[pos:])), 100)
			pos += 4

			parentTasks := make([]string, 0, numParents)
			for k := 0; k < numParents; k++ {
				endIdx = bytesUntil(data, pos, 0x02)
				if endIdx+1 > len(data) {
					return nil
				}
				parentTasks = append(parentTasks, string(data[pos:endIdx]))
				pos = endIdx + 1
			}

			taskList = append(taskList, mockTask{
				taskID: taskID, title: title, category: category,
				updates: updates, finished: finished, parentTasks: parentTasks,
			})
		}

		commits = append(commits, mockCommit{date: date, tasks: taskList})
	}

	return commits
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func bytesUntil(data []byte, start int, sep byte) int {
	for i := start; i < len(data); i++ {
		if data[i] == sep {
			return i
		}
	}
	return len(data)
}

func FuzzGetTasksBetween(f *testing.F) {
	r := rand.New(rand.NewSource(42))

	seedCom := generateRandomTasks(r)
	if len(seedCom) > 0 {
		encoded := encodeHistory(seedCom)
		f.Add("2020-01-01", "2025-12-31", encoded)
	}

	f.Add("2020-01-01", "2025-12-31", []byte{})

	singleDate := generateRandomTasks(r)
	if len(singleDate) > 0 {
		d := singleDate[0].date.Format("2006-01-02")
		encoded := encodeHistory(singleDate)
		f.Add(d, d, encoded)
	}

	f.Fuzz(func(t *testing.T, startDateStr, endDateStr string, historyBytes []byte) {
		history := decodeHistory(historyBytes)
		mr := newMockRepo(history)

		tasks, err := mr.GetTasksBetween(startDateStr, endDateStr)
		if err != nil {
			return
		}

		startDate, err2 := mr.ParseDate(startDateStr)
		if err2 != nil {
			t.Fatalf("unexpected parse error: %v", err2)
		}

		endDate, err2 := mr.ParseDate(endDateStr)
		if err2 != nil {
			t.Fatalf("unexpected parse error: %v", err2)
		}

		for _, task := range tasks {
			if task.StartDate.After(endDate) || task.StartDate.Before(startDate) {
				t.Errorf("task %s start date %v outside range [%s, %s]",
					task.Id, task.StartDate, startDateStr, endDateStr)
			}
		}

		seen := make(map[domain.TaskId]bool)
		for _, task := range tasks {
			if seen[task.Id] {
				t.Errorf("duplicate task found: %s", task.Id)
			}
			seen[task.Id] = true
		}
	})
}
