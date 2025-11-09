package queue

import "github.com/wafi04/goqueue/internal/broker"

// Priority levels
const (
	PriorityCritical = 10 // Urgent (payment processing)
	PriorityHigh     = 7  // Important (user notifications)
	PriorityNormal   = 5  // Default
	PriorityLow      = 3  // Background tasks
	PriorityIdle     = 1  // Can wait (cleanup jobs)
)

// PrioritySelector - Tentukan priority berdasarkan task type
type PrioritySelector struct {
	rules map[string]int // task_type → priority
}

func NewPrioritySelector() *PrioritySelector {
	return &PrioritySelector{
		rules: make(map[string]int),
	}
}

// SetRule - Atur priority untuk task type tertentu
func (ps *PrioritySelector) SetRule(taskType string, priority int) {
	ps.rules[taskType] = priority
}

// SelectPriority - Pilih priority untuk task
func (ps *PrioritySelector) SelectPriority(task *broker.Task) int {
	if priority, ok := ps.rules[task.Type]; ok {
		return priority
	}
	return PriorityNormal
}

// SetDefaultRules - Atur default priority rules
func (ps *PrioritySelector) SetDefaultRules() {
	ps.rules["payment_process"] = PriorityCritical
	ps.rules["fraud_check"] = PriorityCritical
	ps.rules["send_otp"] = PriorityHigh
	ps.rules["send_email"] = PriorityNormal
	ps.rules["resize_image"] = PriorityNormal
	ps.rules["generate_thumbnail"] = PriorityLow
	ps.rules["cleanup_old_files"] = PriorityIdle
}
