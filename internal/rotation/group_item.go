// SPDX-FileCopyrightText: 2026 gahtens <gahtens@rhoti.com>
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package rotation

import (
	"fmt"

	"github.com/gahtens/squad-world-rotator/internal/wrr"
)

type groupItem struct {
	group       Group
	worldPicker wrr.Picker[*worldItem]
	allWorlds   []*worldItem
}

func (g *groupItem) hasAvailableWorld(mode string, used map[Card]struct{}) bool {
	for _, wi := range g.allWorlds {
		if wi.canPick(mode, used) {
			return true
		}
	}
	return false
}

func newGroupItem(group Group) (*groupItem, error) {
	gi := &groupItem{group: group}
	for _, world := range group.Worlds {
		wi, err := newWorldItem(world)
		if err != nil {
			return nil, fmt.Errorf("group %q world %q: %w", group.Name, world.Name, err)
		}
		wi.group = gi
		if err := gi.worldPicker.Add(wi, world.Weight); err != nil {
			return nil, fmt.Errorf("group %q world %q: %w", group.Name, world.Name, err)
		}
		gi.allWorlds = append(gi.allWorlds, wi)
	}

	return gi, nil
}
