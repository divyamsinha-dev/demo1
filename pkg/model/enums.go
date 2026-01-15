package model

// Priority defines the urgency of the notification.
// We use a custom type 'Priority' based on int.
type Priority int

const (
	// iota starts at 0 and increments by 1 for each line.
	PriorityLow    Priority = iota // 0
	PriorityMedium                 // 1
	PriorityHigh                   // 2
)

// String implements the Stringer interface for pretty printing.
func (p Priority) String() string {
	return [...]string{"LOW", "MEDIUM", "HIGH"}[p]
}
