package hbi

import "math"

func sign(x float64) float64 {
	if x < 0 {
		return -1
	}
	return 1
}

func squareNormal(self, bottom, top float64) float64 {
	return math.Sqrt(math.Abs(math.Abs(self)-bottom)) / math.Sqrt(top-bottom) * sign(self-bottom)
}

func linearNormal(self, bottom, top float64) float64 {
	return (self - bottom) / (top - bottom)
}

func triangleNormal(self, bottom, mid, top float64) float64 {
	if self <= mid {
		return linearNormal(self, bottom, mid)
	}
	return linearNormal(self, top, mid)
}

func clampF(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}
