// SPDX-FileCopyrightText: 2026 gahtens <gahtens@rhoti.com>
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package rotation

import (
	"fmt"
	"strconv"

	"github.com/go-ozzo/ozzo-validation/v4"
)

type PlannerConfig struct {
	Groups   []Group
	DeckSpec []DeckSlot
}

type Group struct {
	Name   string
	Weight int
	Worlds []World
}

func (g Group) Validate() error {
	return validation.ValidateStruct(&g,
		validation.Field(&g.Name, validation.Required),
		validation.Field(&g.Weight, validation.Required, validation.Min(1)),
		validation.Field(&g.Worlds, validation.Required, validation.Length(1, 0)),
	)
}

func validateUniqueGroupNames(value any) error {
	groups, ok := value.([]Group)
	if !ok {
		return nil
	}

	seen := make(map[string]int, len(groups))
	errs := validation.Errors{}
	for i, group := range groups {
		if prev, exists := seen[group.Name]; exists {
			errs[strconv.Itoa(i)] = fmt.Errorf("duplicate group %q (first defined at index %d)", group.Name, prev)
			continue
		}
		seen[group.Name] = i
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

type DeckSlot struct {
	Mode     string
	Count    int
	Cooldown int
}

func (s DeckSlot) Validate() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.Mode, validation.Required, validation.In("AAS", "RAAS", "Invasion")),
		validation.Field(&s.Count, validation.Required, validation.Min(1)),
		validation.Field(&s.Cooldown, validation.Min(0)),
	)
}
