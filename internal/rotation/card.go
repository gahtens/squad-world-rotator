// SPDX-FileCopyrightText: 2026 gahtens <gahtens@rhoti.com>
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package rotation

import (
	"errors"
	"slices"
	"strings"
)

type Card struct {
	World   string
	Mode    string
	Version string
}

func (c Card) String() string {
	return c.World + "_" + c.Mode + "_" + c.Version
}

func ParseCard(in string) (Card, error) {
	components := strings.SplitN(in, "_", 3)
	if len(components) != 3 {
		return Card{}, ErrInvalidCard
	}
	if slices.Contains(components, "") {
		return Card{}, ErrInvalidCard
	}

	return Card{World: components[0], Mode: components[1], Version: components[2]}, nil
}

var ErrInvalidCard = errors.New("invalid triplet string")
