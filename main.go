package main

import (
	"log"
	"net/http"

	"ct-agent/handler"

	"github.com/prometheus/client_golang/prometheus"
)

var registry = prometheus.NewRegistry()

func main() {

	InitCollectors(registry)

	http.HandleFunc("/metrics", handler.MetricsHandler(registry))

	log.Println("Server started on :9200")
	log.Fatal(http.ListenAndServe(":9200", nil))
}