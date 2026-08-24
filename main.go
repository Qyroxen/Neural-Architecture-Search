package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

type Layer struct {
	Type string
	Size int
}

func main() {
	rand.Seed(time.Now().UnixNano())
	archs := []struct {
		Name   string
		Layers []Layer
	}{
		{"shallow-mlp", []Layer{{"dense", 64}, {"dense", 10}}},
		{"deep-mlp", []Layer{{"dense", 256}, {"dense", 128}, {"dense", 64}, {"dense", 10}}},
		{"cnn-small", []Layer{{"conv", 32}, {"pool", 0}, {"dense", 10}}},
		{"rnn", []Layer{{"lstm", 128}, {"lstm", 64}, {"dense", 10}}},
	}
	fmt.Println("Neural Architecture Search")
	fmt.Println("==========================")
	bestScore := -1.0
	bestName := ""
	for _, a := range archs {
		params := 0
		for _, l := range a.Layers {
			params += l.Size * l.Size
		}
		flops := float64(params) * 2.0
		score := float64(params) / math.Log(flops+1)
		fmt.Printf("  %-15s layers=%d params=%d flops=%.0f score=%.2f\n", a.Name, len(a.Layers), params, flops, score)
		if score > bestScore {
			bestScore = score
			bestName = a.Name
		}
	}
	fmt.Printf("\nBest architecture: %s (score: %.2f)\n", bestName, bestScore)
}