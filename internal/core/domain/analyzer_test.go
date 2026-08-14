package domain

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"
	"time"
)

func makeRandomTask(r *rand.Rand, baseDate time.Time) Task {
	id := TaskId(fmt.Sprintf("task-%d", r.Int()))
	title := fmt.Sprintf("Task %d", r.Int())
	category := fmt.Sprintf("cat-%d", r.Int()%5)

	numUpdates := r.Int() % 10
	updates := make([]string, numUpdates)
	for i := range updates {
		updates[i] = fmt.Sprintf("update-%d", i)
	}

	durationDays := r.IntN(365)
	startDate := baseDate.AddDate(0, 0, -r.IntN(730))
	finished := r.Float64() > 0.5
	var endDate time.Time
	if finished {
		endDate = startDate.AddDate(0, 0, durationDays)
	}

	return Task{
		Id:          id,
		Title:       title,
		Updates:     updates,
		Finished:    finished,
		Category:    category,
		ParentTasks: nil,
		StartDate:   startDate,
		EndDate:     endDate,
	}
}

func makeRandomTasks(r *rand.Rand, n int, baseDate time.Time) []Task {
	tasks := make([]Task, n)
	for i := range tasks {
		tasks[i] = makeRandomTask(r, baseDate)
	}
	return tasks
}

func FuzzGetTaskStats(f *testing.F) {
	r := rand.New(rand.NewPCG(42, 99))
	baseDate := time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)

	var b []byte

	zeroTasks := []Task{}
	b, _ = json.Marshal(zeroTasks)
	f.Add(b, uint64(0), baseDate.Unix())

	singleTask := []Task{makeRandomTask(r, baseDate)}
	b, _ = json.Marshal(singleTask)
	f.Add(b, uint64(42), baseDate.Unix())

	fiveTasks := makeRandomTasks(r, 5, baseDate)
	b, _ = json.Marshal(fiveTasks)
	f.Add(b, uint64(99), baseDate.Unix())

	f.Fuzz(func(t *testing.T, tasksBytes []byte, seedSeed uint64, endUnix int64) {
		var tasks []Task
		if err := json.Unmarshal(tasksBytes, &tasks); err != nil {
			t.Skip()
			return
		}

		r := rand.New(rand.NewPCG(seedSeed, 12345))

		maxTasks := 200
		if len(tasks) > maxTasks {
			tasks = tasks[:maxTasks]
		}

		endDate := time.Unix(endUnix, 0).UTC()
		if endDate.IsZero() || endDate.Unix() == 0 {
			endDate = baseDate.AddDate(0, 0, r.IntN(30))
		}

		stats := getTaskStats(tasks, endDate)

		if stats.TotalTasks != len(tasks) {
			t.Errorf("expected TotalTasks=%d, got %d", len(tasks), stats.TotalTasks)
		}

		if len(tasks) > 0 {
			taskIds := make(map[TaskId]bool)
			for _, task := range tasks {
				taskIds[task.Id] = true
			}
			if !taskIds[stats.LongestTaskId] {
				t.Errorf("LongestTaskId %q not in tasks", stats.LongestTaskId)
			}
			if !taskIds[stats.MostActiveTaskId] {
				t.Errorf("MostActiveTaskId %q not in tasks", stats.MostActiveTaskId)
			}
		}

		if stats.TotalTasks > 0 {
			if stats.AverageTaskDuration < 0 {
				t.Errorf("negative AverageTaskDuration: %d", stats.AverageTaskDuration)
			}
			if stats.MedianTaskDuration < 0 {
				t.Errorf("negative MedianTaskDuration: %d", stats.MedianTaskDuration)
			}
		}
	})
}

