package main

import "fmt"

// ChartSVG renders the deterministic sales funnel (deals per stage).
func ChartSVG(s Summary) string {
	colors := map[string]string{
		"lead": "#7dd3fc", "qualified": "#38bdf8", "proposal": "#0ea5e9",
		"negotiation": "#2563eb", "won": "#34d399", "lost": "#64748b",
	}
	max := 1
	for _, st := range s.Stages {
		if st.Count > max {
			max = st.Count
		}
	}
	out := "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"980\" height=\"520\" viewBox=\"0 0 980 520\">\n" +
		"<rect width=\"980\" height=\"520\" fill=\"#081120\"/>\n" +
		"<text x=\"40\" y=\"52\" font-family=\"sans-serif\" font-size=\"27\" font-weight=\"700\" fill=\"#e0f2fe\">ARA 1200 — sales funnel (demo)</text>\n"
	for i, st := range s.Stages {
		y := 92 + i*66
		w := 120 + float64(st.Count)/float64(max)*640
		out += fmt.Sprintf("<rect x=\"40\" y=\"%d\" width=\"%.1f\" height=\"46\" rx=\"12\" fill=\"%s\"/>\n", y, w, colors[st.Stage])
		out += fmt.Sprintf("<text x=\"62\" y=\"%d\" font-family=\"sans-serif\" font-size=\"19\" font-weight=\"700\" fill=\"#082f49\">%s · %d</text>\n", y+30, st.Stage, st.Count)
		out += fmt.Sprintf("<text x=\"%.1f\" y=\"%d\" font-family=\"sans-serif\" font-size=\"17\" fill=\"#bae6fd\">%.0f</text>\n", 56+w, y+30, st.Value)
	}
	out += "</svg>\n"
	return out
}
