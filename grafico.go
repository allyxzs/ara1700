package main

import "fmt"

// ChartSVG renders result probabilities and the control/threat/momentum indices
// for the demo match, deterministic byte-for-byte.
func ChartSVG(m Match) string {
	r, _ := Analyze(m)
	bar := func(x, y int, w float64, color, label string) string {
		return fmt.Sprintf(`<text x="%d" y="%d" font-family="monospace" font-size="15" fill="#d7f5e3">%s</text><rect x="%d" y="%d" width="%.1f" height="26" rx="8" fill="%s"/><text x="%.1f" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%.1f</text>`+"\n",
			x, y+18, label, x+210, y, w*4.6, color, float64(x+222)+w*4.6, y+18, w)
	}
	s := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 520" role="img" aria-label="ARA 1700 match reading chart">` + "\n"
	s += `<rect width="880" height="520" fill="#06130c"/><text x="40" y="48" font-family="monospace" font-size="24" font-weight="700" fill="#eafff2">ARA 1700 — Verde FC 2-1 Azul EC · minute 67</text>` + "\n"
	s += `<text x="40" y="86" font-family="monospace" font-size="16" fill="#4ade80">FINAL RESULT PROBABILITY (%)</text>` + "\n"
	s += bar(40, 100, r.ProbHome, "#4ade80", "Verde FC win")
	s += bar(40, 138, r.ProbDraw, "#a3a380", "Draw")
	s += bar(40, 176, r.ProbAway, "#38bdf8", "Azul EC win")
	s += `<text x="40" y="248" font-family="monospace" font-size="16" fill="#4ade80">INDICES 0-100 · VERDE FC / AZUL EC</text>` + "\n"
	rows := []struct {
		label string
		h, a  float64
	}{
		{"Control", r.Home.Control, r.Away.Control},
		{"Threat", r.Home.Threat, r.Away.Threat},
		{"Momentum (15')", r.Home.Momentum, r.Away.Momentum},
		{"Pressing", r.Home.Pressing, r.Away.Pressing},
	}
	for i, row := range rows {
		y := 262 + i*58
		s += bar(40, y, row.h, "#4ade80", row.label+" · Verde")
		s += bar(40, y+28, row.a, "#38bdf8", row.label+" · Azul")
	}
	s += `<text x="40" y="505" font-family="monospace" font-size="13" fill="#7fae90">Poisson model on remaining minutes · demo data, 2026-12-18</text>` + "\n</svg>\n"
	return s
}
