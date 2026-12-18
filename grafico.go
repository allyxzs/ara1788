package main

import (
	"fmt"
	"strings"
)

func fmtValue(v float64) string {
	if v == float64(int64(v)) {
		return fmt.Sprintf("%d", int64(v))
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
}

// graficoSVG renders the deterministic demo chart (byte-for-byte stable).
func graficoSVG() string {
	mx := 0.0
	for _, c := range chartData {
		if c.Value > mx {
			mx = c.Value
		}
	}
	const W, H, base, bw = 760.0, 420.0, 340.0, 88.0
	gap := (W - 120 - float64(len(chartData))*bw) / float64(len(chartData)-1)
	var bars strings.Builder
	for i, c := range chartData {
		h := 250 * c.Value / mx
		x := 60 + float64(i)*(bw+gap)
		y := base - h
		fmt.Fprintf(&bars, "<rect x=\"%.1f\" y=\"%.1f\" width=\"%d\" height=\"%.1f\" rx=\"10\" fill=\"#22d3ee\" opacity=\"%.2f\"/><text x=\"%.1f\" y=\"%.1f\" fill=\"#f8fafc\" font-size=\"17\" font-weight=\"700\" text-anchor=\"middle\">%s</text><text x=\"%.1f\" y=\"%d\" fill=\"#cbd5e1\" font-size=\"15\" text-anchor=\"middle\">%s</text>",
			x, y, int(bw), h, 0.55+0.09*float64(i), x+bw/2, y-10, fmtValue(c.Value), x+bw/2, int(base+28), c.Label)
	}
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 %d %d\" width=\"%d\" height=\"%d\"><rect width=\"%d\" height=\"%d\" rx=\"24\" fill=\"#0a0f14\"/><text x=\"60\" y=\"52\" fill=\"#f8fafc\" font-size=\"24\" font-weight=\"800\">Illustrative xG by chance type</text><line x1=\"50\" y1=\"%d\" x2=\"%d\" y2=\"%d\" stroke=\"#475569\" stroke-width=\"2\"/>%s</svg>\n",
		int(W), int(H), int(W), int(H), int(W), int(H), int(base), int(W-40), int(base), bars.String())
}
