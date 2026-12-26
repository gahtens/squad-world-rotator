// SPDX-FileCopyrightText: 2026 gahtens <gahtens@rhoti.com>
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package rotation

import "github.com/go-ozzo/ozzo-validation/v4"

type World struct {
	Name         string
	Weight       int
	Cooldown     int
	ModeVersions map[string][]string
}

func (w World) Validate() error {
	return validation.ValidateStruct(&w,
		validation.Field(&w.Name, validation.Required),
		validation.Field(&w.Weight, validation.Required, validation.Min(1)),
		validation.Field(&w.Cooldown, validation.Min(0)),
		validation.Field(&w.ModeVersions,
			validation.Required,
			validation.Map(
				validation.OptionalKey("AAS", validation.Required, validation.Length(1, 0)),
				validation.OptionalKey("RAAS", validation.Required, validation.Length(1, 0)),
				validation.OptionalKey("Invasion", validation.Required, validation.Length(1, 0)),
			),
		),
	)
}
