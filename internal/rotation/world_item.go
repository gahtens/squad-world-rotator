// SPDX-FileCopyrightText: 2026 gahtens <gahtens@rhoti.com>
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package rotation

import "github.com/gahtens/squad-world-rotator/internal/wrr"

type worldItem struct {
	world        World
	group        *groupItem
	baseCooldown int
	cooldownLeft int
	modes        map[string]*modeVersions
}

func (w *worldItem) canPick(mode string, used map[Card]struct{}) bool {
	if w.cooldownLeft != 0 {
		return false
	}
	mv := w.modes[mode]
	if mv == nil {
		return false
	}
	for _, version := range mv.versions {
		if _, ok := used[Card{World: w.world.Name, Mode: mode, Version: version}]; !ok {
			return true
		}
	}
	return false
}

func (w *worldItem) pickVersion(mode string, used map[Card]struct{}) (string, bool) {
	mv := w.modes[mode]
	if mv == nil {
		return "", false
	}
	version, ok := mv.picker.Pick(func(version string) bool {
		_, used := used[Card{World: w.world.Name, Mode: mode, Version: version}]
		return !used
	})
	if !ok {
		return "", false
	}
	return version, true
}

func newWorldItem(world World) (*worldItem, error) {
	wi := &worldItem{
		world:        world,
		baseCooldown: world.Cooldown,
		modes:        make(map[string]*modeVersions, len(world.ModeVersions)),
	}
	for mode, versions := range world.ModeVersions {
		mv := &modeVersions{}
		for _, v := range versions {
			if err := mv.picker.Add(v, 1); err != nil {
				return nil, err
			}
			mv.versions = append(mv.versions, v)
		}
		wi.modes[mode] = mv
	}
	return wi, nil
}

type modeVersions struct {
	picker   wrr.Picker[string]
	versions []string
}
