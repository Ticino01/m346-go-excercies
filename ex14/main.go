package main

import "fmt"

// TODO: implement the function computeGrade
func computeGrade(score float64) string {
	if score <= 6.0 && score >= 5.5 {
		return "Sehr gut"
	}
	if score >= 5.0 && score < 5.5 {
		return "Gut"
	}
	if score >= 4.0 && score < 5.0 {
		return "Genügend"
	}
	return "Nicht genügend"
}

func main() {
	// TODO: call the function computeGrade
	fmt.Println(computeGrade(3.8))
}
