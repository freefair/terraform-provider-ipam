package provider

import (
	"testing"
)

func TestAllocationTracker_Allocate(t *testing.T) {
	tracker := newAllocationTracker()
	if err := tracker.RegisterNetwork("test", "10.0.0.1", "10.0.0.5"); err != nil {
		t.Fatalf("RegisterNetwork: %v", err)
	}

	ip1, err := tracker.Allocate("test")
	if err != nil {
		t.Fatalf("Allocate 1: %v", err)
	}
	if ip1 != "10.0.0.1" {
		t.Errorf("expected 10.0.0.1, got %s", ip1)
	}

	ip2, err := tracker.Allocate("test")
	if err != nil {
		t.Fatalf("Allocate 2: %v", err)
	}
	if ip2 != "10.0.0.2" {
		t.Errorf("expected 10.0.0.2, got %s", ip2)
	}
}

func TestAllocationTracker_MarkAllocated(t *testing.T) {
	tracker := newAllocationTracker()
	if err := tracker.RegisterNetwork("test", "10.0.0.1", "10.0.0.5"); err != nil {
		t.Fatalf("RegisterNetwork: %v", err)
	}

	// Mark first two as already allocated.
	tracker.MarkAllocated("test", "10.0.0.1")
	tracker.MarkAllocated("test", "10.0.0.2")

	ip, err := tracker.Allocate("test")
	if err != nil {
		t.Fatalf("Allocate: %v", err)
	}
	if ip != "10.0.0.3" {
		t.Errorf("expected 10.0.0.3, got %s", ip)
	}
}

func TestAllocationTracker_Release(t *testing.T) {
	tracker := newAllocationTracker()
	if err := tracker.RegisterNetwork("test", "10.0.0.1", "10.0.0.3"); err != nil {
		t.Fatalf("RegisterNetwork: %v", err)
	}

	tracker.MarkAllocated("test", "10.0.0.1")
	tracker.MarkAllocated("test", "10.0.0.2")
	tracker.MarkAllocated("test", "10.0.0.3")

	// Release middle IP.
	tracker.Release("test", "10.0.0.2")

	ip, err := tracker.Allocate("test")
	if err != nil {
		t.Fatalf("Allocate: %v", err)
	}
	if ip != "10.0.0.2" {
		t.Errorf("expected 10.0.0.2, got %s", ip)
	}
}

func TestAllocationTracker_Exhausted(t *testing.T) {
	tracker := newAllocationTracker()
	if err := tracker.RegisterNetwork("test", "10.0.0.1", "10.0.0.2"); err != nil {
		t.Fatalf("RegisterNetwork: %v", err)
	}

	if _, err := tracker.Allocate("test"); err != nil {
		t.Fatalf("Allocate 1: %v", err)
	}
	if _, err := tracker.Allocate("test"); err != nil {
		t.Fatalf("Allocate 2: %v", err)
	}

	_, err := tracker.Allocate("test")
	if err == nil {
		t.Error("expected error when pool exhausted, got nil")
	}
}

func TestNetworkSize(t *testing.T) {
	tests := []struct {
		first, last string
		expected    int64
	}{
		{"10.0.0.1", "10.0.0.1", 1},
		{"10.0.0.1", "10.0.0.10", 10},
		{"192.168.1.100", "192.168.1.200", 101},
		{"10.0.0.0", "10.0.0.255", 256},
	}

	for _, tt := range tests {
		got := NetworkSize(tt.first, tt.last)
		if got != tt.expected {
			t.Errorf("NetworkSize(%s, %s) = %d, want %d", tt.first, tt.last, got, tt.expected)
		}
	}
}
