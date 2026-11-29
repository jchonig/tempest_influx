package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
)

type received struct {
	bucket, precision, auth string
}

func influxServer(t *testing.T) (*url.URL, func() []received) {
	t.Helper()
	var mu sync.Mutex
	var got []received
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		q := r.URL.Query()
		got = append(got, received{q.Get("bucket"), q.Get("precision"), r.Header.Get("Authorization")})
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL + "/api/v2/write?precision=s")
	return u, func() []received {
		mu.Lock()
		defer mu.Unlock()
		return append([]received(nil), got...)
	}
}

// Each report goes to its own bucket, and posting one doesn't change
// the URL used for the next.
func TestPacketBuckets(t *testing.T) {
	tests := []struct {
		name            string
		opts            Config
		wind, obsBucket string
	}{
		{"rapid wind bucket only", Config{Rapid_Wind: true, Influx_Bucket_Rapid_Wind: "wind"}, "wind", ""},
		{"both buckets", Config{Rapid_Wind: true, Influx_Bucket: "weather",
			Influx_Bucket_Rapid_Wind: "wind"}, "wind", "weather"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.opts.Influx_Token = "secret"
			withOpts(t, tt.opts)
			base, got := influxServer(t)
			before := base.String()

			packet(base, testAddr, []byte(rapidWind), len(rapidWind))
			packet(base, testAddr, []byte(obsSt), len(obsSt))

			if base.String() != before {
				t.Errorf("base URL changed to %s", base)
			}
			want := []received{
				{tt.wind, "s", "Token secret"},
				{tt.obsBucket, "s", "Token secret"},
			}
			r := got()
			if len(r) != len(want) {
				t.Fatalf("got %d posts, want %d: %+v", len(r), len(want), r)
			}
			for i := range want {
				if r[i] != want[i] {
					t.Errorf("post %d = %+v, want %+v", i, r[i], want[i])
				}
			}
		})
	}
}

func TestPacketNotSent(t *testing.T) {
	for name, tt := range map[string]struct {
		opts Config
		msg  string
	}{
		"noop":         {Config{Noop: true}, obsSt},
		"ignored type": {Config{}, `{"type":"hub_status"}`},
		"bad report":   {Config{}, `{"type":"obs_st","obs":[[1]]}`},
	} {
		t.Run(name, func(t *testing.T) {
			withOpts(t, tt.opts)
			base, got := influxServer(t)
			packet(base, testAddr, []byte(tt.msg), len(tt.msg))
			if r := got(); len(r) != 0 {
				t.Errorf("got posts %+v", r)
			}
		})
	}
}
