// SPDX-FileCopyrightText: 2026 gahtens <gahtens@rhoti.com>
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package wrr

import "errors"

type Picker[T comparable] struct {
	items       []*weightedItem[T]
	totalWeight int
}

func (p *Picker[T]) Add(item T, weight int) error {
	if weight <= 0 {
		return errors.New("wrr: weight must be positive")
	}

	p.items = append(p.items, &weightedItem[T]{item: item, weight: weight})
	p.totalWeight += weight
	return nil
}

func (p *Picker[T]) Pick(eligible func(T) bool) (T, bool) {
	var best *weightedItem[T]
	for _, e := range p.items {
		if eligible != nil && !eligible(e.item) {
			continue
		}
		e.currentWeight += e.weight
		if best == nil || e.currentWeight > best.currentWeight {
			best = e
		}
	}

	if best == nil {
		var zero T
		return zero, false
	}
	best.currentWeight -= p.totalWeight
	return best.item, true
}

func (p *Picker[T]) MarkPicked(item T) {
	var target *weightedItem[T]
	for _, e := range p.items {
		if e.item == item && target == nil {
			target = e
		}
	}
	if target == nil {
		return
	}
	target.currentWeight -= p.totalWeight
}

type weightedItem[T comparable] struct {
	item          T
	weight        int
	currentWeight int
}
