package main

import (
	"os/exec"
	"runtime"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestCPUShare(t *testing.T) {
	cores := float64(runtime.NumCPU())
	if got := cpuShare(cores, 1); got < 99.9 || got > 100 {
		t.Fatalf("all cores busy: got %v, want 100", got)
	}
	if got, want := cpuShare(1, 1), 100/cores; got < want-0.001 || got > want+0.001 {
		t.Fatalf("one core busy: got %v, want %v", got, want)
	}
	if got := cpuShare(10, 1); got != 100 {
		t.Fatalf("clamp: got %v, want 100", got)
	}
	if got := cpuShare(1, 0); got != 0 {
		t.Fatalf("zero elapsed: got %v, want 0", got)
	}
}

func TestForceKeyDuringGraceKills(t *testing.T) {
	child := exec.Command("sleep", "60")
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = child.Process.Kill() })

	m := model{killing: true, killPID: int32(child.Process.Pid), killName: "sleep"}
	got, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	if !got.(model).quitting {
		t.Fatal("y during grace period should force kill and quit")
	}

	done := make(chan error, 1)
	go func() { done <- child.Wait() }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("process still running after force key")
	}
}
