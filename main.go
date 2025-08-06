package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"regexp"
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// SensorData represents the structure of the JSON response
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

// Prometheus metrics
var (
	sensorValue = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "librehardwaremonitor_sensor_value",
			Help: "Current value of a hardware sensor",
		},
		[]string{"sensor_id", "sensor_name", "sensor_type", "unit"},
	)

	sensorMin = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "librehardwaremonitor_sensor_min",
			Help: "Minimum value of a hardware sensor",
		},
		[]string{"sensor_id", "sensor_name", "sensor_type", "unit"},
	)

	sensorMax = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "librehardwaremonitor_sensor_max",
			Help: "Maximum value of a hardware sensor",
		},
		[]string{"sensor_id", "sensor_name", "sensor_type", "unit"},
	)

	up = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "librehardwaremonitor_up",
			Help: "Whether the LibreHardwareMonitor data source is up",
		},
	)
)

func init() {
	prometheus.MustRegister(sensorValue)
	prometheus.MustRegister(sensorMin)
	prometheus.MustRegister(sensorMax)
	prometheus.MustRegister(up)
}

// parseValue extracts numeric value and unit from a sensor value string
func parseValue(valueStr string) (float64, string) {
	if valueStr == "" {
		return 0, ""
	}

	// Remove common units and extract numeric value
	re := regexp.MustCompile(`^([0-9]+\.?[0-9]*)\s*([A-Za-z/%°]+)?$`)
	matches := re.FindStringSubmatch(valueStr)
	if len(matches) < 2 {
		return 0, ""
	}

	value, err := strconv.ParseFloat(matches[1], 64)
	if err != nil {
		return 0, ""
	}

	unit := ""
	if len(matches) > 2 {
		unit = matches[2]
	}

	return value, unit
}

// processSensor recursively processes sensor data and extracts metrics
func processSensor(sensor SensorData) {
	// Only process sensors that have a SensorId (actual sensor data)
	if sensor.SensorId != "" && sensor.Type != "" {
		value, unit := parseValue(sensor.Value)
		minValue, _ := parseValue(sensor.Min)
		maxValue, _ := parseValue(sensor.Max)

		// Create labels for the metric
		labels := prometheus.Labels{
			"sensor_id":   sensor.SensorId,
			"sensor_name": sensor.Text,
			"sensor_type": sensor.Type,
			"unit":        unit,
		}

		// Only record if we have a valid value
		if !math.IsNaN(value) && value != 0 {
			sensorValue.With(labels).Set(value)
		}
		if !math.IsNaN(minValue) && minValue != 0 {
			sensorMin.With(labels).Set(minValue)
		}
		if !math.IsNaN(maxValue) && maxValue != 0 {
			sensorMax.With(labels).Set(maxValue)
		}
	}

	// Recursively process children
	for _, child := range sensor.Children {
		processSensor(child)
	}
}

// fetchData retrieves sensor data from LibreHardwareMonitor
func fetchData(url string) (*SensorData, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch data: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP request failed with status: %d", resp.StatusCode)
	}

	var data SensorData
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %v", err)
	}

	return &data, nil
}

// metricsHandler handles the /metrics endpoint
func metricsHandler(dataURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Reset all metrics
		sensorValue.Reset()
		sensorMin.Reset()
		sensorMax.Reset()

		// Fetch data from LibreHardwareMonitor
		data, err := fetchData(dataURL)
		if err != nil {
			log.Printf("Error fetching data: %v", err)
			up.Set(0)
			promhttp.Handler().ServeHTTP(w, r)
			return
		}

		// Process the sensor data
		processSensor(*data)

		// Set up status
		up.Set(1)

		// Serve metrics
		promhttp.Handler().ServeHTTP(w, r)
	}
}

func main() {
	dataURL := "http://192.168.60.124:8085/data.json"
	port := ":8080"

	// Set up HTTP server
	http.HandleFunc("/metrics", metricsHandler(dataURL))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `<html>
<head><title>LibreHardwareMonitor Exporter</title></head>
<body>
<h1>LibreHardwareMonitor Exporter</h1>
<p><a href="/metrics">Metrics</a></p>
</body>
</html>`)
	})

	log.Printf("Starting LibreHardwareMonitor exporter on port %s", port)
	log.Printf("Fetching data from: %s", dataURL)
	log.Fatal(http.ListenAndServe(port, nil))
}
