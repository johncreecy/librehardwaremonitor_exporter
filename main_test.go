package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestParseValue(t *testing.T) {
	tests := []struct {
		in   string
		val  float64
		unit string
		ok   bool
	}{
		{"45.2 °C", 45.2, "°C", true},
		{"0 RPM", 0, "RPM", true},
		{"-5.0 °C", -5, "°C", true},
		{"45,2 °C", 45.2, "°C", true},
		{"100 %", 100, "%", true},
		{"12", 12, "", true},
		{"1.5 GB/s", 1.5, "GB/s", true},
		{"", 0, "", false},
		{"-", 0, "", false},
		{"abc", 0, "", false},
	}
	for _, tt := range tests {
		v, u, ok := parseValue(tt.in)
		if v != tt.val || u != tt.unit || ok != tt.ok {
			t.Errorf("parseValue(%q) = (%v, %q, %v), want (%v, %q, %v)", tt.in, v, u, ok, tt.val, tt.unit, tt.ok)
		}
	}
}

const sample = `{"id":0,"Text":"Sensor","Children":[{"id":1,"Text":"PC","Children":[
 {"id":2,"Text":"Fan #1","Min":"0 RPM","Value":"0 RPM","Max":"1200 RPM","SensorId":"/fan/0","Type":"Fan"},
 {"id":3,"Text":"Core","Min":"30.0 °C","Value":"45.5 °C","Max":"-","SensorId":"/cpu/temp/0","Type":"Temperature"},
 {"id":4,"Text":"Group","Value":""}]}]}`

func newCollector(t *testing.T, status int, body string) *collector {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return &collector{url: srv.URL, client: &http.Client{Timeout: time.Second}}
}

func TestCollect(t *testing.T) {
	c := newCollector(t, 200, sample)
	want := `
# HELP librehardwaremonitor_up Whether the LibreHardwareMonitor data source is up
# TYPE librehardwaremonitor_up gauge
librehardwaremonitor_up 1
# HELP lhm_exporter_sensors Number of sensors exported in the last successful scrape
# TYPE lhm_exporter_sensors gauge
lhm_exporter_sensors 2
# HELP librehardwaremonitor_sensor_value Current value of a hardware sensor
# TYPE librehardwaremonitor_sensor_value gauge
librehardwaremonitor_sensor_value{sensor_id="/cpu/temp/0",sensor_name="Core",sensor_type="Temperature",unit="°C"} 45.5
librehardwaremonitor_sensor_value{sensor_id="/fan/0",sensor_name="Fan #1",sensor_type="Fan",unit="RPM"} 0
# HELP librehardwaremonitor_sensor_min Minimum value of a hardware sensor
# TYPE librehardwaremonitor_sensor_min gauge
librehardwaremonitor_sensor_min{sensor_id="/cpu/temp/0",sensor_name="Core",sensor_type="Temperature",unit="°C"} 30
librehardwaremonitor_sensor_min{sensor_id="/fan/0",sensor_name="Fan #1",sensor_type="Fan",unit="RPM"} 0
# HELP librehardwaremonitor_sensor_max Maximum value of a hardware sensor
# TYPE librehardwaremonitor_sensor_max gauge
librehardwaremonitor_sensor_max{sensor_id="/fan/0",sensor_name="Fan #1",sensor_type="Fan",unit="RPM"} 1200
`
	if err := testutil.CollectAndCompare(c, strings.NewReader(want),
		"librehardwaremonitor_up", "librehardwaremonitor_sensor_value", "librehardwaremonitor_sensor_min",
		"librehardwaremonitor_sensor_max", "lhm_exporter_sensors"); err != nil {
		t.Error(err)
	}
}

func TestCollectDown(t *testing.T) {
	c := newCollector(t, 500, "")
	want := `
# HELP librehardwaremonitor_up Whether the LibreHardwareMonitor data source is up
# TYPE librehardwaremonitor_up gauge
librehardwaremonitor_up 0
`
	if err := testutil.CollectAndCompare(c, strings.NewReader(want), "librehardwaremonitor_up"); err != nil {
		t.Error(err)
	}
	if got := c.errors.Load(); got != 1 {
		t.Errorf("errors = %d, want 1", got)
	}
	var _ prometheus.Collector = c
}
