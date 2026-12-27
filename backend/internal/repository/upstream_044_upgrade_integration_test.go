//go:build integration

package repository

import "testing"

// Reproduce the exact v0.4.3 migration set, then upgrade twice while preserving
// administrator-edited state and a completed WireGuard bootstrap.
func TestUpstream044UpgradePreservesConfiguredState(t *testing.T) {
	checkConfiguredUpgrade(t, "v0.4.3", 309)
}
