package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type Task struct {
	ID          int
	Description string
	Completed   bool
	Priority    string
}

type TaskManager struct {
	Tasks    []Task
	NextID   int
	FilePath string
}

var (
	taskFile    string
	priority    string
	showAll     bool
	taskManager *TaskManager
)

var rootCmd = &cobra.Command{
	Use:   "mytask",
	Short: "A Personal CLI Task Manager",
	Long: `MyTask is a CLI task manager that helps you organize your work.
	Store tasks locally with priorities, mark them complete, and keep track 
	of your productivity over time.`,
	PersistentPreRun:  loadTasks,
	PersistentPostRun: saveTasks,
}

var addCmd = &cobra.Command{
	Use:   "add [description]",
	Short: "Add a new task",
	Long:  "Add a new task with description and optional priority (high, medium, low)",
	Args:  cobra.MinimumNArgs(1),
	Run:   addTask,
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all the tasks.",
	Long:  "List tasks with optional filtering by completion status",
	Run:   listTasks,
}

var completeTaskCmd = &cobra.Command{
	Use:   "complete [id]",
	Short: "Complete a Task",
	Long:  "Complete the desired task.",
	Args:  cobra.MinimumNArgs(1),
	Run:   completeTask,
}

var deleteTaskCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a Task",
	Long:  "Delete the desired task.",
	Args:  cobra.MinimumNArgs(1),
	Run:   deleteTask,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&taskFile, "file", "", "task file (default is $HOME/.taskman.json)")

	addCmd.Flags().StringVarP(&priority, "priority", "p", "medium", "task priority (high, medium, low)")
	listCmd.Flags().BoolVarP(&showAll, "all", "a", false, "show completed tasks too")

	rootCmd.AddCommand(
		addCmd,
		listCmd,
		completeTaskCmd,
		deleteTaskCmd,
	)
	setupConfig()
}

func setupConfig() {
	viper.SetConfigName("mytask")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("$HOME")
	viper.SetDefault("priority", "medium")
	viper.SetDefault("file", filepath.Join(os.Getenv("HOME"), ".mytask.json"))

	if err := viper.ReadInConfig(); err != nil {
		fmt.Println("No config file found, using defaults.")
	}
}

func getTaskFile() string {
	if taskFile != "" {
		return taskFile
	}
	return viper.GetString("file")
}

func loadTasks(cmd *cobra.Command, args []string) {
	file := getTaskFile()
	taskManager = &TaskManager{
		Tasks:    make([]Task, 0),
		NextID:   1,
		FilePath: file,
	}

	if data, err := os.ReadFile(file); err == nil {
		json.Unmarshal(data, taskManager)
	}
}

func saveTasks(cmd *cobra.Command, args []string) {
	data, err := json.MarshalIndent(taskManager, "", "  ")
	if err != nil {
		fmt.Printf("Error saving tasks: %v\n", err)
		return
	}

	os.WriteFile(taskManager.FilePath, data, 0644)
}

func addTask(cmd *cobra.Command, args []string) {
	description := strings.Join(args, " ")

	validPriorities := map[string]bool{
		"high":   true,
		"medium": true,
		"low":    true,
	}

	if !validPriorities[priority] {
		fmt.Printf("Invalid priority '%s'. Use: high, medium, or low\n", priority)
		os.Exit(1)
	}

	task := &Task{
		ID:          taskManager.NextID,
		Description: description,
		Priority:    priority,
	}

	taskManager.Tasks = append(taskManager.Tasks, *task)
	taskManager.NextID++

	fmt.Printf("Added task #%d: %s [%s]\n", task.ID, task.Description, task.Priority)
}

func listTasks(cmd *cobra.Command, args []string) {
	if len(taskManager.Tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	fmt.Printf("%-4s %-10s %-50s %-10s \n", "ID", "STATUS", "DESCRIPTION", "PRIORITY")
	fmt.Println(strings.Repeat("-", 80))

	for _, task := range taskManager.Tasks {
		if !showAll && task.Completed {
			continue
		}

		status := "PENDING"

		if task.Completed {
			status = "DONE"
		}

		fmt.Printf("%-4d %-10s %-50s %-10s \n",
			task.ID,
			status,
			truncate(task.Description, 50),
			strings.ToUpper(task.Priority))
	}
}

func getTask(id int) (*Task, error) {
	for i := range taskManager.Tasks {
		task := &taskManager.Tasks[i]

		if task.ID != id {
			continue
		}

		return task, nil
	}

	return nil, errors.New("Task not found")
}

func completeTask(cmd *cobra.Command, args []string) {
	id, err := strconv.Atoi(args[0])

	if err != nil {
		fmt.Printf("Invalid task ID: %s\n", args[0])
		os.Exit(1)
	}

	task, err := getTask(id)

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	task.Completed = true
	fmt.Printf("Completed Task: %d\n", id)
}

func deleteTask(cmd *cobra.Command, args []string) {
	id, err := strconv.Atoi(args[0])

	if err != nil {
		fmt.Printf("Invalid task ID: %s\n", args[0])
		os.Exit(1)
	}

	for i, task := range taskManager.Tasks {
		if task.ID == id {
			taskManager.Tasks = append(taskManager.Tasks[:i], taskManager.Tasks[i+1:]...)
			fmt.Printf("Deleted task #%d: %s\n", id, task.Description)
			return
		}
	}

	fmt.Printf("Task #%d not found\n", id)
	os.Exit(1)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
