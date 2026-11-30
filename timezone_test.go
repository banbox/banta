package banta

import (
	"bytes"
	"log"
	"strings"
	"testing"
	"time"
)

func TestChanlunDebugDisplaysBarInConfiguredTimezone(t *testing.T) {
	var output bytes.Buffer
	writer := log.Writer()
	log.SetOutput(&output)
	setDebug(true)
	SetDisplayLocation(time.FixedZone("display", 8*3600))
	t.Cleanup(func() {
		log.SetOutput(writer)
		setDebug(false)
		SetDisplayLocation(nil)
	})
	stamp := time.Date(2026, 11, 29, 18, 42, 48, 0, time.UTC).UnixMilli()
	graph := new(CGraph)
	graph.AddBars(1, &Kline{Close: 10, High: 11, Low: 9},
		&Kline{Time: stamp, Close: 15, High: 20, Low: 10},
		&Kline{Close: 10, High: 11, Low: 9})
	graph.Parse()
	if !strings.Contains(output.String(), " +08:00 [2026-11-30T02:42:48+08:00] point ") {
		t.Fatalf("diagnostic timezone: %q", &output)
	}
	if graph.Bars[1].Time != stamp {
		t.Fatal("bar timestamp changed")
	}
}
