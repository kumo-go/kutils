// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package timer

import (
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

type Timer interface {
	// Snapshot returns a read-only snapshot of all tasks, including their next execution times.
	// It is safe for concurrent use.
	Snapshot() []TaskDetail
	// Deprecated: Returns the internal map. Iterating over it without holding the lock may cause
	// data races. Use Snapshot() instead.
	FindCronList() map[string]*taskManager
	// AddTaskByFuncWithSecond adds a task using a function and a cron spec with second-level precision.
	AddTaskByFuncWithSecond(cronName string, spec string, fun func(), taskName string, option ...cron.Option) (cron.EntryID, error)
	// AddTaskByJobWithSeconds adds a task using a Job interface and a cron spec with second-level precision.
	AddTaskByJobWithSeconds(cronName string, spec string, job interface{ Run() }, taskName string, option ...cron.Option) (cron.EntryID, error)
	// AddTaskByFunc adds a task using a function.
	AddTaskByFunc(cronName string, spec string, task func(), taskName string, option ...cron.Option) (cron.EntryID, error)
	// AddTaskByJob adds a task using an interface that implements the Run method.
	AddTaskByJob(cronName string, spec string, job interface{ Run() }, taskName string, option ...cron.Option) (cron.EntryID, error)
	// FindCron finds the cron scheduler with the specified name. It may not exist.
	FindCron(cronName string) (*taskManager, bool)
	// StartCron starts the specified cron scheduler.
	StartCron(cronName string)
	// StopCron stops the specified cron scheduler.
	StopCron(cronName string)
	// FindTask finds a task with the specified name under the specified cron scheduler.
	FindTask(cronName string, taskName string) (*task, bool)
	// RemoveTask removes a task with the specified ID from the specified cron scheduler.
	RemoveTask(cronName string, id int)
	// RemoveTaskByName removes a task with the specified name from the specified cron scheduler.
	RemoveTaskByName(cronName string, taskName string)
	// Clear removes the specified cron scheduler and its tasks.
	Clear(cronName string)
	// Close stops all cron schedulers.
	Close()
}

type task struct {
	EntryID  cron.EntryID
	Spec     string
	TaskName string
}

type taskManager struct {
	corn  *cron.Cron
	tasks map[cron.EntryID]*task
}

// timer manages scheduled tasks.
type timer struct {
	cronList map[string]*taskManager
	sync.Mutex
}

// AddTaskByFunc adds a task using a function.
func (t *timer) AddTaskByFunc(cronName string, spec string, fun func(), taskName string, option ...cron.Option) (cron.EntryID, error) {
	t.Lock()
	defer t.Unlock()
	if _, ok := t.cronList[cronName]; !ok {
		tasks := make(map[cron.EntryID]*task)
		t.cronList[cronName] = &taskManager{
			corn:  cron.New(option...),
			tasks: tasks,
		}
	}
	id, err := t.cronList[cronName].corn.AddFunc(spec, fun)
	t.cronList[cronName].corn.Start()
	t.cronList[cronName].tasks[id] = &task{
		EntryID:  id,
		Spec:     spec,
		TaskName: taskName,
	}
	return id, err
}

// AddTaskByFuncWithSecond adds a task using a function and enables second-level precision.
func (t *timer) AddTaskByFuncWithSecond(cronName string, spec string, fun func(), taskName string, option ...cron.Option) (cron.EntryID, error) {
	t.Lock()
	defer t.Unlock()
	option = append(option, cron.WithSeconds())
	if _, ok := t.cronList[cronName]; !ok {
		tasks := make(map[cron.EntryID]*task)
		t.cronList[cronName] = &taskManager{
			corn:  cron.New(option...),
			tasks: tasks,
		}
	}
	id, err := t.cronList[cronName].corn.AddFunc(spec, fun)
	t.cronList[cronName].corn.Start()
	t.cronList[cronName].tasks[id] = &task{
		EntryID:  id,
		Spec:     spec,
		TaskName: taskName,
	}
	return id, err
}

// AddTaskByJob adds a task using a Job interface.
func (t *timer) AddTaskByJob(cronName string, spec string, job interface{ Run() }, taskName string, option ...cron.Option) (cron.EntryID, error) {
	t.Lock()
	defer t.Unlock()
	if _, ok := t.cronList[cronName]; !ok {
		tasks := make(map[cron.EntryID]*task)
		t.cronList[cronName] = &taskManager{
			corn:  cron.New(option...),
			tasks: tasks,
		}
	}
	id, err := t.cronList[cronName].corn.AddJob(spec, job)
	t.cronList[cronName].corn.Start()
	t.cronList[cronName].tasks[id] = &task{
		EntryID:  id,
		Spec:     spec,
		TaskName: taskName,
	}
	return id, err
}

// AddTaskByJobWithSeconds adds a task using a Job interface and enables second-level precision.
func (t *timer) AddTaskByJobWithSeconds(cronName string, spec string, job interface{ Run() }, taskName string, option ...cron.Option) (cron.EntryID, error) {
	t.Lock()
	defer t.Unlock()
	option = append(option, cron.WithSeconds())
	if _, ok := t.cronList[cronName]; !ok {
		tasks := make(map[cron.EntryID]*task)
		t.cronList[cronName] = &taskManager{
			corn:  cron.New(option...),
			tasks: tasks,
		}
	}
	id, err := t.cronList[cronName].corn.AddJob(spec, job)
	t.cronList[cronName].corn.Start()
	t.cronList[cronName].tasks[id] = &task{
		EntryID:  id,
		Spec:     spec,
		TaskName: taskName,
	}
	return id, err
}

// FindCron finds the cron scheduler with the specified name. It may not exist.
func (t *timer) FindCron(cronName string) (*taskManager, bool) {
	t.Lock()
	defer t.Unlock()
	v, ok := t.cronList[cronName]
	return v, ok
}

// FindTask finds a task with the specified name under the specified cron scheduler.
func (t *timer) FindTask(cronName string, taskName string) (*task, bool) {
	t.Lock()
	defer t.Unlock()
	v, ok := t.cronList[cronName]
	if !ok {
		return nil, ok
	}
	for _, t2 := range v.tasks {
		if t2.TaskName == taskName {
			return t2, true
		}
	}
	return nil, false
}

// FindCronList returns the list of all cron schedulers.
func (t *timer) FindCronList() map[string]*taskManager {
	t.Lock()
	defer t.Unlock()
	return t.cronList
}

// TaskDetail represents a read-only snapshot of a task.
// The snapshot is deep-copied while holding the lock and can be safely used outside it.
type TaskDetail struct {
	CronName string
	TaskName string
	Spec     string
	EntryID  int
	NextRun  time.Time
}

// Snapshot returns a read-only snapshot of all tasks across all cron schedulers,
// including their next execution times.
func (t *timer) Snapshot() []TaskDetail {
	t.Lock()
	defer t.Unlock()
	details := make([]TaskDetail, 0)
	for cronName, tm := range t.cronList {
		for id, tk := range tm.tasks {
			details = append(details, TaskDetail{
				CronName: cronName,
				TaskName: tk.TaskName,
				Spec:     tk.Spec,
				EntryID:  int(id),
				NextRun:  tm.corn.Entry(id).Next,
			})
		}
	}
	return details
}

// StartCron starts the specified cron scheduler.
func (t *timer) StartCron(cronName string) {
	t.Lock()
	defer t.Unlock()
	if v, ok := t.cronList[cronName]; ok {
		v.corn.Start()
	}
}

// StopCron stops the specified cron scheduler.
func (t *timer) StopCron(cronName string) {
	t.Lock()
	defer t.Unlock()
	if v, ok := t.cronList[cronName]; ok {
		v.corn.Stop()
	}
}

// RemoveTask removes a task with the specified ID from the specified cron scheduler.
func (t *timer) RemoveTask(cronName string, id int) {
	t.Lock()
	defer t.Unlock()
	if v, ok := t.cronList[cronName]; ok {
		v.corn.Remove(cron.EntryID(id))
		delete(v.tasks, cron.EntryID(id))
	}
}

// RemoveTaskByName removes a task with the specified name from the specified cron scheduler.
func (t *timer) RemoveTaskByName(cronName string, taskName string) {
	fTask, ok := t.FindTask(cronName, taskName)
	if !ok {
		return
	}
	t.RemoveTask(cronName, int(fTask.EntryID))
}

// Clear removes the specified cron scheduler and stops its tasks.
func (t *timer) Clear(cronName string) {
	t.Lock()
	defer t.Unlock()
	if v, ok := t.cronList[cronName]; ok {
		v.corn.Stop()
		delete(t.cronList, cronName)
	}
}

// Close stops all cron schedulers and releases their resources.
func (t *timer) Close() {
	t.Lock()
	defer t.Unlock()
	for _, v := range t.cronList {
		v.corn.Stop()
	}
}

func NewTimerTask() Timer {
	return &timer{cronList: make(map[string]*taskManager)}
}
