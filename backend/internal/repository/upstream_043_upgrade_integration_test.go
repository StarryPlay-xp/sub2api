//go:build integration

package repository

import "testing"

// Reproduce the exact v0.4.2 migration set, then upgrade twice while preserving
// administrator-edited state and a completed WireGuard bootstrap.
func TestUpstream043UpgradePreservesConfiguredState(t *testing.T) {
	checkConfiguredUpgrade(t, "v0.4.2", 307)
}
