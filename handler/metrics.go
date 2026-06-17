package handler

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func MetricsHandler(registry *prometheus.Registry) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		promhttp.HandlerFor(
			registry,
			promhttp.HandlerOpts{},
		).ServeHTTP(w, r)
	}
}