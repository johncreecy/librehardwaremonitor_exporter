# LibreHardwareMonitor Prometheus Exporter

A Go-based Prometheus exporter that retrieves hardware monitoring data from LibreHardwareMonitor and exposes it as Prometheus metrics.

## Features

- Fetches JSON data from LibreHardwareMonitor's HTTP endpoint
- Exposes hardware sensor data as Prometheus metrics
- Supports various sensor types: Temperature, Voltage, Fan, Clock, Power, Load, etc.
- Provides current, minimum, and maximum values for each sensor
- Includes health check metric to monitor data source availability

## Prerequisites

- Go 1.21 or later
- LibreHardwareMonitor running with HTTP server enabled
- Network access to the LibreHardwareMonitor HTTP endpoint

## Installation

1. Clone this repository:
```bash
git clone <repository-url>
cd librehardwaremonitor-prometheus-exporter
```

2. Install dependencies:
```bash
go mod tidy
```

3. Build the executable:
```bash
go build -o librehardwaremonitor-exporter.exe
```

## Configuration

The exporter is configured to fetch data from `http://192.168.60.124:8085/data.json` by default. You can modify the URL in `main.go` if needed.

## Usage

1. Start LibreHardwareMonitor with HTTP server enabled:
   - Launch LibreHardwareMonitor
   - Enable the HTTP server in the settings
   - Note the IP address and port (default: 8085)

2. Run the exporter:
```bash
./librehardwaremonitor-exporter.exe
```

3. Access the metrics:
   - Web interface: http://localhost:8080
   - Metrics endpoint: http://localhost:8080/metrics

## Metrics

The exporter provides the following Prometheus metrics:

### `librehardwaremonitor_sensor_value`
Current value of a hardware sensor.
- **Labels**: `sensor_id`, `sensor_name`, `sensor_type`, `unit`

### `librehardwaremonitor_sensor_min`
Minimum value of a hardware sensor.
- **Labels**: `sensor_id`, `sensor_name`, `sensor_type`, `unit`

### `librehardwaremonitor_sensor_max`
Maximum value of a hardware sensor.
- **Labels**: `sensor_id`, `sensor_name`, `sensor_type`, `unit`

### `librehardwaremonitor_up`
Health check metric indicating whether the LibreHardwareMonitor data source is accessible.
- **Value**: 1 if accessible, 0 if not accessible

## Sensor Types Supported

The exporter supports various sensor types from LibreHardwareMonitor:

- **Temperature**: CPU, GPU, motherboard, storage temperatures
- **Voltage**: CPU core voltages, motherboard voltages
- **Fan**: CPU, GPU, case fan speeds
- **Clock**: CPU, GPU clock speeds
- **Power**: CPU, GPU power consumption
- **Load**: CPU, GPU, memory usage percentages
- **Data**: Memory usage, storage usage
- **Control**: Fan control percentages
- **Level**: Storage health levels
- **Throughput**: Network/PCIe throughput
- **Factor**: CPU multipliers

## Example Prometheus Configuration

Add this to your `prometheus.yml`:

```yaml
scrape_configs:
  - job_name: 'librehardwaremonitor'
    static_configs:
      - targets: ['localhost:8080']
    scrape_interval: 15s
```

## Example Queries

### CPU Temperature
```
librehardwaremonitor_sensor_value{sensor_type="Temperature", sensor_name=~"Core.*"}
```

### GPU Power Consumption
```
librehardwaremonitor_sensor_value{sensor_type="Power", sensor_name=~"GPU.*"}
```

### Fan Speeds
```
librehardwaremonitor_sensor_value{sensor_type="Fan"}
```

### Memory Usage
```
librehardwaremonitor_sensor_value{sensor_type="Load", sensor_name=~"Memory.*"}
```

## Troubleshooting

1. **Connection refused**: Ensure LibreHardwareMonitor is running with HTTP server enabled
2. **No metrics**: Check that the LibreHardwareMonitor endpoint is accessible
3. **Invalid data**: Verify the JSON structure matches the expected format

## Development

To modify the exporter:

1. Edit `main.go` to change the data source URL or add new metrics
2. Run `go mod tidy` to update dependencies
3. Build with `go build -o librehardwaremonitor-exporter.exe`

## License

This project is licensed under the MIT License.