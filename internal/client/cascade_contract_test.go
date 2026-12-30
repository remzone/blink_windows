package client

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestPanelCascadeContract(t *testing.T) {
	now := time.Unix(1800000000, 0)
	for _, v := range []string{"legacy", "v1", "v2"} {
		raw, e := os.ReadFile("../../native/mobile/testdata/cascade-" + v + ".json")
		if e != nil {
			t.Fatal(e)
		}
		result, e := Parse(string(raw), now, 0)
		if e != nil || len(result.Profiles) < 2 {
			t.Fatal(v, e)
		}
		if v == "legacy" {
			continue
		}
		if len(result.Profiles) != 3 || result.Profiles[2].Kind != "cascade" {
			t.Fatal("missing cascade", v)
		}
		candidate, err := ConnectionProfile(result.Profiles[2], DefaultVKOptions(), RoutingOptions{Mode: "selected", Include: "example.org", Exclude: "private.example.org"})
		if err != nil || !strings.Contains(string(candidate.Routing), "private.example.org") {
			t.Fatal("selected routing lost", err)
		}
		raw = []byte(strings.ReplaceAll(string(raw), "blink.cascade."+v, "blink.cascade.v99"))
		if _, e = Parse(string(raw), now, 0); e == nil {
			t.Fatal("partial managed import")
		}
	}
}

func TestManualAndAutomaticTransports(t *testing.T) {
	raw, e := os.ReadFile("../../native/mobile/testdata/cascade-transports.json")
	if e != nil {
		t.Fatal(e)
	}
	now := time.Unix(1800000000, 0)
	result, e := Parse(string(raw), now, 0)
	if e != nil || len(result.Profiles) != 8 {
		t.Fatal("expected two base profiles plus six transports", e)
	}
	for i, p := range result.Profiles[2:] {
		if p.Kind != "cascade" || !strings.Contains(p.Name, []string{"Авто", "direct", "vk_turn", "rtc", "wbstream", "telemost"}[i]) {
			t.Fatal("unexpected transport choice", i, p.Name)
		}
	}
}
