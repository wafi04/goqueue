package queue

import (
	"context"
	"fmt"
	"time"

	"github.com/wafi04/goqueue/internal/broker"
)

// QueueManager mengelola multiple queues dan routing
type QueueManager struct {
	broker broker.Broker
	config QueueConfig
	routes map[string]string // task_type → queue_name
}

func NewQueueManager(b broker.Broker, cfg QueueConfig) *QueueManager {
	return &QueueManager{
		broker: b,
		config: cfg,
		routes: make(map[string]string),
	}
}

// RegisterRoute - Daftarkan task type ke queue tertentu
func (qm *QueueManager) RegisterRoute(taskType, queueName string) {
	qm.routes[taskType] = queueName
}

// Enqueue - Enqueue dengan routing otomatis
func (qm *QueueManager) Enqueue(ctx context.Context, task *broker.Task) error {
	// Auto-routing berdasarkan task type
	if queueName, ok := qm.routes[task.Type]; ok {
		task.Queue = queueName
	} else {
		task.Queue = "default"
	}

	// Apply default config jika tidak diset
	if task.MaxRetries == 0 {
		task.MaxRetries = qm.config.DefaultMaxRetries
	}
	if task.Priority == 0 {
		task.Priority = qm.config.DefaultPriority
	}
	if task.Timeout == 0 {
		task.Timeout = time.Duration(qm.config.DefaultMaxRetries)
	}

	return qm.broker.Enqueue(ctx, task)
}

// EnqueueBatch - Enqueue banyak tasks sekaligus
func (qm *QueueManager) EnqueueBatch(ctx context.Context, tasks []*broker.Task) error {
	for _, task := range tasks {
		if err := qm.Enqueue(ctx, task); err != nil {
			return fmt.Errorf("failed to enqueue task %s: %w", task.Type, err)
		}
	}
	return nil
}

// GetQueueInfo - Info semua queues
func (qm *QueueManager) GetQueueInfo(ctx context.Context) (map[string]*broker.QueueStats, error) {
	queues := []string{"default", "high", "low", "email", "media"}
	info := make(map[string]*broker.QueueStats)

	for _, queueName := range queues {
		stats, err := qm.broker.GetQueueStats(ctx, queueName)
		if err != nil {
			continue
		}
		info[queueName] = stats
	}

	return info, nil
}
