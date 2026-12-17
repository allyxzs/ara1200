package main

import (
	"fmt"
	"sort"
)

// Deal is one sales opportunity in the pipeline.
type Deal struct {
	Name        string  `json:"name"`
	Stage       string  `json:"stage"` // lead|qualified|proposal|negotiation|won|lost
	Value       float64 `json:"value"`
	Probability float64 `json:"probability"` // 0-100; 0 = stage default
	Owner       string  `json:"owner"`
	Days        int     `json:"days"` // days in the current stage
}

var Stages = []string{"lead", "qualified", "proposal", "negotiation", "won", "lost"}

var stageDefaultProb = map[string]float64{
	"lead": 10, "qualified": 30, "proposal": 55, "negotiation": 80, "won": 100, "lost": 0,
}

func (d Deal) prob() float64 {
	if d.Stage == "won" {
		return 100
	}
	if d.Stage == "lost" {
		return 0
	}
	if d.Probability > 0 {
		return d.Probability
	}
	return stageDefaultProb[d.Stage]
}

func (d Deal) open() bool { return d.Stage != "won" && d.Stage != "lost" }

type StageStat struct {
	Stage string  `json:"stage"`
	Count int     `json:"count"`
	Value float64 `json:"value"`
	Share float64 `json:"share"` // % of all deals
}

type Summary struct {
	Count         int         `json:"count"`
	Open          int         `json:"open"`
	Won           int         `json:"won"`
	Lost          int         `json:"lost"`
	PipelineValue float64     `json:"pipeline_value"` // open deals, face value
	Weighted      float64     `json:"weighted"`       // open deals × probability
	WonValue      float64     `json:"won_value"`
	Forecast      float64     `json:"forecast"` // won + weighted
	WinRate       float64     `json:"win_rate"` // won / (won+lost), %
	AvgTicket     float64     `json:"avg_ticket"`
	Stale         int         `json:"stale"` // open > 30 days in stage
	Stages        []StageStat `json:"stages"`
	TopOpen       []Deal      `json:"top_open"`
	Alerts        []string    `json:"alerts"`
}

func Analyze(deals []Deal) (Summary, error) {
	if len(deals) == 0 {
		return Summary{}, fmt.Errorf("no deals")
	}
	valid := map[string]bool{}
	for _, s := range Stages {
		valid[s] = true
	}
	var s Summary
	s.Count = len(deals)
	byStage := map[string]*StageStat{}
	for _, st := range Stages {
		byStage[st] = &StageStat{Stage: st}
	}
	var openDeals []Deal
	for _, d := range deals {
		if d.Name == "" {
			return Summary{}, fmt.Errorf("deal without name")
		}
		if !valid[d.Stage] {
			return Summary{}, fmt.Errorf("unknown stage %q for %s", d.Stage, d.Name)
		}
		if d.Value < 0 || d.Probability < 0 || d.Probability > 100 || d.Days < 0 {
			return Summary{}, fmt.Errorf("invalid numbers for %s", d.Name)
		}
		byStage[d.Stage].Count++
		byStage[d.Stage].Value += d.Value
		switch {
		case d.Stage == "won":
			s.Won++
			s.WonValue += d.Value
		case d.Stage == "lost":
			s.Lost++
		default:
			s.Open++
			s.PipelineValue += d.Value
			s.Weighted += d.Value * d.prob() / 100
			if d.Days > 30 {
				s.Stale++
			}
			openDeals = append(openDeals, d)
		}
	}
	for _, st := range Stages {
		stat := *byStage[st]
		stat.Share = float64(stat.Count) / float64(s.Count) * 100
		s.Stages = append(s.Stages, stat)
	}
	s.Forecast = s.WonValue + s.Weighted
	if s.Won+s.Lost > 0 {
		s.WinRate = float64(s.Won) / float64(s.Won+s.Lost) * 100
	}
	if s.Won > 0 {
		s.AvgTicket = s.WonValue / float64(s.Won)
	}
	sort.Slice(openDeals, func(i, j int) bool {
		return openDeals[i].Value*openDeals[i].prob() > openDeals[j].Value*openDeals[j].prob()
	})
	if len(openDeals) > 5 {
		openDeals = openDeals[:5]
	}
	s.TopOpen = openDeals
	if s.Stale > 0 {
		s.Alerts = append(s.Alerts, "stale_deals")
	}
	if s.Won+s.Lost >= 3 && s.WinRate < 30 {
		s.Alerts = append(s.Alerts, "low_win_rate")
	}
	if len(openDeals) > 0 && s.PipelineValue > 0 && openDeals[0].Value > 0.5*s.PipelineValue {
		s.Alerts = append(s.Alerts, "concentrated_pipeline")
	}
	if s.Open == 0 {
		s.Alerts = append(s.Alerts, "empty_pipeline")
	}
	if s.Alerts == nil {
		s.Alerts = []string{}
	}
	if s.TopOpen == nil {
		s.TopOpen = []Deal{}
	}
	return s, nil
}

// DemoDeals is the deterministic offline demo (fixed fictional data).
func DemoDeals() []Deal {
	return []Deal{
		{Name: "Padaria Horizonte", Stage: "lead", Value: 4800, Owner: "Lia", Days: 4},
		{Name: "Clínica Vitta", Stage: "lead", Value: 12500, Owner: "Rui", Days: 9},
		{Name: "Oficina Central", Stage: "qualified", Value: 7600, Owner: "Lia", Days: 12},
		{Name: "Hotel Serra Azul", Stage: "qualified", Value: 28900, Owner: "Mara", Days: 38},
		{Name: "Escola Saber Viver", Stage: "proposal", Value: 15400, Owner: "Rui", Days: 7},
		{Name: "Transportadora Vale", Stage: "proposal", Value: 41200, Probability: 60, Owner: "Mara", Days: 15},
		{Name: "Farmácia Boa Praça", Stage: "negotiation", Value: 9800, Owner: "Lia", Days: 5},
		{Name: "Construtora Alicerce", Stage: "negotiation", Value: 66500, Probability: 85, Owner: "Mara", Days: 11},
		{Name: "Restaurante Fogão de Lenha", Stage: "won", Value: 6200, Owner: "Rui", Days: 2},
		{Name: "Livraria Página Viva", Stage: "won", Value: 8900, Owner: "Lia", Days: 3},
		{Name: "Academia Corpo Livre", Stage: "won", Value: 11700, Owner: "Mara", Days: 6},
		{Name: "Papelaria Traço Fino", Stage: "lost", Value: 3400, Owner: "Rui", Days: 20},
		{Name: "Petshop Bicho Solto", Stage: "lost", Value: 5100, Owner: "Lia", Days: 14},
	}
}
