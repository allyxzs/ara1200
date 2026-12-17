package main

import (
	"math"
	"testing"
)

func close(a, b float64) bool { return math.Abs(a-b) < 0.01 }

func TestDemoSummary(t *testing.T) {
	s, err := Analyze(DemoDeals())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 13 || s.Open != 8 || s.Won != 3 || s.Lost != 2 {
		t.Fatalf("counts: %+v", s)
	}
	if !close(s.WonValue, 26800) || !close(s.WinRate, 60) || !close(s.AvgTicket, 26800.0/3) {
		t.Fatalf("won/winrate/ticket: %+v", s)
	}
	// weighted: 4800*.10+12500*.10+7600*.30+28900*.30+15400*.55+41200*.60+9800*.80+66500*.85
	want := 480 + 1250 + 2280 + 8670 + 8470 + 24720 + 7840 + 56525.0
	if !close(s.Weighted, want) || !close(s.Forecast, 26800+want) {
		t.Fatalf("weighted %v want %v", s.Weighted, want)
	}
	if s.Stale != 1 {
		t.Fatalf("stale %d want 1", s.Stale)
	}
	found := false
	for _, a := range s.Alerts {
		if a == "stale_deals" {
			found = true
		}
	}
	if !found {
		t.Fatalf("alerts %v", s.Alerts)
	}
	if len(s.TopOpen) != 5 || s.TopOpen[0].Name != "Construtora Alicerce" {
		t.Fatalf("top open %+v", s.TopOpen)
	}
	if len(s.Stages) != 6 || s.Stages[0].Count != 2 || s.Stages[4].Count != 3 {
		t.Fatalf("stages %+v", s.Stages)
	}
}

func TestAnalyzeValidation(t *testing.T) {
	if _, err := Analyze(nil); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := Analyze([]Deal{{Name: "X", Stage: "nope", Value: 1}}); err == nil {
		t.Fatal("bad stage should fail")
	}
	if _, err := Analyze([]Deal{{Name: "X", Stage: "lead", Value: -1}}); err == nil {
		t.Fatal("negative value should fail")
	}
	if _, err := Analyze([]Deal{{Name: "X", Stage: "lead", Value: 1, Probability: 101}}); err == nil {
		t.Fatal("probability >100 should fail")
	}
}

func TestAlertsAndDefaults(t *testing.T) {
	s, err := Analyze([]Deal{
		{Name: "A", Stage: "lost", Value: 100},
		{Name: "B", Stage: "lost", Value: 100},
		{Name: "C", Stage: "lost", Value: 100},
		{Name: "D", Stage: "won", Value: 100},
	})
	if err != nil {
		t.Fatal(err)
	}
	if s.WinRate != 25 {
		t.Fatalf("win rate %v", s.WinRate)
	}
	has := map[string]bool{}
	for _, a := range s.Alerts {
		has[a] = true
	}
	if !has["low_win_rate"] || !has["empty_pipeline"] {
		t.Fatalf("alerts %v", s.Alerts)
	}
	// Stage default probability: negotiation = 80%.
	s2, _ := Analyze([]Deal{{Name: "E", Stage: "negotiation", Value: 1000}})
	if !close(s2.Weighted, 800) {
		t.Fatalf("weighted %v", s2.Weighted)
	}
}

func TestChartDeterministic(t *testing.T) {
	s, _ := Analyze(DemoDeals())
	if ChartSVG(s) != ChartSVG(s) {
		t.Fatal("chart not deterministic")
	}
}
