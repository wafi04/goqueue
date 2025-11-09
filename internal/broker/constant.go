package broker

import "fmt"

const (
	queue_key   = "queue"
	task_key    = "task"
	stats_key   = "stats"
	process_key = "process"
)

func GenerateBrokerKey(key, value string) string {
	return fmt.Sprintf("%s:%s", key, value)
}
