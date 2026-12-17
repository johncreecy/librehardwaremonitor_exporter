// Command librehardwaremonitor_exporter scrapes the JSON endpoint of
// LibreHardwareMonitor's remote web server and exposes the sensors as
// Prometheus metrics.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/collectors/version"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// SensorData represents a node in the LibreHardwareMonitor data.json tree.
type SensorData struct {
	ID       int          `json:"id"`
	Text     string       `json:"Text"`
	Min      string       `json:"Min"`
	Value    string       `json:"Value"`
	Max      string       `json:"Max"`
	ImageURL string       `json:"ImageURL"`
	SensorId string       `json:"SensorId,omitempty"`
	Type     string       `json:"Type,omitempty"`
	Children []SensorData `json:"Children,omitempty"`
}

var (
	sensorLabels = []string{"sensor_id", "sensor_name", "sensor_type", "unit"}

	valueDesc = prometheus.NewDesc("librehardwaremonitor_sensor_value", "Current value of a hardware sensor", sensorLabels, nil)
	minDesc   = prometheus.NewDesc("librehardwaremonitor_sensor_min", "Minimum value of a hardware sensor", sensorLabels, nil)
	maxDesc   = prometheus.NewDesc("librehardwaremonitor_sensor_max", "Maximum value of a hardware sensor", sensorLabels, nil)
	upDesc    = prometheus.NewDesc("librehardwaremonitor_up", "Whether the LibreHardwareMonitor data source is up", nil, nil)

	scrapeDurationDesc = prometheus.NewDesc("lhm_exporter_scrape_duration_seconds", "Time taken to fetch and parse data from LibreHardwareMonitor", nil, nil)
	scrapeErrorsDesc   = prometheus.NewDesc("lhm_exporter_scrape_errors_total", "Total number of failed fetches from LibreHardwareMonitor", nil, nil)
	sensorsDesc        = prometheus.NewDesc("lhm_exporter_sensors", "Number of sensors exported in the last successful scrape", nil, nil)

	// valueRe matches strings such as "45.2 °C", "-3 W" or "1,234 RPM".
	valueRe = regexp.MustCompile(`^\s*(-?[0-9]+(?:[.,][0-9]+)?)\s*(.*?)\s*$`)
)

// parseValue extracts the numeric value and unit from a sensor string such as
// "45.2 °C". ok is false when the string holds no number (e.g. "" or "-").
func parseValue(s string) (value float64, unit string, ok bool) {
	m := valueRe.FindStringSubmatch(s)
	if m == nil {
		return 0, "", false
	}
	// Some locales render the decimal separator as a comma.
	v, err := strconv.ParseFloat(strings.Replace(m[1], ",", ".", 1), 64)
	if err != nil {
		return 0, "", false
	}
	return v, m[2], true
}

// collector fetches the sensor tree on every scrape, so concurrent scrapes
// never share state.
type collector struct {
	url    string
	client *http.Client
	errors atomic.Uint64
}

func (c *collector) Describe(ch chan<- *prometheus.Desc) {
	ch <- valueDesc
	ch <- minDesc
	ch <- maxDesc
	ch <- upDesc
	ch <- scrapeDurationDesc
	ch <- scrapeErrorsDesc
	ch <- sensorsDesc
}

func (c *collector) Collect(ch chan<- prometheus.Metric) {
	start := time.Now()
	defer func() {
		ch <- prometheus.MustNewConstMetric(scrapeDurationDesc, prometheus.GaugeValue, time.Since(start).Seconds())
		ch <- prometheus.MustNewConstMetric(scrapeErrorsDesc, prometheus.CounterValue, float64(c.errors.Load()))
	}()

	data, err := c.fetch()
	if err != nil {
		c.errors.Add(1)
		log.Printf("error fetching data: %v", err)
		ch <- prometheus.MustNewConstMetric(upDesc, prometheus.GaugeValue, 0)
		return
	}
	ch <- prometheus.MustNewConstMetric(upDesc, prometheus.GaugeValue, 1)
	seen := map[string]bool{}
	emit(ch, data, seen)
	ch <- prometheus.MustNewConstMetric(sensorsDesc, prometheus.GaugeValue, float64(len(seen)))
}

func (c *collector) fetch() (*SensorData, error) {
	resp, err := c.client.Get(c.url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status: %d", resp.StatusCode)
	}

	var data SensorData
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}
	return &data, nil
}

// emit walks the sensor tree and sends a metric for every sensor reading.
// seen guards against duplicate label sets, which Prometheus rejects.
func emit(ch chan<- prometheus.Metric, s *SensorData, seen map[string]bool) {
	if s.SensorId != "" && s.Type != "" {
		value, unit, ok := parseValue(s.Value)
		if ok {
			key := s.SensorId + "\x00" + s.Text + "\x00" + s.Type + "\x00" + unit
			if !seen[key] {
				seen[key] = true
				labels := []string{s.SensorId, s.Text, s.Type, unit}
				ch <- prometheus.MustNewConstMetric(valueDesc, prometheus.GaugeValue, value, labels...)
				if v, _, ok := parseValue(s.Min); ok {
					ch <- prometheus.MustNewConstMetric(minDesc, prometheus.GaugeValue, v, labels...)
				}
				if v, _, ok := parseValue(s.Max); ok {
					ch <- prometheus.MustNewConstMetric(maxDesc, prometheus.GaugeValue, v, labels...)
				}
			}
		}
	}
	for i := range s.Children {
		emit(ch, &s.Children[i], seen)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	dataURL := flag.String("lhm-url", envOr("LHM_URL", "http://localhost:8085/data.json"), "LibreHardwareMonitor data.json URL (env LHM_URL)")
	listen := flag.String("listen", envOr("LISTEN_ADDR", ":8080"), "address to listen on (env LISTEN_ADDR)")
	timeout := flag.Duration("timeout", 5*time.Second, "timeout for requests to LibreHardwareMonitor")
	flag.Parse()

	reg := prometheus.NewRegistry()
	reg.MustRegister(
		&collector{url: *dataURL, client: &http.Client{Timeout: *timeout}},
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		version.NewCollector("lhm_exporter"),
	)

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.InstrumentMetricHandler(reg, promhttp.HandlerFor(reg, promhttp.HandlerOpts{Registry: reg})))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `<html>
<head><title>LibreHardwareMonitor Exporter</title></head>
<body>
<h1>LibreHardwareMonitor Exporter</h1>
<p><a href="/metrics">Metrics</a></p>
</body>
</html>`)
	})

	srv := &http.Server{Addr: *listen, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Printf("Starting LibreHardwareMonitor exporter on %s", *listen)
	log.Printf("Fetching data from: %s", *dataURL)
	log.Fatal(srv.ListenAndServe())
}
