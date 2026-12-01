package main

import "testing"

func testWorld() *World {
	m := newMeta()
	w := NewWorld(m, 0, func(Sfx) {})
	w.queue = nil
	w.enemies = nil
	w.projs = nil
	return w
}

func addEnemy(w *World, p Vec, hp float64) *Enemy {
	e := &Enemy{Kind: EGrunt, Pos: p, HP: hp, MaxHP: hp, Size: 10, SlowF: 1}
	w.enemies = append(w.enemies, e)
	return e
}

// The tower must keep shooting its locked target even when another enemy gets closer.
func TestTargetLockIsSticky(t *testing.T) {
	w := testWorld()
	a := addEnemy(w, TowerPos.Add(Vec{150, 0}), 1e9)
	w.updateTower()
	if w.lock != a {
		t.Fatalf("expected lock on first enemy")
	}
	b := addEnemy(w, TowerPos.Add(Vec{-80, 0}), 1e9) // closer
	for i := 0; i < 120; i++ {
		w.updateTower()
	}
	if w.lock != a {
		t.Fatalf("lock switched to a closer enemy before the first one died")
	}
	_ = b
}

// Once enough damage is in flight to kill the target, the next shot goes elsewhere.
func TestNoOverkill(t *testing.T) {
	w := testWorld()
	weak := addEnemy(w, TowerPos.Add(Vec{150, 0}), w.dmg()*0.5)
	other := addEnemy(w, TowerPos.Add(Vec{0, 170}), 1e9)
	w.atkCD = 0
	w.updateTower() // first bolt reserves lethal damage on weak
	if !weak.doomed() {
		t.Fatalf("weak enemy should be doomed by the bolt in flight")
	}
	w.atkCD = 0
	w.updateTower()
	if w.lock != other {
		t.Fatalf("tower should move on to the next enemy instead of overkilling")
	}
	n := 0
	for _, p := range w.projs {
		if p.Target == weak {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("expected exactly one bolt at the doomed enemy, got %d", n)
	}
}

// When a bolt lands, its reservation is released.
func TestPendingReleased(t *testing.T) {
	w := testWorld()
	e := addEnemy(w, TowerPos.Add(Vec{120, 0}), 1e9)
	w.atkCD = 0
	w.updateTower()
	if e.Pending <= 0 {
		t.Fatalf("expected pending damage after firing")
	}
	for i := 0; i < 60 && len(w.projs) > 0; i++ {
		w.updateProjs()
	}
	if e.Pending != 0 {
		t.Fatalf("pending damage not released after impact: %v", e.Pending)
	}
}

func TestTargetModes(t *testing.T) {
	w := testWorld()
	near := addEnemy(w, TowerPos.Add(Vec{90, 0}), 500)
	weak := addEnemy(w, TowerPos.Add(Vec{160, 0}), 50)
	strong := addEnemy(w, TowerPos.Add(Vec{0, 150}), 5000)
	boss := addEnemy(w, TowerPos.Add(Vec{0, -180}), 3000)
	boss.Boss = true
	r := w.rng_()
	cases := map[int]*Enemy{TgtClosest: near, TgtWeakest: weak, TgtStrongest: strong, TgtBoss: boss}
	for mode, want := range cases {
		w.meta.TargetMode = mode
		if got := w.pickTarget(r, nil); got != want {
			t.Errorf("mode %s picked the wrong enemy", tgtNames[mode])
		}
	}
}
