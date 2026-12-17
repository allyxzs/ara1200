package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func show(s Summary, lang string) {
	title := map[string]string{
		"en": "ARA 1200 — Sales Manager (demo, 2026-12-17)",
		"pt": "ARA 1200 — Gestor de Vendas (demo, 2026-12-17)",
		"es": "ARA 1200 — Gestor de Ventas (demo, 2026-12-17)",
	}[lang]
	fmt.Println(title)
	for _, st := range s.Stages {
		fmt.Printf("- %-12s %2d deals  value %9.0f  (%.1f%%)\n", st.Stage, st.Count, st.Value, st.Share)
	}
	fmt.Printf("%d deals · open %d · pipeline %.0f · weighted %.0f · won %.0f · forecast %.0f\n",
		s.Count, s.Open, s.PipelineValue, s.Weighted, s.WonValue, s.Forecast)
	fmt.Printf("win rate %.1f%% · avg ticket %.0f · stale %d · alerts %v\n",
		s.WinRate, s.AvgTicket, s.Stale, s.Alerts)
	for _, d := range s.TopOpen {
		fmt.Printf("  top: %-28s %-12s %9.0f  p=%.0f%%  %s\n", d.Name, d.Stage, d.Value, d.prob(), d.Owner)
	}
}

func main() {
	args := os.Args[1:]
	lang := "en"
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			lang = args[i+1]
		}
	}
	if lang != "pt" && lang != "es" {
		lang = "en"
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1200 1.0.0")
	case "demo":
		s, err := Analyze(DemoDeals())
		if err != nil {
			panic(err)
		}
		show(s, lang)
	case "analyze", "analisar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1200 analyze exemplo/vendas.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			panic(err)
		}
		var body struct {
			Deals []Deal `json:"deals"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			panic(err)
		}
		s, err := Analyze(body.Deals)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		show(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		s, _ := Analyze(DemoDeals())
		if err := os.WriteFile(out, []byte(ChartSVG(s)), 0o644); err != nil {
			panic(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		fmt.Println("ARA 1200 Sales Manager at http://127.0.0.1:12000")
		if err := http.ListenAndServe("127.0.0.1:12000", handler()); err != nil {
			panic(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | analyze <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
