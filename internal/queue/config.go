package queue

type QueueConfig struct {
	DefaultMaxRetries int `json:"default_max_retries"`
	DefaultPriority   int `json:"default_priority"`
	DefaultTimeout    int `json:"default_timed_out"`
}

func NewQueueConfig() QueueConfig {
	return QueueConfig{
		DefaultMaxRetries: 2,
		DefaultPriority:   0,
		DefaultTimeout:    6000,
	}
}