func FuzzGetTasksByMinDays(f *testing.F) {
	r := rand.New(rand.NewPCG(42, 99))
	baseDate := time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)

	zeroValTasks := []Task{{}}
	b, _ := json.Marshal(zeroValTasks)
	f.Add(b, int32(0))

	zeroTasks := []Task{}
	b, _ = json.Marshal(zeroTasks)
	f.Add(b, int32(0))

	singleTask := []Task{makeRandomTask(r, baseDate)}
	b, _ = json.Marshal(singleTask)
	f.Add(b, int32(0))

	fiveTasks := makeRandomTasks(r, 5, baseDate)
	b, _ = json.Marshal(fiveTasks)
	f.Add(b, int32(30))

	f.Fuzz(func(t *testing.T, tasksBytes []byte, minDays int32) {
		var tasks []Task
		if err := json.Unmarshal(tasksBytes, &tasks); err != nil {
			t.Skip()
			return
		}

		maxTasks := 200
		if len(tasks) > maxTasks {
			tasks = tasks[:maxTasks]
		}

		filtered, err := getTasksByMinDays(tasks, int(minDays))

		if minDays < 0 && err == nil {
			t.Error("expected error for negative minDays")
		}

		if minDays >= 0 && err != nil {
			t.Errorf("unexpected error for minDays=%d: %v", minDays, err)
		}

		if filtered != nil {
			if minDays > 0 {
				for _, task := range filtered {
					if task.StartDate.IsZero() && task.EndDate.IsZero() && !task.Finished {
						t.Error("filtered task has zero StartDate, zero EndDate, and not finished")
					}
				}
			}

			if minDays == 0 && err == nil {
				if len(filtered) != len(tasks) {
					t.Errorf("expected %d tasks for minDays=0, got %d", len(tasks), len(filtered))
				}
			}

			if minDays > 0 {
				for _, task := range filtered {
					if task.EndDate.IsZero() {
						t.Error("filtered task has zero EndDate with minDays>0")
					}
				}
			}
		}
	})
}

func FuzzGetTaskInfoBetween(f *testing.F) {
	r := rand.New(rand.NewPCG(42, 99))
	baseDate := time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)

	zeroValTasks := []Task{{}}
	b, _ := json.Marshal(zeroValTasks)
	f.Add(b, baseDate.Unix(), int32(0))

	zeroTasks := []Task{}
	b, _ = json.Marshal(zeroTasks)
	f.Add(b, baseDate.Unix(), int32(0))

	singleTask := []Task{makeRandomTask(r, baseDate)}
	b, _ = json.Marshal(singleTask)
	f.Add(b, baseDate.Unix(), int32(0))

	fiveTasks := makeRandomTasks(r, 5, baseDate)
	b, _ = json.Marshal(fiveTasks)
	f.Add(b, baseDate.Unix(), int32(7))

	f.Fuzz(func(t *testing.T, tasksBytes []byte, endUnix int64, minDays int32) {
		var tasks []Task
		if err := json.Unmarshal(tasksBytes, &tasks); err != nil {
			t.Skip()
			return
		}

		maxTasks := 200
		if len(tasks) > maxTasks {
			tasks = tasks[:maxTasks]
		}

		endDate := time.Unix(endUnix, 0).UTC()

		info, err := GetTaskInfoBetween(tasks, endDate, int(minDays))

		if minDays < 0 && err == nil {
			t.Error("expected error for negative minDays")
		}

		if err != nil {
			return
		}

		if info.Stats.TotalTasks != len(info.Tasks) {
			t.Errorf("Stats.TotalTasks(%d) != len(Tasks)(%d)", info.Stats.TotalTasks, len(info.Tasks))
		}

		if info.Stats.TotalTasks > 0 {
			taskIds := make(map[TaskId]bool)
			for _, task := range info.Tasks {
				taskIds[task.Id] = true
			}
			if !taskIds[info.Stats.LongestTaskId] {
				t.Errorf("LongestTaskId %q not in tasks", info.Stats.LongestTaskId)
			}
			if !taskIds[info.Stats.MostActiveTaskId] {
				t.Errorf("MostActiveTaskId %q not in tasks", info.Stats.MostActiveTaskId)
			}
		}

		for _, task := range info.Tasks {
			if minDays > 0 && task.StartDate.IsZero() && task.EndDate.IsZero() && !task.Finished {
				t.Error("task has zero StartDate, zero EndDate, and not finished")
			}
		}
	})
}

