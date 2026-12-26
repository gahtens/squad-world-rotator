// SPDX-FileCopyrightText: 2026 gahtens <gahtens@rhoti.com>
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package rotation

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/gahtens/squad-rcon"
	"github.com/gahtens/squad-world-rotator/internal/wheel"
	"github.com/go-ozzo/ozzo-validation/v4"
)

type ServerExporter struct {
	votingCfgPath string
	rcon          *rcon.Client
}

func NewServerExporter(cfg ServerExporterConfig, rcon *rcon.Client) (*ServerExporter, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}
	return &ServerExporter{
		votingCfgPath: cfg.VotingCfgPath,
		rcon:          rcon,
	}, nil
}

func (e *ServerExporter) Export(ctx context.Context, deck Deck) error {
	f, err := os.Create(e.votingCfgPath)
	if err != nil {
		return fmt.Errorf("create config file: %w", err)
	}
	defer func() { _ = f.Close() }()

	sb := strings.Builder{}
	for _, card := range deck.Cards {
		fmt.Fprintf(&sb, "%s_%s_%s\n", card.World, card.Mode, card.Version)
	}

	wb := bufio.NewWriter(f)
	_, err = wb.WriteString(sb.String())
	if err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	err = wb.Flush()
	if err != nil {
		return fmt.Errorf("flush config: %w", err)
	}

	_, err = e.rcon.Execute(ctx, "AdminReloadServerConfig")
	if err != nil {
		return fmt.Errorf("reload config: %w", err)
	}
	return nil
}

type ServerExporterConfig struct {
	VotingCfgPath string
}

func (c ServerExporterConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.VotingCfgPath, validation.Required, validation.By(wheel.IsFile)),
	)
}
