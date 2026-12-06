package rp

// RebalanceListener receives partition revocations and losses of a consumer group member.
type RebalanceListener interface {
	// OnRevoked returns, per topic and partition, the offsets to commit for the revoked
	// partitions before they are released.
	OnRevoked(revoked map[string][]int32) map[string]map[int32]int64
	// OnLost is told which partitions were lost; nothing can be committed for them.
	OnLost(lost map[string][]int32)
}
