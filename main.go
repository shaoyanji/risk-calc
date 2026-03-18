package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: main.go <json-file> or 'fuzz <count>'")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "fuzz":
		count := 10
		if len(os.Args) > 2 {
			fmt.Sscanf(os.Args[2], "%d", &count)
		}
		fmt.Printf("Running fuzz test with %d iterations...\n", count)
		for i := 0; i < count; i++ {
			shape := generateRandomPolygon(5, 10)
			data, _ := json.Marshal(shape)
			area := calculateArea(string(data))
			fmt.Printf("[Run %d] Area: %.4f\n", i+1, area)
		}
	default:
		// Read JSON from file argument
		file, err := os.Open(os.Args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
			os.Exit(1)
		}
		defer file.Close()

		var shape []Point
		if err := json.NewDecoder(file).Decode(&shape); err != nil {
			fmt.Fprintf(os.Stderr, "Error decoding JSON: %v\n", err)
			os.Exit(1)
		}

		data, _ := json.Marshal(shape)
		area := calculateArea(string(data))
		fmt.Printf("Calculated Area: %.4f\n", area)
	}
}

// Point represents a 2D coordinate
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// calculateArea runs the calc_swirl.sh script with the provided JSON
func calculateArea(jsonStr string) float64 {
	cmd := exec.Command("./calc_swirl.sh")
	cmd.Stdin = strings.NewReader(jsonStr)
	out, err := cmd.Output()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running calc_swirl.sh: %v\n", err)
		return 0
	}

	var area float64
	fmt.Sscanf(strings.TrimSpace(string(out)), "%f", &area)
	return area
}

// generateRandomPolygon creates a random polygon (simplified for demo)
func generateRandomPolygon(minPts, maxPts int) []Point {
	// In a real fuzzer, this would use math/rand to generate points
	// and sort them around a centroid to avoid self-intersection.
	// For now, returning a simple square.
	return []Point{
		{X: 0, Y: 0},
		{X: 10, Y: 0},
		{X: 10, Y: 10},
		{X: 0, Y: 10},
	}
}
