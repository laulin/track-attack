package main

import (
	"cmp"
	"math"
	"slices"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const compassIconScale = .5

type compassOrder struct {
	offset, x float64 // true bearing on the tape and displayed badge center
	number    int
	color     int
	priority  bool
	shield    *sim.Defense
}

func compassOrders(w *sim.World, look float64, from sim.Vec) []compassOrder {
	if w.Lost {
		return nil
	}
	b := w.Battle
	if b == nil || b.Liaison {
		// Training and travel use a single unnumbered destination.
		target, color := w.Flag, carmin
		if b == nil {
			if w.Won || w.Captured && w.Mission != 1 {
				return nil
			}
			color = gold
			if w.Mission == 1 {
				target = convoyCrossing
			}
		}
		offset := waypointOffset(target.Sub(from), look)
		return []compassOrder{{offset: offset, x: 640 + max(-205., min(205., offset)), color: color}}
	}
	next := b.Next()
	defense, active := w.Defense()
	orders := make([]compassOrder, 0, len(b.Done))
	for i := range b.Done {
		order := compassOrder{number: i + 1, color: objectiveColor(b, i), priority: i == next}
		var target sim.Vec
		switch {
		case active && i == defense.Objective:
			// A site can still be lost after the initial order is complete.
			order.shield = &defense
			target = defense.Center
		case b.Available(i):
			target = mapObjective(w, i)
		default:
			continue
		}
		order.offset = waypointOffset(target.Sub(from), look)
		orders = append(orders, order)
	}
	placeCompassOrders(orders)
	return orders
}

// Keep the priority bearing fixed where possible, then fan out on both
// sides in bearing order. Leave enough room at each edge for the entire row.
func placeCompassOrders(orders []compassOrder) {
	if len(orders) == 0 {
		return
	}
	slices.SortStableFunc(orders, func(a, b compassOrder) int { return cmp.Compare(a.offset, b.offset) })
	center := 0
	for i, o := range orders {
		if o.priority {
			center = i
			break
		}
	}
	const gap = 34 * compassIconScale
	last := len(orders) - 1
	lo, hi := 435+gap*float64(center), 845-gap*float64(last-center)
	orders[center].x = max(lo, min(hi, 640+orders[center].offset))
	for i := center - 1; i >= 0; i-- {
		orders[i].x = max(435+gap*float64(i), min(orders[i+1].x-gap, 640+orders[i].offset))
	}
	for i := center + 1; i <= last; i++ {
		orders[i].x = min(845-gap*float64(last-i), max(orders[i-1].x+gap, 640+orders[i].offset))
	}
}

// The cyan bearing stays exact. Only move the distance into a free gap.
func waypointLabelX(x float64, orders []compassOrder) float64 {
	const clearance = 37 + 3 + 18*compassIconScale
	left, best := 408., 907.
	for _, o := range orders {
		if right := o.x - clearance; left <= right {
			candidate := max(left, min(x, right))
			if math.Abs(candidate-x) < math.Abs(best-x) {
				best = candidate
			}
		}
		left = o.x + clearance
		if o.offset > 205 {
			// Leave room for the off-scale arrow beside the final badge.
			left = 907
		}
	}
	if candidate := max(left, x); math.Abs(candidate-x) < math.Abs(best-x) {
		return candidate
	}
	return best
}

func drawCompassOrders(orders []compassOrder) {
	// Link off-scale orders to their shared arrow. Short leaders point
	// displaced on-scale badges back to the exact graduation.
	for _, side := range []float64{-1, 1} {
		edge := 640 + side*205
		inner := edge
		outside := false
		for _, o := range orders {
			if side*o.offset > 205 {
				outside = true
				if side*(o.x-inner) < 0 {
					inner = o.x
				}
			}
		}
		if outside {
			if inner != edge {
				line(edge, 84, inner, 84, 18*compassIconScale, ink)
			}
			beginScaledIcon(edge, 84, compassIconScale)
			for _, dy := range []float64{-6, 6} {
				line(edge+16*side, 84+dy, edge+23*side, 84, 5, ink)
				line(edge+16*side, 84+dy, edge+23*side, 84, 2, ivory)
			}
			rl.PopMatrix()
		}
	}
	for _, o := range orders {
		if math.Abs(o.offset) <= 205 && math.Abs(o.x-640-o.offset) > 2 {
			line(640+o.offset, 68, o.x, 84-10*compassIconScale, 1, ivory)
			dot(640+o.offset, 68, 1, ivory)
		}
	}
	for _, o := range orders {
		x := o.x
		beginScaledIcon(x, 84, compassIconScale)
		if o.shield != nil {
			if o.priority {
				dot(x, 84, 18, gold)
			}
			defenseBadge(x, 84, *o.shield)
		} else {
			dot(x, 84, 14, ink)
			if o.priority {
				dot(x, 84, 15, gold)
			} else {
				dot(x, 84, 12, ivory)
			}
			if o.number == 0 {
				objectiveIcon(x, 84, o.color)
			} else {
				dot(x, 84, 10, o.color)
				mid(x, 75, 17, ivory, fmtf("%d", o.number))
			}
		}
		rl.PopMatrix()
	}
}
