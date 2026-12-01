package main

import "math"

// Research matrix: five branches radiating from a central core.
var labBranches = []struct {
	Name string
	IDs  [4]string
	Ang  float64
}{
	{"OFFENSE", [4]string{"dmg", "rate", "crit", "range"}, -90},
	{"ECONOMY", [4]string{"gold", "start", "interest", "cores"}, -18},
	{"ARSENAL", [4]string{"laser", "tesla", "mint", "rail"}, 54},
	{"COMMAND", [4]string{"speed3", "skip", "autoupg", "speed5"}, 126},
	{"DEFENSE", [4]string{"lives", "cost", "orbital", "overclock"}, 198},
}

var labGlyph = map[string]string{
	"dmg": "DMG", "rate": "SPD", "crit": "CRT", "range": "RNG",
	"gold": "SLV", "start": "TRS", "interest": "INT", "cores": "CORE",
	"laser": "LNC", "tesla": "ARC", "mint": "MNT", "rail": "RAIL",
	"speed3": "3x", "skip": "SKIP", "autoupg": "AUTO", "speed5": "5x",
	"lives": "HULL", "cost": "LOG", "orbital": "ORB", "overclock": "OVC",
}

const (
	LabCX   = 500.0
	LabCY   = 396.0
	LabNode = 29.0
)

func metaIndex(id string) int {
	for i, d := range metaDefs {
		if d.ID == id {
			return i
		}
	}
	return -1
}

func labNodePos(branch, depth int) Vec {
	a := labBranches[branch].Ang * math.Pi / 180
	r := 112 + float64(depth)*78
	return Vec{LabCX + math.Cos(a)*r*1.2, LabCY + math.Sin(a)*r*0.86}
}

// returns prerequisite id ("" if none)
func labPrereq(id string) string {
	for _, b := range labBranches {
		for d, x := range b.IDs {
			if x == id && d > 0 {
				return b.IDs[d-1]
			}
		}
	}
	return ""
}

func (g *Game) labAvailable(id string) bool {
	p := labPrereq(id)
	return p == "" || g.meta.L(p) > 0
}

func labHit(mx, my float64) string {
	for bi, b := range labBranches {
		for d, id := range b.IDs {
			p := labNodePos(bi, d)
			if inHex(mx, my, p.X, p.Y, LabNode+2) {
				return id
			}
		}
	}
	return ""
}

func sectorBtn(i int) R { return R{990, 104 + float64(i)*92, 270, 84} }
func deployBtn() R      { return R{990, 610, 270, 78} }
func labBackBtn() R     { return R{24, 20, 100, 36} }
