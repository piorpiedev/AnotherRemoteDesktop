package utils

import (
	"image"
	"math"

	"github.com/kbinani/screenshot"
)

var ShouldFixBounds = false
var numActiveDisplays = 1

func RefleshDisplays() {
	ShouldFixBounds = screenshot.GetDisplayBounds(0).Min.X != 0
	numActiveDisplays = screenshot.NumActiveDisplays()
}

func GetScreenBounds(screenNumber int) image.Rectangle {
	if ShouldFixBounds {
		screenNumber = numActiveDisplays - screenNumber - 1
		// 0 1 2 3  |  0 -> 3  |  abs(n-max)  |  if < 0 -> -(n-max)
		// 3 2 1 0  |  n always <= max | max - n
	}

	return screenshot.GetDisplayBounds(screenNumber)
}

func GetDisplayAmount() int {
	return numActiveDisplays
}

func IsAscii(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > 127 { // Ascii char range: 0-127
			return false
		}
	}
	return true
}

func Pitagoras(a, b int) float64 {
	return math.Sqrt(float64(a*a + b*b))
}

func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func GetSign(n int) int {
	if n < 0 {
		return -1
	}
	return 1
}
