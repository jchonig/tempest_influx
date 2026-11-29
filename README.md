# tempest_influx

Go program to convert WeatherFlow Tempest WX UDP broadcasts to influx
wire protocol.

Image hosted at: `ghcr.io/jchonig/tempest_influx`

The [Tempest Weather
System](https://shop.weatherflow.com/products/tempest) sends UDP
broadcasts with weather data and system status periodically.
This program receives those broadcasts and generates InfluxDB wire
protocol messages to import the data into InfluxDB.

This program will forward selected data to
[InfluxDB](https://www.influxdata.com/) or a
[Telegraf](https://www.influxdata.com/time-series-platform/telegraf/)
proxy.

Docker host networking is required to receive the UDP broadcasts,
unless some type of proxy is used.

## Tempest WX Broadcast Formats

The format of the UDP broadcasts is described in the
[WeatherFlow UDP API documentation](https://weatherflow.github.io/Tempest/api/udp.html).

The reports of interest are the `obs_st` message which has full
weather data and the `rapid_wind` has instantaneous Wind data.
The later is generated every few seconds and the former once a minute.
Readings the hub reports as `null`, such as from a failed sensor, are
left out of the data point instead of being sent as 0. Malformed
reports are logged and skipped.

## Configuration

There are three ways to pass configuration information:

1. An optional YAML configuration file in `/config/tempest_influx.yml`,
   which is read at startup.
2. Environment variables, named `TEMPEST_INFLUX_` followed by the
   upper-cased config key (for example, `influx_url` becomes
   `TEMPEST_INFLUX_INFLUX_URL`). These override the configuration file.
3. Command line flags, as listed in the table below. These override the
   configuration file and environment variables.

| Config key                 | Flag                         | Default        |
| -------------------------- | ---------------------------- | -------------- |
| `buffer`                   | `--buffer`                   | `10240`        |
| `listen_address`           | `--listen_address`           | `:50222`       |
| `influx_url`               | `--influx_url`               | See below      |
| `influx_token`             | `--influx_token`             |                |
| `influx_bucket`            | `--influx_bucket`            |                |
| `influx_bucket_rapid_wind` | `--influx_bucket_rapid_wind` |                |
| `verbose`                  | `-v`, `--verbose`            | `false`        |
| `debug`                    | `-d`, `--debug`              | `false`        |
| `noop`                     | `-n`, `--noop`               | `false`        |
| `rapid_wind`               | `--rapid_wind`               | `false`        |

- `buffer`: read buffer size.
- `listen_address`: address to listen on for UDP broadcasts.
- `influx_url`: InfluxDB write URL; defaults to
  `https://localhost:8086/api/v2/write`.
- `influx_token`: required by *InfluxDB* or *Telegraf* to authenticate
  requests.
- `influx_bucket`: not required if configured on the receiving end.
- `influx_bucket_rapid_wind`: bucket for rapid wind reports.
- `verbose`: verbose logging; enabled when `debug` is set.
- `debug`: debug logging.
- `noop`: do not send packets.
- `rapid_wind`: send rapid wind reports (every 3s).

## TODO

- [ ] Hack around firmware_version being and int and string in
  different packets
- [ ] Optionally send `device_status` and `hub_status` data
  - [ ] Allow specification of a bucket
  - [ ] Structure config?

## Updates and security

- [Renovate](https://docs.renovatebot.com) opens pull requests for new
  `golang:alpine` images (pinned by digest, so each rebuild of it is a
  pull request), Go module updates and GitHub Actions versions. CI
  builds those pull requests but doesn't publish an image for
  Renovate's branches.
- There is no scheduled build. The image is `FROM scratch`, so it only
  changes when the Go toolchain, the Go modules or the code change, and
  each of those arrives as a commit. Run the Build and Push workflow by
  hand to rebuild anyway.
- A scan runs [Trivy](https://trivy.dev) daily, and after each build
  from `main`, on the published image,
  which covers the Go binary's modules and standard library version,
  and reports fixable HIGH and CRITICAL vulnerabilities in the
  repository's Security tab. The scan fails while any are found.

## Development

`make test` checks formatting, runs `go vet`, and runs the unit tests in
the same `golang:alpine` image the `Dockerfile` builds with. CI runs it
on every push and pull request, and only builds the image when it
passes. `make run` builds and runs the program on the host with the
configuration in `config/`.

## Examples

### docker-compose.yml

Following is a sample docker-compose file to run this container.

```yaml
version: "3"

services:
  tempest_influx:
    image: "ghcr.io/jchonig/tempest_influx:latest"
    network_mode: host
    environment:
      TEMPEST_INFLUX_INFLUX_URL: "https://metrics.example.com:8086/api/v2/write"
      TEMPEST_INFLUX_INFLUX_TOKEN: "SOMEARBITRARYSTRING"
      TEMPEST_INFLUX_INFLUX_BUCKET: "weather"
    ports:
      - 50222/udp
```

### Telegraf

The output is designed to be passed to Telegraf for forwarding to
InfluxDB via the influxdb_v2_listener, for example:

```toml
[[inputs.influxdb_v2_listener]]
  service_address = ":8086"
  tls_cert = "/etc/telegraf/keys/cert.pem"
  tls_key = "/etc/telegraf/keys/key.pem"
  token = "SOMEARBITRARYSTRING"
```

## Credits

Core UDP packet processing code based on code in
[udpproxy](https://github.com/Akagi201/udpproxy).
