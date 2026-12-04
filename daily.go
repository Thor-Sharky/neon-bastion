package main

import (
	"hash/fnv"
	"math/rand"
	"time"
)

// Daily Ops: one fixed seed and two fixed protocols per calendar day.

func dailyKey(t time.Time) string { return t.Format("2006-01-02") }

func dailySeed(key string) int64 {
	h := fnv.New64a()
	h.Write([]byte("neon-bastion-daily/" + key))
	return int64(h.Sum64() >> 1)
}

// dailyProtocols picks two distinct protocols for the day.
func dailyProtocols(key string) [NumProto]bool {
	r := rand.New(rand.NewSource(dailySeed(key)))
	var p [NumProto]bool
	perm := r.Perm(NumProto)
	p[perm[0]] = true
	p[perm[1]] = true
	return p
}

// dailyTier plays one tier below the best unlocked tier, so the daily is challenging but fair.
func dailyTier(m *Meta) int {
	t := 0
	for i := range tierDefs {
		if m.TierUnlocked(i) {
			t = i
		}
	}
	if t > 0 {
		t--
	}
	return t
}

const dailyBonus = 0.5

func dailyBtn() R { return R{600, 600, 290, 90} }
