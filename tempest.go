package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net"

	"github.com/de-wax/go-pkg/dewpoint"
)

var PrecipitationType []string = []string{"none", "rain", "hail", "rain+hail"}

// Observation values are pointers because the hub sends null for a
// reading it doesn't have.
type Report struct {
	StationSerial string       `json:"serial_number,omitempty"`
	ReportType    string       `json:"type"`
	HubSerial     string       `json:"hub_sn,omitempty"`
	Obs           [][]*float64 `json:"obs,omitempty"`
	Ob            []*float64   `json:"ob,omitempty"`
	Uptime        int          `json:"uptime,omitempty"`
	Timestamp     int          `json:"timestamp,omitempty"`
	ResetFlags    string       `json:"reset_flags,omitempty"`
	Seq           int          `json:"seq,omitempty"`
	Fs            []float64    `json:"fs,omitempty"`
	Radio_Stats   []float64    `json:"radio_stats,omitempty"`
	Mqtt_Stats    []float64    `json:"mqtt_stats,omitempty"`
	Voltage       float64      `json:"voltage,omitempty"`
	RSSI          float64      `json:"rssi,omitempty"`
	HubRSSI       float64      `json:"hub_rssi,omitempty"`
	SensorStatus  int          `json:"sensor_status,omitempty"`
	Debug         int          `json:"debug,omitempty"`
}

// An observation value to send to InfluxDB: its index in the report,
// the field name, and whether it is sent rounded to an integer.
type obsField struct {
	index   int
	name    string
	integer bool
}

// obs_st layout from the WeatherFlow UDP API v171. Wind sample
// interval (5) and report interval (17) aren't sent.
const (
	obsStTimestamp   = 0
	obsStTemperature = 7
	obsStHumidity    = 8
	obsStLength      = 18
)

var obsStFields = []obsField{
	{1, "wind_lull", false},          // m/s
	{2, "wind_avg", false},           // m/s
	{3, "wind_gust", false},          // m/s
	{4, "wind_direction", true},      // degrees
	{6, "p", false},                  // station pressure, MB
	{7, "temp", false},               // air temperature, C
	{9, "illuminance", true},         // lux
	{10, "uv", false},                // index
	{11, "solar_radiation", true},    // W/m^2
	{12, "precipitation", false},     // mm over the previous minute
	{13, "precipitation_type", true}, // 0 none, 1 rain, 2 hail, 3 both
	{14, "strike_distance", true},    // km
	{15, "strike_count", true},       // count
	{16, "battery", false},           // volts
}

// rapid_wind layout: timestamp, wind speed (m/s), direction (degrees)
var rapidWindFields = []obsField{
	{1, "rapid_wind_speed", false},
	{2, "rapid_wind_direction", true},
}

func formatValue(v float64, integer bool) string {
	if integer {
		return fmt.Sprintf("%d", int64(math.Round(v)))
	}
	return fmt.Sprintf("%.2f", v)
}

// setFields fills m from the values of one observation, skipping null
// values. The observation must have a timestamp.
func setFields(m *InfluxData, values []*float64, fields []obsField) error {
	if values[0] == nil {
		return fmt.Errorf("observation has no timestamp")
	}
	m.Timestamp = int64(*values[0])
	for _, f := range fields {
		if v := values[f.index]; v != nil {
			m.Fields[f.name] = formatValue(*v, f.integer)
		}
	}
	return nil
}

func tempest_obs_st(report Report, m *InfluxData) error {
	if len(report.Obs) == 0 || len(report.Obs[0]) < obsStLength {
		return fmt.Errorf("obs_st has %d observations, the first with %d values; want %d",
			len(report.Obs), len(firstOrNil(report.Obs)), obsStLength)
	}
	obs := report.Obs[0]
	if err := setFields(m, obs, obsStFields); err != nil {
		return fmt.Errorf("obs_st: %w", err)
	}

	// Calculate Dew Point from RH and Temp
	temp, rh := obs[obsStTemperature], obs[obsStHumidity]
	if temp != nil && rh != nil {
		dp, err := dewpoint.Calculate(*temp, *rh)
		if err != nil {
			log.Printf("dewpoint.Calculate(%f, %f): %v", *temp, *rh, err)
		} else {
			m.Fields["dew_point"] = formatValue(dp, false)
		}
	}
	if opts.Debug {
		log.Printf("OBS_ST %+v %+v", report, m.Fields)
	}
	return nil
}

func tempest_rapid_wind(report Report, m *InfluxData) error {
	if len(report.Ob) < 3 {
		return fmt.Errorf("rapid_wind has %d values; want 3", len(report.Ob))
	}
	if err := setFields(m, report.Ob, rapidWindFields); err != nil {
		return fmt.Errorf("rapid_wind: %w", err)
	}
	if opts.Debug {
		log.Printf("RAPID_WIND %+v %+v", report, m.Fields)
	}
	return nil
}

func firstOrNil(obs [][]*float64) []*float64 {
	if len(obs) == 0 {
		return nil
	}
	return obs[0]
}

// tempest converts a UDP broadcast to an InfluxDB data point. Message
// types that aren't forwarded return a data point with no timestamp.
func tempest(addr *net.UDPAddr, b []byte, n int) (m *InfluxData, err error) {
	var report Report
	decoder := json.NewDecoder(bytes.NewReader(b[:n]))
	err = decoder.Decode(&report)
	if err != nil {
		err = fmt.Errorf("ERROR Could not Unmarshal %d bytes from %v: %v: %v", n, addr, err, string(b[:n]))
		return
	}

	m = NewInfluxData()

	m.Bucket = opts.Influx_Bucket

	switch report.ReportType {
	case "obs_st":
		m.Name = "weather"
		err = tempest_obs_st(report, m)
		m.Tags["station"] = report.StationSerial
	case "rapid_wind":
		if !opts.Rapid_Wind {
			return
		}
		m.Name = "weather"
		err = tempest_rapid_wind(report, m)
		m.Tags["station"] = report.StationSerial
		if opts.Influx_Bucket_Rapid_Wind != "" {
			m.Bucket = opts.Influx_Bucket_Rapid_Wind
		}
	}
	if err != nil {
		err = fmt.Errorf("ERROR from %v: %v: %s", addr, err, string(b[:n]))
		m = nil
	}

	return
}
