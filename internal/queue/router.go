package queue

import (
	"fmt"
	"strings"
)

// Router - Route tasks ke queue yang tepat
type Router struct {
	routes map[string]string
}

func NewRouter() *Router {
	return &Router{
		routes: make(map[string]string),
	}
}

// Route - Tentukan queue name untuk task type
func (r *Router) Route(taskType string) string {
	if queue, ok := r.routes[taskType]; ok {
		return queue
	}

	// Fallback: route berdasarkan prefix
	if strings.HasPrefix(taskType, "email_") {
		return "email"
	}
	if strings.HasPrefix(taskType, "media_") {
		return "media"
	}
	if strings.HasPrefix(taskType, "report_") {
		return "report"
	}

	return "default"
}

// Register - Daftarkan routing rule
func (r *Router) Register(taskType, queueName string) {
	r.routes[taskType] = queueName
}

// SetupDefaultRoutes - Setup default routing
func (r *Router) SetupDefaultRoutes() {
	// Email tasks → email queue
	r.Register("send_email", "email")
	r.Register("send_bulk_email", "email")
	r.Register("send_newsletter", "email")

	// Media tasks → media queue
	r.Register("resize_image", "media")
	r.Register("compress_video", "media")
	r.Register("generate_thumbnail", "media")

	// Critical tasks → high priority queue
	r.Register("payment_process", "high")
	r.Register("fraud_check", "high")
	r.Register("send_otp", "high")

	// Background tasks → low priority queue
	r.Register("cleanup_files", "low")
	r.Register("generate_report", "low")
	r.Register("sync_database", "low")
}

// ValidateRoute - Validasi apakah queue exist
func (r *Router) ValidateRoute(queueName string) error {
	validQueues := []string{"default", "high", "low", "email", "media", "report"}

	for _, valid := range validQueues {
		if queueName == valid {
			return nil
		}
	}

	return fmt.Errorf("invalid queue name: %s", queueName)
}
