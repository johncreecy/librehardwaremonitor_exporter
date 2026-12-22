# LibreHardwareMonitor Prometheus Exporter

A Go-based Prometheus exporter that retrieves hardware monitoring data from [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor) and exposes it as Prometheus metrics.

> This project is not affiliated with the LibreHardwareMonitor project. It only reads the JSON served by LibreHardwareMonitor's remote web server.

![Grafana gaming dashboard showing GPU and CPU temperature, load and power under load](docs/dashboard-gaming.png)

The screenshot is the included [Grafana dashboard](#grafana-dashboards), shown while a game is running.

## Features

- Fetches JSON data from LibreHardwareMonitor's HTTP endpoint
- Exposes hardware sensor data as Prometheus metrics
- Supports various sensor types: Temperature, Voltage, Fan, Clock, Power, Load, etc.
- Provides current, minimum, and maximum values for each sensor
- Includes health check metric to monitor data source availability

## Prerequisites

- Go 1.26 or later (to build)
- LibreHardwareMonitor running with HTTP server enabled
- Network access to the LibreHardwareMonitor HTTP endpoint

## Installation

Prebuilt binaries for Linux (amd64, arm64, armv7) and Windows (amd64) are on the [Releases page](https://github.com/johncreecy/librehardwaremonitor_exporter/releases), with a `SHA256SUMS` file to check them against.

Or clone and build (set `GOOS`/`GOARCH` to cross-compile, e.g. `GOOS=linux GOARCH=arm64` for a Raspberry Pi 4/5, or `GOARCH=arm` for older models):

```bash
git clone https://github.com/johncreecy/librehardwaremonitor_exporter.git
cd librehardwaremonitor_exporter
go build -o librehardwaremonitor_exporter
```

### Container build (only Docker needed)

Tests and builds run inside containers, so no Go toolchain is required:

```bash
scripts/build.sh test       # gofmt, go vet, go test
scripts/build.sh binaries   # linux amd64/arm64/armv7 and windows amd64 into ./out
scripts/build.sh image      # runtime image for this machine
```

### Docker

Run the published image from Docker Hub. The same image is on `ghcr.io/johncreecy/librehardwaremonitor_exporter`. Use the IP of the machine running LibreHardwareMonitor, and keep the quotes:

```bash
docker run -d --name librehardwaremonitor_exporter --restart unless-stopped \
  -p 127.0.0.1:8080:8080 -e LHM_URL="http://192.168.1.50:8085/data.json" \
  johncreecy/librehardwaremonitor_exporter:latest
```

`127.0.0.1:` publishes the port on this machine only. If Prometheus runs on another host, publish on that machine's LAN address instead (for example `-p 192.168.1.10:8080:8080`). The endpoint has no authentication, so keep it off the internet.

To run an image you built yourself with `scripts/build.sh image`, use `librehardwaremonitor_exporter:dev` instead.

## Configuration

| Flag | Environment variable | Default | Description |
|------|----------------------|---------|-------------|
| `-lhm-url` | `LHM_URL` | `http://localhost:8085/data.json` | LibreHardwareMonitor data endpoint |
| `-listen` | `LISTEN_ADDR` | `:8080` | Address the exporter listens on |
| `-timeout` | | `5s` | Timeout for requests to LibreHardwareMonitor |

## Usage

### Manual Execution

1. Start LibreHardwareMonitor with HTTP server enabled:
   - Launch LibreHardwareMonitor
   - Enable the HTTP server in the settings
   - Note the IP address and port (default: 8085)

2. Run the exporter, pointing it at LibreHardwareMonitor:
```bash
./librehardwaremonitor_exporter -lhm-url http://<host>:8085/data.json
```

3. Access the metrics:
   - Web interface: http://localhost:8080
   - Metrics endpoint: http://localhost:8080/metrics

### Systemd Service

1. Create a systemd service file:
```bash
sudo nano /etc/systemd/system/librehardwaremonitor_exporter.service
```

2. Add the following content:
```ini
[Unit]
Description=LibreHardwareMonitor Prometheus Exporter
After=network.target

[Service]
Type=simple
User=librehardwaremonitor
Group=librehardwaremonitor
WorkingDirectory=/opt/librehardwaremonitor_exporter
ExecStart=/opt/librehardwaremonitor_exporter/librehardwaremonitor_exporter -lhm-url http://<host>:8085/data.json
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

3. Create the user and directory:
```bash
sudo useradd -r -s /bin/false librehardwaremonitor
sudo mkdir -p /opt/librehardwaremonitor_exporter
sudo cp librehardwaremonitor_exporter /opt/librehardwaremonitor_exporter/
sudo chown -R librehardwaremonitor:librehardwaremonitor /opt/librehardwaremonitor_exporter
```

4. Enable and start the service:
```bash
sudo systemctl daemon-reload
sudo systemctl enable librehardwaremonitor_exporter
sudo systemctl start librehardwaremonitor_exporter
```

5. Check service status:
```bash
sudo systemctl status librehardwaremonitor_exporter
```

6. View logs:
```bash
sudo journalctl -u librehardwaremonitor_exporter -f
```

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

### Exporter metrics

| Metric | Description |
|--------|-------------|
| `lhm_exporter_scrape_duration_seconds` | Time spent fetching and parsing LibreHardwareMonitor data |
| `lhm_exporter_scrape_errors_total` | Total failed fetches from LibreHardwareMonitor |
| `lhm_exporter_sensors` | Number of sensors exported in the last successful scrape |
| `lhm_exporter_build_info` | Version, revision and Go version of the exporter |
| `go_*`, `process_*` | Go runtime and process metrics |
| `promhttp_metric_handler_requests_total` | `/metrics` requests by HTTP status |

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

## Grafana dashboards

Two ready-made dashboards are in [`grafana/`](grafana/). Import either one in Grafana with **Dashboards → New → Import → Upload JSON file**, then pick your Prometheus datasource.

| File | For |
|------|-----|
| [`librehardwaremonitor-gaming.json`](grafana/librehardwaremonitor-gaming.json) | A gaming PC: GPU and CPU temperature, load, VRAM and power gauges on one screen, with collapsible sections for the detail. |
| [`librehardwaremonitor-homelab.json`](grafana/librehardwaremonitor-homelab.json) | One or more machines: a per-host table (CPU, RAM, drives, power) plus trend graphs. |

Both have a **Host** dropdown that filters by the Prometheus `instance` label. To show a friendly name instead of `address:port`, add a label to the scrape target and change the dropdown to use it:

```yaml
static_configs:
  - targets: ['gaming-pc.lan:8080']
    labels:
      host: gaming-pc
```

Panels pick sensors by their `sensor_id` path (for example `/intelcpu/0/...`, `/amdcpu/0/...`, `/gpu-nvidia/0/...`, `/nvme/0/...`), so a panel stays empty if your hardware reports a different sensor. Temperature readings of 200 °C or more are ignored, because some GPUs report 255 when a sensor is unavailable. Open an issue with the output of `curl -s localhost:8080/metrics | grep sensor_value` if something you expect is missing.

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

1. **Connection refused**: Ensure LibreHardwareMonitor is running with HTTP server enabled and `-lhm-url` is correct. `librehardwaremonitor_up` will be `0` while it is unreachable
2. **No metrics**: Check that the LibreHardwareMonitor endpoint is accessible
3. **Invalid data**: Verify `-lhm-url` returns LibreHardwareMonitor's `data.json`
4. **Service won't start**: Check logs with `sudo journalctl -u librehardwaremonitor_exporter -f`
5. **Permission denied**: Ensure the service user has proper permissions

## Development

```bash
go vet ./...
go test ./...
```

## License

This project is licensed under the MIT License.