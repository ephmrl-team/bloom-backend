package metrics

func ObserveCache(operation string, err error) {
	if err != nil {
		CacheOpsTotal.WithLabelValues(operation, "error").Inc()
		return
	}
	CacheOpsTotal.WithLabelValues(operation, "ok").Inc()
}
