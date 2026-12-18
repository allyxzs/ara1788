// Sports Data Lab core: transparent xG maths (teaching model, k=0.9 logistic).
package main

import (
	"errors"
	"math"
)

type Input struct {
	XGFor      float64 `json:"xg_for"`
	XGAgainst  float64 `json:"xg_against"`
	Shots      float64 `json:"shots"`
	Goals      float64 `json:"goals"`
	Possession float64 `json:"possession"`
}

type Report struct {
	XGDiff         float64 `json:"xg_diff"`
	XGPerShot      float64 `json:"xg_per_shot"`
	FinishingDelta float64 `json:"finishing_delta"`
	XGSharePct     float64 `json:"xg_share_pct"`
	WinProbPct     float64 `json:"win_prob_pct"`
}

var chartData = []struct {
	Label string
	Value float64
}{{"Long range",0.04},{"Edge of box",0.09},{"Cutback",0.18},{"Big chance",0.35},{"Penalty",0.76}}

func demoInput() Input { return Input{XGFor: 2.4, XGAgainst: 1.1, Shots: 14, Goals: 2, Possession: 58} }

func round(x float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(x*p) / p
}

func compute(v Input) (Report, error) {
	if v.XGFor < 0 || v.XGAgainst < 0 || v.Goals < 0 {
		return Report{}, errors.New("xg and goals must be >= 0")
	}
	if v.Shots <= 0 {
		return Report{}, errors.New("shots must be > 0")
	}
	if v.Possession < 0 || v.Possession > 100 {
		return Report{}, errors.New("possession must be 0..100")
	}
	if v.XGFor+v.XGAgainst == 0 {
		return Report{}, errors.New("total xg must be > 0")
	}
	diff := v.XGFor - v.XGAgainst
	return Report{
		XGDiff:         round(diff, 2),
		XGPerShot:      round(v.XGFor/v.Shots, 3),
		FinishingDelta: round(v.Goals-v.XGFor, 2),
		XGSharePct:     round(100*v.XGFor/(v.XGFor+v.XGAgainst), 1),
		WinProbPct:     round(100/(1+math.Exp(-0.9*diff)), 1),
	}, nil
}
