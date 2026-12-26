package task

import (
	"testing"

	"github.com/sbondCo/Watcharr/config"
)

func TestTaskFunctions_BeforeSetupDoNotPanic(t *testing.T) {
	cfg := &config.ServerConfig{}
	if tasks := GetAllTasks(cfg); len(tasks) != 0 {
		t.Fatalf("expected empty tasks before setup, got %d", len(tasks))
	}
	if task := GetTask("Cleanup Tokens"); task != nil {
		t.Fatalf("expected nil task before setup, got %v", task)
	}
	if err := RescheduleTask(cfg, "Cleanup Tokens", TaskRescheduleRequest{Seconds: -5}); err == nil {
		t.Fatal("expected error for negative seconds")
	}
	if err := RescheduleTask(cfg, "Cleanup Tokens", TaskRescheduleRequest{Seconds: 0}); err == nil {
		t.Fatal("expected error for zero seconds")
	}
}
