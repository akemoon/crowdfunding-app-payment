package metrics

import "github.com/prometheus/client_golang/prometheus"

type PublisherMetrics struct {
	PublishErrors prometheus.Counter
}

func NewPublisherMetrics(reg prometheus.Registerer) *PublisherMetrics {
	publishErrors := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "payment_publisher_errors_total",
		Help: "Total number of Kafka publish errors.",
	})

	reg.MustRegister(publishErrors)

	return &PublisherMetrics{
		PublishErrors: publishErrors,
	}
}
