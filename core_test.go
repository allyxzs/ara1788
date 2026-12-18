package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoValues(t *testing.T) {
	r, err := compute(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	want := Report{XGDiff: 1.3, XGPerShot: 0.171, FinishingDelta: -0.4, XGSharePct: 68.6, WinProbPct: 76.3}
	if r != want {
		t.Fatalf("got %+v want %+v", r, want)
	}
}

func TestValidation(t *testing.T) {
	bad := demoInput()
	bad.Shots = 0
	if _, err := compute(bad); err == nil {
		t.Fatal("expected error for zero shots")
	}
	bad = demoInput()
	bad.Possession = 101
	if _, err := compute(bad); err == nil {
		t.Fatal("expected error for possession > 100")
	}
}

func TestGraficoMatchesAsset(t *testing.T) {
	asset, err := os.ReadFile("assets/grafico.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(asset) != graficoSVG() {
		t.Fatal("grafico.svg differs from generated chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, token := range []string{`"en":`, `"pt":`, `"es":`, "localStorage", "ara1788-lang", `data-lang="pt"`} {
		if !strings.Contains(pageHTML, token) {
			t.Fatalf("page missing %s", token)
		}
	}
	if strings.Count(pageHTML, `"title":`) != 3 {
		t.Fatal("expected exactly 3 i18n title keys (en/pt/es)")
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(data), other) {
				t.Fatalf("%s missing link to %s", name, other)
			}
		}
	}
}
