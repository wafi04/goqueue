package broker

import (
	"errors"
	"fmt"
)

// Base errors - gunakan errors.New untuk error constants
var (
	ErrTaskNotFound     = errors.New("task not found")
	ErrQueueEmpty       = errors.New("queue is empty")
	ErrInvalidTask      = errors.New("invalid task")
	ErrBrokerClosed     = errors.New("broker connection closed")
	ErrTimeout          = errors.New("operation timeout")
	ErrInvalidQueueName = errors.New("invalid queue name")
	ErrRedisConnection  = errors.New("failed to connect to redis")
	ErrTaskSerialize    = errors.New("failed to serialize task")
	ErrTaskDeserialize  = errors.New("failed to deserialize task")
)

// BrokerError - Custom error type dengan context
type BrokerError struct {
	Op      string // Operation yang gagal (Enqueue, Dequeue, dll)
	Queue   string // Queue name
	TaskID  string // Task ID (optional)
	Err     error  // Original error
	Message string // Additional message
}

func (e *BrokerError) Error() string {
	if e.TaskID != "" {
		return fmt.Sprintf("broker %s failed [queue=%s, task=%s]: %s - %v",
			e.Op, e.Queue, e.TaskID, e.Message, e.Err)
	}
	return fmt.Sprintf("broker %s failed [queue=%s]: %s - %v",
		e.Op, e.Queue, e.Message, e.Err)
}

// Unwrap untuk error wrapping (Go 1.13+)
func (e *BrokerError) Unwrap() error {
	return e.Err
}

// Helper functions untuk create specific errors
func NewEnqueueError(queue string, err error) error {
	return &BrokerError{
		Op:      "Enqueue",
		Queue:   queue,
		Err:     err,
		Message: "failed to enqueue task",
	}
}

func NewDequeueError(queue string, err error) error {
	return &BrokerError{
		Op:      "Dequeue",
		Queue:   queue,
		Err:     err,
		Message: "failed to dequeue task",
	}
}

func NewAcknowledgeError(taskID string, err error) error {
	return &BrokerError{
		Op:      "Acknowledge",
		TaskID:  taskID,
		Err:     err,
		Message: "failed to acknowledge task",
	}
}

func NewRejectError(taskID string, err error) error {
	return &BrokerError{
		Op:      "Reject",
		TaskID:  taskID,
		Err:     err,
		Message: "failed to reject task",
	}
}

// IsNotFound - Check apakah error adalah task not found
func IsNotFound(err error) bool {
	return errors.Is(err, ErrTaskNotFound)
}

// IsQueueEmpty - Check apakah queue kosong
func IsQueueEmpty(err error) bool {
	return errors.Is(err, ErrQueueEmpty)
}
