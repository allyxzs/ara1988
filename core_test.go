package main

import "testing"

func TestDemoPancakes(t *testing.T) {
	r, err := planKids(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if r.AgeBand != "6-8" || r.RecommendedMaxMin != 45 || r.KidsPerAdult != 2 {
		t.Errorf("demo: %+v", r)
	}
	if r.Blocks["wash_prep"] != 9 || r.Blocks["cook"] != 20 || r.Blocks["taste"] != 9 || r.Blocks["cleanup"] != 7 {
		t.Errorf("blocks: %v", r.Blocks)
	}
	sum := 0
	for _, v := range r.Blocks {
		sum += v
	}
	if sum != 45 {
		t.Errorf("blocks sum %d != 45", sum)
	}
	found := map[string]bool{}
	for _, w := range r.Warnings {
		found[w] = true
	}
	if !found["adult_supervision"] || !found["heat_adult"] || !found["allergies"] {
		t.Errorf("warnings: %v", r.Warnings)
	}
}

func TestAgeBandsAndTasks(t *testing.T) {
	young, _ := planKids(KidsInput{Age: 4, Kids: 2, Adults: 1, Minutes: 25, Recipe: "fruit_salad"})
	if young.AgeBand != "3-5" || len(young.KidTasks) != 3 {
		t.Errorf("young: %+v", young)
	}
	for _, w := range young.Warnings {
		if w == "heat_adult" {
			t.Error("fruit salad must not warn about heat")
		}
	}
	teen, _ := planKids(KidsInput{Age: 14, Kids: 3, Adults: 1, Minutes: 60, Recipe: "soup"})
	if teen.AgeBand != "13+" {
		t.Errorf("teen band: %s", teen.AgeBand)
	}
	hasFlip := false
	for _, task := range teen.KidTasks {
		if task == "flip_supervised" {
			hasFlip = true
		}
	}
	if !hasFlip {
		t.Errorf("teen tasks: %v", teen.KidTasks)
	}
}

func TestWarnings(t *testing.T) {
	r, _ := planKids(KidsInput{Age: 5, Kids: 10, Adults: 1, Minutes: 90, Recipe: "pizza"})
	found := map[string]bool{}
	for _, w := range r.Warnings {
		found[w] = true
	}
	if !found["session_long"] || !found["ratio_high"] {
		t.Errorf("warnings: %v", r.Warnings)
	}
}

func TestValidation(t *testing.T) {
	if _, err := planKids(KidsInput{Age: 7, Kids: 2, Adults: 0, Minutes: 30, Recipe: "pizza"}); err == nil {
		t.Error("no adult must be an error")
	}
	if _, err := planKids(KidsInput{Age: 2, Kids: 2, Adults: 1, Minutes: 30, Recipe: "pizza"}); err == nil {
		t.Error("age 2 must be an error")
	}
	if _, err := planKids(KidsInput{Age: 7, Kids: 2, Adults: 1, Minutes: 30, Recipe: "sushi"}); err == nil {
		t.Error("unknown recipe must be an error")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Error("grafico must be deterministic")
	}
}
