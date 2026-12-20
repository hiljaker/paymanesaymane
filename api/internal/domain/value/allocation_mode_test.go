package value

import "testing"

func TestAllocationModeIsValid(t *testing.T) {
	t.Parallel()

	valid := []AllocationMode{AllocationModeCarryForward, AllocationModeRebalance}
	for _, mode := range valid {
		t.Run(string(mode), func(t *testing.T) {
			t.Parallel()
			if !mode.IsValid() {
				t.Fatalf("IsValid() = false for %q", mode)
			}
		})
	}

	invalid := []AllocationMode{"", "carry_forward", "UNKNOWN"}
	for _, mode := range invalid {
		t.Run("invalid "+string(mode), func(t *testing.T) {
			t.Parallel()
			if mode.IsValid() {
				t.Fatalf("IsValid() = true for %q", mode)
			}
		})
	}
}
