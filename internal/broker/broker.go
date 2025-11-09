package broker

import (
	"context"
	"time"
)

// Broker adalah interface utama untuk message broker
type Broker interface {
	// Enqueue - Masukkan task ke queue
	Enqueue(ctx context.Context, task *Task) error

	// Dequeue - Ambil task dari queue (blocking/polling)
	Dequeue(ctx context.Context, queueName string) (*Task, error)

	// Acknowledge - Tandai task sudah selesai diproses
	Acknowledge(ctx context.Context, taskID string) error

	// Reject - Tandai task gagal (masuk retry atau DLQ)
	Reject(ctx context.Context, taskID string, reason string) error

	// GetQueueStats - Statistik queue (pending, processing, completed)
	GetQueueStats(ctx context.Context, queueName string) (*QueueStats, error)

	// Close - Tutup koneksi broker
	Close() error
}

// Task adalah struktur data untuk task yang akan dieksekusi
type Task struct {
	ID          string                 `json:"id"`           // Unique task ID
	Type        string                 `json:"type"`         // Task type (email, resize_image, dll)
	Queue       string                 `json:"queue"`        // Queue name (default, high, low)
	Payload     map[string]interface{} `json:"payload"`      // Data untuk task
	Priority    int                    `json:"priority"`     // Priority (0=low, 5=normal, 10=high)
	MaxRetries  int                    `json:"max_retries"`  // Maksimal retry
	Retries     int                    `json:"retries"`      // Current retry count
	Timeout     time.Duration          `json:"timeout"`      // Task timeout
	CreatedAt   time.Time              `json:"created_at"`   // Kapan task dibuat
	ScheduledAt *time.Time             `json:"scheduled_at"` // Untuk delayed task
	StartedAt   *time.Time             `json:"started_at"`   // Kapan mulai diproses
	CompletedAt *time.Time             `json:"completed_at"` // Kapan selesai
	Error       string                 `json:"error"`        // Error message jika gagal
	State       TaskState              `json:"state"`        // Status task
}

// TaskState adalah status task
type TaskState string

const (
	StatePending    TaskState = "pending"    // Waiting in queue
	StateProcessing TaskState = "processing" // Being processed by worker
	StateCompleted  TaskState = "completed"  // Successfully completed
	StateFailed     TaskState = "failed"     // Failed permanently
	StateRetrying   TaskState = "retrying"   // Failed but will retry
)

// QueueStats adalah statistik queue
type QueueStats struct {
	QueueName  string `json:"queue_name"`
	Pending    int64  `json:"pending"`    // Tasks waiting
	Processing int64  `json:"processing"` // Tasks being processed
	Completed  int64  `json:"completed"`  // Total completed
	Failed     int64  `json:"failed"`     // Total failed
}
