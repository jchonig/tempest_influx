package main

import (
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

var opts *Config

// Shared by all sends, with a timeout so a stalled InfluxDB doesn't
// leave sends waiting forever.
var httpClient = &http.Client{Timeout: 10 * time.Second}

// packet converts one UDP broadcast and posts it to base, which isn't
// modified: packets are handled concurrently.
func packet(base *url.URL, addr *net.UDPAddr, b []byte, n int) {
	m, err := tempest(addr, b, n)
	if err != nil {
		log.Printf("%v", err)
		return
	}
	if m.Timestamp == 0 {
		return
	}
	if opts.Debug {
		log.Printf("InfluxData %+v", m)
	}

	line := m.Marshal()
	if opts.Verbose {
		log.Printf("POST %s", line)
	}

	target := *base
	if m.Bucket != "" {
		query := target.Query()
		query.Set("bucket", m.Bucket)
		target.RawQuery = query.Encode()
	}

	request, err := http.NewRequest("POST", target.String(), strings.NewReader(line))
	if err != nil {
		log.Printf("NewRequest: %v", err)
		return
	}
	request.Header.Set("Authorization", "Token "+opts.Influx_Token)

	if opts.Noop {
		log.Printf("NOOP %s", target.String())
		return
	}
	if opts.Verbose {
		log.Printf("POST %s", target.String())
	}

	resp, err := httpClient.Do(request)
	if err != nil {
		log.Printf("Posting to %s: %v", opts.Influx_URL, err)
		return
	}
	if resp.StatusCode >= 400 {
		log.Printf("POST: %s", resp.Status)
	}
	resp.Body.Close()
}

func main() {
	log.SetPrefix("tempest_influx: ")

	// Check for a config path overrride
	var config_dir string = os.Getenv("TEMPEST_INFLUX_CONFIG_DIR")
	if config_dir == "" {
		config_dir = "/config"
	}
	log.Printf("Config Dir: %s", config_dir)
	var err error
	opts, err = LoadConfig(config_dir, "tempest_influx", os.Args[1:])
	if err != nil {
		log.Fatalf("Loading configuration: %v", err)
	}
	if opts.Debug {
		log.Printf("Config %+v", opts)
	}

	sourceAddr, err := net.ResolveUDPAddr("udp", opts.Listen_Address)
	if err != nil {
		log.Fatalf("Could not resolve source address: %s: %s", opts.Listen_Address, err)
	}

	sourceConn, err := net.ListenUDP("udp", sourceAddr)
	if err != nil {
		log.Fatalf("Could not listen on address: %s: %s", opts.Listen_Address, err)
	}

	defer sourceConn.Close()

	influxURL, err := url.Parse(opts.Influx_URL)
	if err != nil {
		log.Fatalf("Invalid InfluxDB URL %q: %v", opts.Influx_URL, err)
	}

	// Set query arguments
	query := influxURL.Query()
	query.Set("precision", "s")
	influxURL.RawQuery = query.Encode()

	log.Printf("Starting tempest_influx, Verbose %v Debug %v Listen_Address %v, Influx %v Bucket %s Rapid_Wind %v Rapid_Wind_Bucket %v",
		opts.Verbose,
		opts.Debug,
		opts.Listen_Address,
		influxURL.String(),
		opts.Influx_Bucket,
		opts.Rapid_Wind,
		opts.Influx_Bucket_Rapid_Wind)

	// Read packets
	for {
		b := make([]byte, opts.Buffer)
		n, addr, err := sourceConn.ReadFromUDP(b)
		if err != nil {
			log.Printf("Could not receive a packet: %s", err)
			// Don't spin if the error persists
			time.Sleep(time.Second)
			continue
		}

		if opts.Debug {
			log.Printf("\nRECV %v %d bytes: %s", addr, n, string(b[:n]))
		}

		go packet(influxURL, addr, b, n)
	}
}
