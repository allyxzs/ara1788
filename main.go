package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printReport(r Report) {
	fmt.Println("ARA 1788 Sports Data Lab")
	fmt.Printf("  xg_diff: %v\n  xg_per_shot: %v\n  finishing_delta: %v\n  xg_share_pct: %v\n  win_prob_pct: %v\n",
		r.XGDiff, r.XGPerShot, r.FinishingDelta, r.XGSharePct, r.WinProbPct)
}

func main() {
	args := os.Args[1:]
	for i, a := range args {
		if a == "--lang" {
			if i+1 >= len(args) || (args[i+1] != "en" && args[i+1] != "pt" && args[i+1] != "es") {
				fmt.Fprintln(os.Stderr, "error: --lang must be en|pt|es")
				os.Exit(2)
			}
			args = append(args[:i], args[i+2:]...)
			break
		}
	}
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1788 1.0.0")
	case "demo":
		rep, _ := compute(demoInput())
		printReport(rep)
	case "analyze":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1788 analyze <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		rep, err := compute(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		printReport(rep)
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(graficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
			fmt.Println("wrote", args[1])
		} else {
			fmt.Print(graficoSVG())
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "help", "--help", "-h":
		fmt.Println("usage: ara1788 <demo|analyze <file.json>|grafico [out.svg]|serve|--version> [--lang en|pt|es]")
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", cmd)
		os.Exit(2)
	}
}
