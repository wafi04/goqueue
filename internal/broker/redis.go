package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/wafi04/goqueue/pkg/config"
)

type RedisBroker struct {
	client *redis.Client
	config *config.RedisConfig
}

func NewRedisBroker(config *config.RedisConfig) (*RedisBroker, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     config.Addr,
		Password: config.Password,
		DB:       config.DB,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRedisConnection, err)
	}

	return &RedisBroker{
		client: client,
		config: config,
	}, nil
}

func (b *RedisBroker) Enqueue(ctx context.Context, task *Task) error {
	// Validation
	if task == nil {
		return fmt.Errorf("%w: task is nil", ErrInvalidTask)
	}
	if task.Queue == "" {
		return fmt.Errorf("%w: queue name is empty", ErrInvalidQueueName)
	}

	// Generate ID jika belum ada
	if task.ID == "" {
		task.ID = uuid.New().String()
	}

	task.CreatedAt = time.Now()
	task.State = StatePending

	// Serialize to JSON
	taskJSON, err := json.Marshal(task)
	if err != nil {
		return NewEnqueueError(task.Queue, fmt.Errorf("%w: %v", ErrTaskSerialize, err))
	}

	// Redis keys
	queueKey := GenerateBrokerKey(queue_key, task.Queue)
	taskKey := GenerateBrokerKey(task_key, task.ID)
	statsKey := GenerateBrokerKey(stats_key, task.Queue)

	// Gunakan pipeline untuk atomic operation
	pipe := b.client.Pipeline()

	// 1. Simpan task data
	pipe.Set(ctx, taskKey, taskJSON, 24*time.Hour)

	// 2. Add task ID ke queue (sorted set by priority)
	pipe.ZAdd(ctx, queueKey, redis.Z{
		Score:  float64(task.Priority),
		Member: task.ID,
	})

	// 3. Update stats
	pipe.HIncrBy(ctx, statsKey, string(StatePending), 1)

	// Execute pipeline
	_, err = pipe.Exec(ctx)
	if err != nil {
		return NewEnqueueError(task.Queue, fmt.Errorf("pipeline execution failed: %w", err))
	}

	return nil
}

func (b *RedisBroker) Dequeue(ctx context.Context, queueName string) (*Task, error) {
	// Validation
	if queueName == "" {
		return nil, fmt.Errorf("%w: queue name is empty", ErrInvalidQueueName)
	}

	queueKey := GenerateBrokerKey(queue_key, queueName)
	processingKey := GenerateBrokerKey(process_key, queueName)

	// ZPOPMAX - ambil task dengan priority tertinggi
	result, err := b.client.ZPopMax(ctx, queueKey, 1).Result()
	if err == redis.Nil {
		return nil, ErrQueueEmpty // Queue kosong, bukan error sebenarnya
	}
	if err != nil {
		return nil, NewDequeueError(queueName, fmt.Errorf("zpopmax failed: %w", err))
	}

	if len(result) == 0 {
		return nil, ErrQueueEmpty
	}

	taskID, ok := result[0].Member.(string)
	if !ok {
		return nil, NewDequeueError(queueName, fmt.Errorf("invalid task ID type"))
	}

	taskKey := GenerateBrokerKey(task_key, taskID)

	// Ambil task data
	taskJSON, err := b.client.Get(ctx, taskKey).Result()
	if err == redis.Nil {
		return nil, fmt.Errorf("%w: task data missing for ID %s", ErrTaskNotFound, taskID)
	}
	if err != nil {
		return nil, NewDequeueError(queueName, fmt.Errorf("failed to get task data: %w", err))
	}

	// Deserialize task
	var task Task
	if err := json.Unmarshal([]byte(taskJSON), &task); err != nil {
		return nil, NewDequeueError(queueName, fmt.Errorf("%w: %v", ErrTaskDeserialize, err))
	}

	// Update task state
	now := time.Now()
	task.State = StateProcessing
	task.StartedAt = &now

	// Simpan ke processing set (untuk tracking)
	pipe := b.client.Pipeline()

	updatedJSON, err := json.Marshal(task)
	if err != nil {
		return nil, NewDequeueError(queueName, fmt.Errorf("%w: %v", ErrTaskSerialize, err))
	}

	pipe.Set(ctx, taskKey, updatedJSON, 24*time.Hour)
	pipe.ZAdd(ctx, processingKey, redis.Z{
		Score:  float64(now.Unix()),
		Member: taskID,
	})

	statsKey := GenerateBrokerKey(stats_key, queueName)
	pipe.HIncrBy(ctx, statsKey, string(StatePending), -1)
	pipe.HIncrBy(ctx, statsKey, string(StateProcessing), 1)

	// Execute pipeline
	_, err = pipe.Exec(ctx)
	if err != nil {
		return nil, NewDequeueError(queueName, fmt.Errorf("pipeline execution failed: %w", err))
	}

	return &task, nil
}

func (b *RedisBroker) Close() error {
	if err := b.client.Close(); err != nil {
		return fmt.Errorf("%w: %v", ErrBrokerClosed, err)
	}
	return nil
}
