package provider

import (
	"fmt"
	"net"
	"sync"
)

// allocationTracker tracks IP allocations across resources within a single
// Terraform apply run. It prevents duplicate allocations and enables
// Create() to find the next free IP after Read() has registered existing ones.
type allocationTracker struct {
	mu sync.Mutex
	// allocated maps network ID → set of allocated IP strings.
	allocated map[string]map[string]bool
	// networks maps network ID → network range definition.
	networks map[string]networkRange
}

type networkRange struct {
	firstIP net.IP
	lastIP  net.IP
}

func newAllocationTracker() *allocationTracker {
	return &allocationTracker{
		allocated: make(map[string]map[string]bool),
		networks:  make(map[string]networkRange),
	}
}

// RegisterNetwork registers a network range so IP resources can allocate from it.
func (t *allocationTracker) RegisterNetwork(id, firstIP, lastIP string) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	first := net.ParseIP(firstIP).To4()
	last := net.ParseIP(lastIP).To4()
	if first == nil || last == nil {
		return fmt.Errorf("invalid IP range: %s - %s", firstIP, lastIP)
	}

	t.networks[id] = networkRange{firstIP: first, lastIP: last}
	if t.allocated[id] == nil {
		t.allocated[id] = make(map[string]bool)
	}
	return nil
}

// MarkAllocated registers an existing IP allocation (called during Read).
func (t *allocationTracker) MarkAllocated(networkID, ip string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.allocated[networkID] == nil {
		t.allocated[networkID] = make(map[string]bool)
	}
	t.allocated[networkID][ip] = true
}

// Release removes an IP allocation (called during Delete).
func (t *allocationTracker) Release(networkID, ip string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	delete(t.allocated[networkID], ip)
}

// Allocate finds and claims the next free IP in the network range.
func (t *allocationTracker) Allocate(networkID string) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	nr, ok := t.networks[networkID]
	if !ok {
		return "", fmt.Errorf("network %s not registered in tracker", networkID)
	}

	alloc := t.allocated[networkID]
	if alloc == nil {
		alloc = make(map[string]bool)
		t.allocated[networkID] = alloc
	}

	ip := make(net.IP, len(nr.firstIP))
	copy(ip, nr.firstIP)

	for ; compareIP(ip, nr.lastIP) <= 0; incrementIP(ip) {
		ipStr := ip.String()
		if !alloc[ipStr] {
			alloc[ipStr] = true
			return ipStr, nil
		}
	}

	return "", fmt.Errorf("no free IPs in network %s (range %s - %s)", networkID, nr.firstIP, nr.lastIP)
}

// compareIP returns -1, 0, or 1 comparing two IPv4 addresses.
func compareIP(a, b net.IP) int {
	for i := 0; i < len(a); i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	return 0
}

// incrementIP increments an IPv4 address by one.
func incrementIP(ip net.IP) {
	for i := len(ip) - 1; i >= 0; i-- {
		ip[i]++
		if ip[i] != 0 {
			break
		}
	}
}

// NetworkSize returns the number of IPs in a range (inclusive).
func NetworkSize(firstIP, lastIP string) int64 {
	first := net.ParseIP(firstIP).To4()
	last := net.ParseIP(lastIP).To4()
	if first == nil || last == nil {
		return 0
	}

	var size int64
	for i := 0; i < 4; i++ {
		size = size*256 + int64(last[i]) - int64(first[i])
	}
	return size + 1
}
