//go:build !race

package imageshrink

func allocationBudget() uint64 { return 120 * 1024 * 1024 }
