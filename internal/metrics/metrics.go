package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	HttpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "route", "status"},
	)

	HttpRequestDurationSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "route"},
	)

	HttpErrorsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_errors_total",
			Help: "Total number of HTTP errors",
		},
		[]string{"method", "route", "status"},
	)

	ActiveWebsocketConnections = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_websocket_connections",
			Help: "Current number of active connections",
		},
	)

	DbRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "db_requests_total",
			Help: "Total number of DB queries",
		},
		[]string{"query"},
	)

	DbQueryDurationSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "db_query_duration_seconds",
			Help:    "Database query duration",
			Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2, 5},
		},
		[]string{"query"},
	)

	DbErrorsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "db_errors_total",
			Help: "Total number of DB errors",
		},
		[]string{"query"},
	)

	CacheOpsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_operations_total",
			Help: "Total number of cache operations",
		},
		[]string{"operation", "result"},
	)

	ActiveUsersDaily = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_users_daily",
			Help: "Unique users active in the current UTC day (DAU)",
		},
	)

	ActiveUsersMonthly = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_users_monthly",
			Help: "Unique users active in the last 30 UTC days (MAU)",
		},
	)

	MessageSendersDaily = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "message_senders_daily",
			Help: "Unique users who sent at least one message in the current UTC day",
		},
	)

	MessageSendersMonthly = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "message_senders_monthly",
			Help: "Unique users who sent at least one message in the last 30 UTC days",
		},
	)

	ActiveChatsDaily = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_chats_daily",
			Help: "Unique chats with at least one new message in the current UTC day",
		},
	)

	ActiveChatsMonthly = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_chats_monthly",
			Help: "Unique chats with at least one new message in the last 30 UTC days",
		},
	)

	MessagesSentTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "messages_sent_total",
			Help: "Total number of new messages sent",
		},
	)
)

func Init() {
	prometheus.MustRegister(
		HttpRequestsTotal,
		HttpRequestDurationSeconds,
		HttpErrorsTotal,
		ActiveWebsocketConnections,
		DbRequestsTotal,
		DbQueryDurationSeconds,
		DbErrorsTotal,
		CacheOpsTotal,
		ActiveUsersDaily,
		ActiveUsersMonthly,
		MessageSendersDaily,
		MessageSendersMonthly,
		ActiveChatsDaily,
		ActiveChatsMonthly,
		MessagesSentTotal,
	)
}
