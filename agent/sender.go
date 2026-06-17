package agent

import (
	"log"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/push"
)

type Metric struct {
	Name  string
	Value float64
}

func PushToMimir(metrics []Metric) {

	for _, m := range metrics {

		g := prometheus.NewGauge(prometheus.GaugeOpts{
			Name: m.Name,
			Help: "custom go metric",
		})

		g.Set(m.Value)

		err := push.New("http://localhost:9009", "go-agent").
			Collector(g).
			Grouping("instance", "local").
			Push()

		if err != nil {
			log.Println("push failed:", err)
		} else {
			log.Println("sent:", m.Name, m.Value)
		}
	}
}