func FuzzGetFinishedTaskInfoBetween(f *testing.F) {
	r := rand.New(rand.NewPCG(42, 99))
	baseDate := time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)

	zeroValTasks := []Task{{}}
	b, _ := json.Marshal(zeroValTasks)
	f.Add(b, baseDate.Unix(), int32(0))

	zeroTasks := []Task{}
	b, _ = json.Marshal(zeroTasks)
	f.Add(b, baseDate.Unix(), int32(0))

	singleTask := []Task{makeRandomTask(r, baseDate)}
	b, _ = json.Marshal(singleTask)
	f.Add(b, baseDate.Unix(), int32(0))

	fiveTasks := makeRandomTasks(r, 5, baseDate)
	b, _ = json.Marshal(fiveTasks)
	f.Add(b, baseDate.Unix(), int32(7))

	f.Fuzz(func(t *testing.T, tasksBytes []byte, endUnix int64, minDays int32) {
		var tasks []Task
		if err := json.Unmarshal(tasksBytes, &tasks); err != nil {
			t.Skip()
			return
		}

		maxTasks := 200
		if len(tasks) > maxTasks {
			tasks = tasks[:maxTasks]
		}

		endDate := time.Unix(endUnix, 0).UTC()

		info, err := GetFinishedTaskInfoBetween(tasks, endDate, int(minDays))

		if minDays < 0 && err == nil {
			t.Error("expected error for negative minDays")
		}

		if err != nil {
			return
		}

		if info.Stats.TotalTasks != len(info.Tasks) {
			t.Errorf("Stats.TotalTasks(%d) != len(Tasks)(%d)", info.Stats.TotalTasks, len(info.Tasks))
		}

		for _, task := range info.Tasks {
			if !task.Finished {
				t.Error("non-finished task in finished result set")
			}
			if task.EndDate.IsZero() {
				t.Error("finished task has zero EndDate")
			}
		}

		if info.Stats.TotalTasks > 0 && len(info.Tasks) == 0 {
			t.Error("Stats reports tasks but Tasks slice is empty")
		}
	})
}

func FuzzGetAbandonedTaskInfoBetween(f *testing.F) {
	r := rand.New(rand.NewPCG(42, 99))
	baseDate := time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)

	zeroValTasks := []Task{{}}
	b, _ := json.Marshal(zeroValTasks)
	f.Add(b, baseDate.Unix(), int32(0))

	zeroTasks := []Task{}
	b, _ = json.Marshal(zeroTasks)
	f.Add(b, baseDate.Unix(), int32(0))

	singleTask := []Task{makeRandomTask(r, baseDate)}
	b, _ = json.Marshal(singleTask)
	f.Add(b, baseDate.Unix(), int32(0))

	fiveTasks := makeRandomTasks(r, 5, baseDate)
	b, _ = json.Marshal(fiveTasks)
	f.Add(b, baseDate.Unix(), int32(7))

	f.Fuzz(func(t *testing.T, tasksBytes []byte, endUnix int64, minDays int32) {
		var tasks []Task
		if err := json.Unmarshal(tasksBytes, &tasks); err != nil {
			t.Skip()
			return
		}

		maxTasks := 200
		if len(tasks) > maxTasks {
			tasks = tasks[:maxTasks]
		}

		endDate := time.Unix(endUnix, 0).UTC()

		info, err := GetAbandonedTaskInfoBetween(tasks, endDate, int(minDays))

		if minDays < 0 && err == nil {
			t.Error("expected error for negative minDays")
		}

		if err != nil {
			return
		}

		if info.Stats.TotalTasks != len(info.Tasks) {
			t.Errorf("Stats.TotalTasks(%d) != len(Tasks)(%d)", info.Stats.TotalTasks, len(info.Tasks))
		}

		for _, task := range info.Tasks {
			if task.Finished {
				t.Error("finished task in abandoned result set")
			}
			if task.EndDate.IsZero() {
				t.Error("abandoned task has zero EndDate")
			}
		}

		if info.Stats.TotalTasks > 0 && len(info.Tasks) == 0 {
			t.Error("Stats reports tasks but Tasks slice is empty")
		}
	})
}
