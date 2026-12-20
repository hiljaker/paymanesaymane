package value

type AllocationMode string

const (
	AllocationModeCarryForward AllocationMode = "CARRY_FORWARD"
	AllocationModeRebalance    AllocationMode = "REBALANCE"
)

func (m AllocationMode) IsValid() bool {
	return m == AllocationModeCarryForward || m == AllocationModeRebalance
}
