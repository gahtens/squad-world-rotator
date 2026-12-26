// SPDX-FileCopyrightText: 2026 gahtens <gahtens@rhoti.com>
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package rotation

import (
	"fmt"

	"github.com/gahtens/squad-world-rotator/internal/wrr"
	"github.com/go-ozzo/ozzo-validation/v4"
)

type Planner struct {
	groupPicker wrr.Picker[*groupItem]
	deckSpec    []DeckSlot
	worldItems  []*worldItem
	modeStates  map[string]modeState
}

func NewPlanner(config PlannerConfig) (*Planner, error) {
	if err := validation.Validate(config.Groups,
		validation.Required,
		validation.By(validateUniqueGroupNames),
	); err != nil {
		return nil, err
	}
	if err := validation.Validate(config.DeckSpec, validation.Required); err != nil {
		return nil, err
	}

	modeStates := make(map[string]modeState, len(config.DeckSpec))
	for _, slot := range config.DeckSpec {
		state := modeStates[slot.Mode]
		if slot.Cooldown > 0 {
			state.cooldown = slot.Cooldown
		}
		modeStates[slot.Mode] = state
	}

	p := &Planner{
		deckSpec:   config.DeckSpec,
		modeStates: modeStates,
	}
	for _, group := range config.Groups {
		item, err := newGroupItem(group)
		if err != nil {
			return nil, err
		}
		if err := p.groupPicker.Add(item, group.Weight); err != nil {
			return nil, fmt.Errorf("group %q: %w", group.Name, err)
		}
		p.worldItems = append(p.worldItems, item.allWorlds...)
	}

	return p, nil
}

func (p *Planner) Next() Deck {
	deck := Deck{}
	used := make(map[Card]struct{})

	gi, ok := p.groupPicker.Pick(func(g *groupItem) bool {
		for _, slot := range p.deckSpec {
			if p.modeStates[slot.Mode].remaining > 0 {
				continue
			}
			if g.hasAvailableWorld(slot.Mode, used) {
				return true
			}
		}
		return false
	})
	if !ok {
		return deck
	}

	for _, slot := range p.deckSpec {
		if p.modeStates[slot.Mode].remaining > 0 {
			continue
		}
		for range slot.Count {
			mode := slot.Mode
			wi, ok := gi.worldPicker.Pick(func(w *worldItem) bool {
				return w.canPick(mode, used)
			})
			if !ok {
				break
			}

			version, ok := wi.pickVersion(mode, used)
			if !ok {
				continue
			}

			card := Card{
				World:   wi.world.Name,
				Mode:    mode,
				Version: version,
			}
			deck.Cards = append(deck.Cards, card)
			used[card] = struct{}{}
		}
	}

	for _, wi := range gi.allWorlds {
		if wi.cooldownLeft > 0 {
			wi.cooldownLeft--
		}
	}

	return deck
}

func (p *Planner) RecordPick(card Card) {
	var picked *worldItem
	for _, wi := range p.worldItems {
		if wi.world.Name == card.World {
			picked = wi
			break
		}
	}
	if picked == nil {
		return
	}

	for _, wi := range p.worldItems {
		if wi == picked {
			wi.cooldownLeft = wi.baseCooldown
			wi.group.worldPicker.MarkPicked(wi)
			break
		}
	}

	for mode, state := range p.modeStates {
		if state.remaining > 0 {
			state.remaining--
			p.modeStates[mode] = state
		}
	}
	state := p.modeStates[card.Mode]
	state.remaining = state.cooldown
	p.modeStates[card.Mode] = state
}

type modeState struct {
	cooldown  int
	remaining int
}
