package main

import (
	"fmt"
	"sort"
)

type BrainrotMeme struct {
	Name       string
	TrendLevel int
	Category   string
	Views      float64
}

func createMemes() []BrainrotMeme {
	return []BrainrotMeme{
		{"Skibidi Toilet", 10, "Skibidi", 150.5},
		{"Sigma Male Grindset", 8, "Sigma", 85.2},
		{"Mewing Tutorial", 6, "Mewing", 45.7},
		{"Subo Bratik Dance", 9, "Subo Bratik", 120.3},
		{"Tuntun Sahur Remix", 7, "TUNTUNTUNSAHUR", 65.8},
		{"Sigma Rule #423", 5, "Sigma", 52.1},
		{"Fanum Tax", 4, "Other", 30.4},
	}
}

func FindTopTrending(memes []BrainrotMeme, minViews float64) []BrainrotMeme {
	var filtered []BrainrotMeme

	for _, meme := range memes {
		if meme.Views > minViews {
			filtered = append(filtered, meme)
		}
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].TrendLevel > filtered[j].TrendLevel
	})

	return filtered
}

func CalculateCategoryImpact(memes []BrainrotMeme) map[string]float64 {
	impact := make(map[string]float64)

	for _, meme := range memes {
		impact[meme.Category] += meme.Views
	}

	return impact
}

func FilterByComplexCondition(memes []BrainrotMeme) []string {
	var result []string

	for _, meme := range memes {
		if meme.TrendLevel >= 7 || (meme.Views > 50 && meme.Category == "Sigma") {
			result = append(result, meme.Name)
		}
	}

	return result
}

func main() {
	memes := createMemes()

	fmt.Println("=== Все мемы ===")
	for i, meme := range memes {
		fmt.Printf("%d. %s: TrendLevel=%d, Category=%s, Views=%.1fM\n",
			i+1, meme.Name, meme.TrendLevel, meme.Category, meme.Views)
	}

	fmt.Println("\n=== Топовые тренды (Views > 60M) ===")
	topTrending := FindTopTrending(memes, 60.0)
	for i, meme := range topTrending {
		fmt.Printf("%d. %s: TrendLevel=%d, Views=%.1fM\n",
			i+1, meme.Name, meme.TrendLevel, meme.Views)
	}

	fmt.Println("\n=== Влияние категорий (суммарные просмотры) ===")
	categoryImpact := CalculateCategoryImpact(memes)

	type CategoryStat struct {
		Name  string
		Views float64
	}

	var stats []CategoryStat
	for category, views := range categoryImpact {
		stats = append(stats, CategoryStat{category, views})
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Views > stats[j].Views
	})

	for _, stat := range stats {
		fmt.Printf("%s: %.1fM просмотров\n", stat.Name, stat.Views)
	}

	fmt.Println("\n=== Мемы по сложному условию ===")
	fmt.Println("(TrendLevel ≥ 7 ИЛИ (Views > 50 И Category = 'Sigma'))")
	filteredMemes := FilterByComplexCondition(memes)
	for i, name := range filteredMemes {
		fmt.Printf("%d. %s\n", i+1, name)
	}

	fmt.Println("\n=== Анализ условий ===")
	fmt.Println("Мемы с TrendLevel ≥ 7:")
	for _, meme := range memes {
		if meme.TrendLevel >= 7 {
			fmt.Printf("  - %s (TrendLevel=%d)\n", meme.Name, meme.TrendLevel)
		}
	}

	fmt.Println("\nМемы Sigma с Views > 50M:")
	for _, meme := range memes {
		if meme.Views > 50 && meme.Category == "Sigma" {
			fmt.Printf("  - %s (Views=%.1fM)\n", meme.Name, meme.Views)
		}
	}
}
