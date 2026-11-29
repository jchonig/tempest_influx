package main

import (
	"net"
	"strconv"
	"testing"
)

// Samples follow the WeatherFlow UDP API v171 message layouts.
const obsSt = `{"serial_number":"ST-00000512","type":"obs_st","hub_sn":"HB-00013030",
"obs":[[1588948614,0.18,0.22,0.27,144,6,1017.57,22.37,50.26,328,0.03,3,0.000000,1,7,2,2.410,1]],
"firmware_revision":129}`

const rapidWind = `{"serial_number":"SK-00008453","type":"rapid_wind","hub_sn":"HB-00000001",
"ob":[1493322445,2.3,128]}`

var testAddr = &net.UDPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 50222}

func withOpts(t *testing.T, c Config) {
	t.Helper()
	saved := opts
	opts = &c
	t.Cleanup(func() { opts = saved })
}

func parse(t *testing.T, msg string) *InfluxData {
	t.Helper()
	m, err := tempest(testAddr, []byte(msg), len(msg))
	if err != nil {
		t.Fatalf("tempest: %v", err)
	}
	return m
}

func TestObsSt(t *testing.T) {
	withOpts(t, Config{Influx_Bucket: "weather"})
	m := parse(t, obsSt)

	if m.Name != "weather" || m.Bucket != "weather" || m.Timestamp != 1588948614 {
		t.Errorf("got name %q bucket %q timestamp %d", m.Name, m.Bucket, m.Timestamp)
	}
	if got := m.Tags["station"]; got != "ST-00000512" {
		t.Errorf("station tag = %q", got)
	}
	want := map[string]string{
		"battery":            "2.41",
		"illuminance":        "328",
		"p":                  "1017.57",
		"precipitation":      "0.00",
		"precipitation_type": "1",
		"solar_radiation":    "3",
		"strike_count":       "2",
		"strike_distance":    "7",
		"temp":               "22.37",
		"uv":                 "0.03",
		"wind_avg":           "0.22",
		"wind_direction":     "144",
		"wind_gust":          "0.27",
		"wind_lull":          "0.18",
	}
	for k, v := range want {
		if got := m.Fields[k]; got != v {
			t.Errorf("field %s = %q, want %q", k, got, v)
		}
	}
	if len(m.Fields) != len(want)+1 {
		t.Errorf("got %d fields, want %d: %v", len(m.Fields), len(want)+1, m.Fields)
	}
	// Dew point for 22.37 C at 50.26% RH is about 11.5 C.
	dp, err := strconv.ParseFloat(m.Fields["dew_point"], 64)
	if err != nil || dp < 11 || dp > 12 {
		t.Errorf("dew_point = %q", m.Fields["dew_point"])
	}
}

func TestRapidWind(t *testing.T) {
	tests := []struct {
		name   string
		opts   Config
		bucket string
		sent   bool
	}{
		{"disabled", Config{Influx_Bucket: "weather"}, "", false},
		{"default bucket", Config{Influx_Bucket: "weather", Rapid_Wind: true}, "weather", true},
		{"own bucket", Config{Influx_Bucket: "weather", Rapid_Wind: true,
			Influx_Bucket_Rapid_Wind: "wind"}, "wind", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			withOpts(t, tt.opts)
			m := parse(t, rapidWind)
			if !tt.sent {
				if m.Timestamp != 0 {
					t.Errorf("rapid_wind sent while disabled: %+v", m)
				}
				return
			}
			if m.Timestamp != 1493322445 || m.Bucket != tt.bucket {
				t.Errorf("got timestamp %d bucket %q", m.Timestamp, m.Bucket)
			}
			if m.Fields["rapid_wind_speed"] != "2.30" || m.Fields["rapid_wind_direction"] != "128" {
				t.Errorf("fields = %v", m.Fields)
			}
			if m.Tags["station"] != "SK-00008453" {
				t.Errorf("tags = %v", m.Tags)
			}
		})
	}
}

// Message types the program doesn't forward produce no data point.
func TestIgnoredTypes(t *testing.T) {
	withOpts(t, Config{Rapid_Wind: true})
	for name, msg := range map[string]string{
		"evt_precip": `{"serial_number":"SK-00008453","type":"evt_precip","hub_sn":"HB-00000001","evt":[1493322445]}`,
		"evt_strike": `{"serial_number":"AR-00004049","type":"evt_strike","hub_sn":"HB-00000001","evt":[1493322445,27,3848]}`,
		"device_status": `{"serial_number":"AR-00004049","type":"device_status","hub_sn":"HB-00000001",` +
			`"timestamp":1510855923,"uptime":2189,"voltage":3.50,"firmware_revision":17,"rssi":-17,` +
			`"hub_rssi":-87,"sensor_status":0,"debug":0}`,
		"hub_status": `{"serial_number":"HB-00000001","type":"hub_status","firmware_revision":"35",` +
			`"uptime":1670133,"rssi":-62,"timestamp":1495724691,"reset_flags":"BOR,PIN,POR","seq":48,` +
			`"fs":[1,0,15675411,524288],"radio_stats":[2,1,0,3,2839],"mqtt_stats":[1,0]}`,
		"unknown": `{"type":"obs_future","obs":[[1,2,3]]}`,
	} {
		t.Run(name, func(t *testing.T) {
			if m := parse(t, msg); m.Timestamp != 0 {
				t.Errorf("got a data point: %+v", m)
			}
		})
	}
}

func TestInvalidJSON(t *testing.T) {
	withOpts(t, Config{})
	msg := `{"type":"obs_st",`
	if _, err := tempest(testAddr, []byte(msg), len(msg)); err == nil {
		t.Error("no error for truncated JSON")
	}
}

func TestMalformedObservations(t *testing.T) {
	withOpts(t, Config{Rapid_Wind: true})
	for name, msg := range map[string]string{
		"obs_st without obs":        `{"type":"obs_st","serial_number":"ST-1"}`,
		"obs_st with empty obs":     `{"type":"obs_st","obs":[[]]}`,
		"obs_st with short obs":     `{"type":"obs_st","obs":[[1588948614,0.18,0.22]]}`,
		"obs_st with null time":     `{"type":"obs_st","obs":[[null,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]]}`,
		"rapid_wind without ob":     `{"type":"rapid_wind"}`,
		"rapid_wind with short ob":  `{"type":"rapid_wind","ob":[1493322445,2.3]}`,
		"rapid_wind with null time": `{"type":"rapid_wind","ob":[null,2.3,128]}`,
	} {
		t.Run(name, func(t *testing.T) {
			m, err := tempest(testAddr, []byte(msg), len(msg))
			if err == nil {
				t.Errorf("no error, got %+v", m)
			}
		})
	}
}

// Readings the hub sends as null are left out rather than sent as 0.
func TestObsStNulls(t *testing.T) {
	withOpts(t, Config{})
	msg := `{"serial_number":"ST-00000512","type":"obs_st",
"obs":[[1588948614,0.18,0.22,0.27,144,6,1017.57,null,50.26,328,0.03,3,0,0,null,0,2.410,1]]}`
	m := parse(t, msg)
	for _, f := range []string{"temp", "dew_point", "strike_distance"} {
		if v, ok := m.Fields[f]; ok {
			t.Errorf("field %s = %q, want it left out", f, v)
		}
	}
	if m.Fields["p"] != "1017.57" || m.Fields["strike_count"] != "0" {
		t.Errorf("fields = %v", m.Fields)
	}
}
