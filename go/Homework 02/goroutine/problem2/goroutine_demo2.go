package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Task represents a function that can be executed by the scheduler
type Task struct {
	Name     string
	Function func()
}

// TaskResult represents the result of a task execution
type TaskResult struct {
	TaskName      string
	ExecutionTime time.Duration
}

// TaskScheduler handles scheduling and executing tasks concurrently
type TaskScheduler struct {
	tasks   []Task
	results []TaskResult
	mutex   sync.Mutex
	wg      sync.WaitGroup
}

// NewTaskScheduler creates a new task scheduler
func NewTaskScheduler() *TaskScheduler {
	return &TaskScheduler{
		tasks:   make([]Task, 0),
		results: make([]TaskResult, 0),
	}
}

// AddTask adds a task to the scheduler
func (ts *TaskScheduler) AddTask(task Task) {
	ts.tasks = append(ts.tasks, task)
}

// ExecuteTasks executes all tasks concurrently and tracks execution time
func (ts *TaskScheduler) ExecuteTasks() {
	startTime := time.Now()

	// Channel to receive results from goroutines
	resultsChan := make(chan TaskResult, len(ts.tasks))

	// Execute each task in a separate goroutine
	for _, task := range ts.tasks {
		ts.wg.Add(1)

		go func(t Task) {
			defer ts.wg.Done()

			taskStartTime := time.Now()
			t.Function() // Execute the task
			taskEndTime := time.Since(taskStartTime)

			// Send result to channel
			resultsChan <- TaskResult{
				TaskName:      t.Name,
				ExecutionTime: taskEndTime,
			}
		}(task)
	}

	// Close the results channel when all goroutines are done
	go func() {
		ts.wg.Wait()
		close(resultsChan)
	}()

	// Collect results
	for result := range resultsChan {
		ts.mutex.Lock()
		ts.results = append(ts.results, result)
		ts.mutex.Unlock()
	}

	fmt.Printf("All tasks completed in %v\n", time.Since(startTime))
}

// PrintResults prints the execution results
func (ts *TaskScheduler) PrintResults() {
	fmt.Println("\nTask Execution Results:")
	fmt.Println("=======================")
	for _, result := range ts.results {
		fmt.Printf("Task: %s, Execution Time: %v\n", result.TaskName, result.ExecutionTime)
	}
}

// Example tasks to demonstrate the scheduler
func task1() {
	fmt.Println("Executing Task 1...")
	time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond) // Simulate work
	fmt.Println("Task 1 completed")
}

func task2() {
	fmt.Println("Executing Task 2...")
	time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond) // Simulate work
	fmt.Println("Task 2 completed")
}

func task3() {
	fmt.Println("Executing Task 3...")
	time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond) // Simulate work
	fmt.Println("Task 3 completed")
}

func task4() {
	fmt.Println("Executing Task 4...")
	time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond) // Simulate work
	fmt.Println("Task 4 completed")
}

func main() {

	// Create a new task scheduler
	scheduler := NewTaskScheduler()

	// Add tasks to the scheduler
	scheduler.AddTask(Task{Name: "Task 1", Function: task1})
	scheduler.AddTask(Task{Name: "Task 2", Function: task2})
	scheduler.AddTask(Task{Name: "Task 3", Function: task3})
	scheduler.AddTask(Task{Name: "Task 4", Function: task4})

	fmt.Println("Starting task scheduler...")

	// Execute all tasks concurrently
	scheduler.ExecuteTasks()

	// Print results
	scheduler.PrintResults()
}
