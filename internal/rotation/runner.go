// SPDX-FileCopyrightText: 2026 gahtens <gahtens@rhoti.com>
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package rotation

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
)

type Runner struct {
	reader   LogReader
	planner  *Planner
	exporter Exporter
}

func NewRunner(reader LogReader, planner *Planner, exporter Exporter) *Runner {
	return &Runner{
		reader:   reader,
		planner:  planner,
		exporter: exporter,
	}
}

func (r *Runner) Run(ctx context.Context) (err error) {
	lines, err := r.reader.Lines()
	if err != nil {
		return fmt.Errorf("read lines: %w", err)
	}
	defer func() {
		if err != nil {
			slog.ErrorContext(ctx, "runner stopped", slog.String("error", err.Error()))
			return
		}
		slog.InfoContext(ctx, "runner stopped")
	}()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case result, ok := <-lines:
			if !ok {
				return errors.New("log reader was closed")
			}
			if result.Err != nil {
				return fmt.Errorf("read line: %w", result.Err)
			}

			if err := r.handleLine(ctx, result.Line); err != nil &&
				!errors.Is(err, ErrInvalidCard) {
				return err
			}
		}
	}
}

type Exporter interface {
	Export(context.Context, Deck) error
}

type LineResult struct {
	Line string
	Err  error
}

type LogReader interface {
	Lines() (<-chan LineResult, error)
}

func (r *Runner) handleLine(ctx context.Context, line string) error {
	matches := bringingWorldRE.FindStringSubmatch(line)
	if len(matches) < 6 {
		return nil
	}

	triplet := matches[5]
	card, err := ParseCard(triplet)
	if err != nil {
		if strings.Contains(triplet, "TransitionMap") {
			slog.InfoContext(ctx, "skipping TransitionMap")
			return nil
		}
		return fmt.Errorf("parse card %s: %w", triplet, err)
	}
	slog.InfoContext(ctx, "world loaded",
		slog.String("world", card.World),
		slog.String("mode", card.Mode),
		slog.String("version", card.Version),
	)

	if card.Mode == "Seed" {
		slog.InfoContext(ctx, "seed skipped")
		return nil
	}

	r.planner.RecordPick(card)
	deck := r.planner.Next()
	slog.InfoContext(ctx, "deck proposed", slog.String("deck", deck.String()))
	if err := r.exporter.Export(ctx, deck); err != nil {
		return err
	}
	slog.InfoContext(ctx, "deck exported")
	return nil
}

var bringingWorldRE = regexp.MustCompile(
	`^\[([0-9.:-]+)]\[([ 0-9]*)]LogWorld: Bringing World \/([A-z0-9]+)\/(?:Maps\/)?([A-z0-9-]+)\/(?:.+\/)?([A-z0-9-]+)(?:\.[A-z0-9-]+)`,
)
