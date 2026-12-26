// SPDX-FileCopyrightText: 2026 gahtens <gahtens@rhoti.com>
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package rotation

import "strings"

type Deck struct {
	Cards []Card
}

func (d Deck) String() string {
	cards := make([]string, len(d.Cards))
	for i, card := range d.Cards {
		cards[i] = card.String()
	}
	return strings.Join(cards, ",")
}
