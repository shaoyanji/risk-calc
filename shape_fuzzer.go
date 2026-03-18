package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"time"
)

type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

func generateRandomShape(n int, seed int64) []Point {
	rand.Seed(seed)
	points := make([]Point, n)
	var sumX, sumY float64

	for i := 0; i < n; i++ {
		points[i] = Point{
			X: rand.Float64()*100 - 50,
			Y: rand.Float64()*100 - 50,
		}
		sumX += points[i].X
		sumY += points[i].Y
	}

	centroidX := sumX / float64(n)
	centroidY := sumY / float64(n)

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			angleI := math.Atan2(points[i].Y-centroidY, points[i].X-centroidX)
			angleJ := math.Atan2(points[j].Y-centroidY, points[j].X-centroidX)
			if angleI > angleJ {
				points[i], points[j] = points[j], points[i]
			}
		}
	}

	return append(points, points[0])
}

func main() {
	// If --json-only flag is present, just output one shape and exit
	if len(os.Args) > 1 && os.Args[1] == "--json-only" {
		shape := generateRandomShape(5, time.Now().UnixNano())
		jsonData, _ := json.Marshal(shape)
		fmt.Println(string(jsonData))
		return
	}

	// Fallback to full fuzzer mode (optional, but we'll stick to the pipeline for now)
	fmt.Println("Use --json-only for pipeline mode")
}
