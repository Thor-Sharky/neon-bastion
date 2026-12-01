package main

import (
	"fmt"
	"math"
	"strconv"
)

var suffixes = []string{"", "K", "M", "B", "T", "Qa", "Qi", "Sx", "Sp", "Oc", "No", "Dc", "Ud", "Dd", "Td", "Qad", "Qid"}

func fmtNum(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "∞"
	}
	if v < 0 {
		return "-" + fmtNum(-v)
	}
	if v < 1000 {
		return strconv.Itoa(int(math.Floor(v)))
	}
	e := int(math.Floor(math.Log10(v) / 3))
	if e >= len(suffixes) {
		return fmt.Sprintf("%.2e", v)
	}
	m := v / math.Pow(1000, float64(e))
	switch {
	case m >= 100:
		return fmt.Sprintf("%d%s", int(math.Floor(m)), suffixes[e])
	case m >= 10:
		return fmt.Sprintf("%.1f%s", math.Floor(m*10)/10, suffixes[e])
	default:
		return fmt.Sprintf("%.2f%s", math.Floor(m*100)/100, suffixes[e])
	}
}

func itoa(i int) string { return strconv.Itoa(i) }
