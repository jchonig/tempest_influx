package main

import "testing"

func TestMarshal(t *testing.T) {
	m := NewInfluxData()
	m.Name = "weather"
	m.Timestamp = 1588948614
	m.Tags["station"] = "ST-00000512"
	m.Tags["a"] = "b"
	m.Fields["temp"] = "22.37"
	m.Fields["battery"] = "2.41"

	want := "weather,a=b,station=ST-00000512 battery=2.41,temp=22.37 1588948614\n"
	if got := m.Marshal(); got != want {
		t.Errorf("Marshal() = %q, want %q", got, want)
	}
}
