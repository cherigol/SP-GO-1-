package main

import (
	"math"
)

func findDiscriminant(a, b, c float64) float64 {
	discr := math.Pow(b, 2) - 4*a*c
	return discr

}
func SquareRoots(a, b, c float64) (float64, float64) {
	root1 := (-b + math.Sqrt(findDiscriminant(a, b, c))) / (2 * a)
	root2 := (-b - math.Sqrt(findDiscriminant(a, b, c))) / (2 * a)
	if findDiscriminant(a, b, c) < 0 {
		return 0, 0
	} else if root1 < root2 {
		return root1, root2
	} else {
		return root2, root1
	}
}
