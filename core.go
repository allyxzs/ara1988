package main

import (
	"fmt"
	"math"
)

// Kids cooking planner: age-appropriate tasks, adult supervision always.
// Age bands are general guidance, never a substitute for an adult present.
type KidsInput struct {
	Age     int    `json:"age"`
	Kids    int    `json:"kids"`
	Adults  int    `json:"adults"`
	Minutes int    `json:"minutes"`
	Recipe  string `json:"recipe"`
}

type KidsResult struct {
	Recipe            string         `json:"recipe"`
	AgeBand           string         `json:"age_band"`
	KidTasks          []string       `json:"kid_tasks"`
	AdultTasks        []string       `json:"adult_tasks"`
	KidsPerAdult      float64        `json:"kids_per_adult"`
	RecommendedMaxMin int            `json:"recommended_max_min"`
	Blocks            map[string]int `json:"blocks"`
	Warnings          []string       `json:"warnings"`
}

func demoInput() KidsInput {
	return KidsInput{Age: 7, Kids: 4, Adults: 2, Minutes: 45, Recipe: "pancakes"}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

var hotRecipes = map[string]bool{"pancakes": true, "pizza": true, "soup": true}

func planKids(in KidsInput) (KidsResult, error) {
	if in.Recipe != "fruit_salad" && !hotRecipes[in.Recipe] {
		return KidsResult{}, fmt.Errorf("unknown recipe: %s", in.Recipe)
	}
	if in.Age < 3 || in.Age > 17 {
		return KidsResult{}, fmt.Errorf("age must be in [3, 17]")
	}
	if in.Kids < 1 || in.Kids > 30 {
		return KidsResult{}, fmt.Errorf("kids must be in [1, 30]")
	}
	if in.Adults < 1 || in.Adults > 10 {
		return KidsResult{}, fmt.Errorf("at least one adult must supervise (adults in [1, 10])")
	}
	if in.Minutes < 10 || in.Minutes > 240 {
		return KidsResult{}, fmt.Errorf("minutes must be in [10, 240]")
	}
	band, maxMin := "13+", 90
	switch {
	case in.Age <= 5:
		band, maxMin = "3-5", 30
	case in.Age <= 8:
		band, maxMin = "6-8", 45
	case in.Age <= 12:
		band, maxMin = "9-12", 60
	}
	kid := []string{"wash", "tear", "stir_cold"}
	if in.Age >= 6 {
		kid = append(kid, "measure", "spread")
	}
	if in.Age >= 9 {
		kid = append(kid, "knead", "cut_soft", "crack_egg", "read_recipe")
	}
	if in.Age >= 13 && hotRecipes[in.Recipe] {
		kid = append(kid, "flip_supervised")
	}
	adult := []string{"sharp_knife"}
	if hotRecipes[in.Recipe] {
		adult = append(adult, "use_heat")
		if in.Recipe == "soup" {
			adult = append(adult, "drain_hot")
		}
		if in.Age < 13 {
			adult = append(adult, "flip")
		}
	}
	wash := int(math.Round(float64(in.Minutes) * 0.20))
	taste := int(math.Round(float64(in.Minutes) * 0.20))
	cleanup := int(math.Round(float64(in.Minutes) * 0.15))
	cook := in.Minutes - wash - taste - cleanup
	warnings := []string{"adult_supervision", "allergies"}
	if hotRecipes[in.Recipe] {
		warnings = append(warnings, "heat_adult")
	}
	if in.Minutes > maxMin {
		warnings = append(warnings, "session_long")
	}
	ratio := round1(float64(in.Kids) / float64(in.Adults))
	if ratio > 4 {
		warnings = append(warnings, "ratio_high")
	}
	return KidsResult{
		Recipe: in.Recipe, AgeBand: band, KidTasks: kid, AdultTasks: adult,
		KidsPerAdult: ratio, RecommendedMaxMin: maxMin,
		Blocks:   map[string]int{"wash_prep": wash, "cook": cook, "taste": taste, "cleanup": cleanup},
		Warnings: warnings,
	}, nil
}
