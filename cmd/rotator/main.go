// SPDX-FileCopyrightText: 2026 gahtens <gahtens@rhoti.com>
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"math/rand/v2"
	"os"
	"os/signal"
	"syscall"

	"github.com/gahtens/squad-rcon"
	"github.com/gahtens/squad-world-rotator/internal/rotation"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	logger := slog.New(
		slog.NewTextHandler(
			os.Stdout,
			&slog.HandlerOptions{
				Level: slog.LevelInfo,
			},
		),
	)
	slog.SetDefault(logger)

	logFile, err := requireEnv(envLogFile)
	if err != nil {
		return err
	}
	plannerConfigFile, err := requireEnv(envPlannerConfig)
	if err != nil {
		return err
	}
	votingCfgPath, err := requireEnv(envVotingCfgPath)
	if err != nil {
		return err
	}
	rconHost, err := requireEnv(envRCONHost)
	if err != nil {
		return err
	}
	rconPassword, err := requireEnv(envRCONPassword)
	if err != nil {
		return err
	}

	plannerCfg, err := loadPlannerConfig(plannerConfigFile)
	if err != nil {
		return fmt.Errorf("load planner config: %w", err)
	}
	slog.Info("env variables loaded",
		slog.String("log_file", logFile),
		slog.String("planner_config", plannerConfigFile),
		slog.String("voting_cfg", votingCfgPath),
	)
	groups, deck := plannerCfg.toRotationConfig()
	shuffle(groups)
	planner, err := rotation.NewPlanner(rotation.PlannerConfig{
		Groups:   groups,
		DeckSpec: deck,
	})
	if err != nil {
		return fmt.Errorf("initiate planner: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	events := make(chan string, 32)
	rconClient := rcon.NewClient(
		ctx,
		rconPassword,
		rcon.TCPTransport{Address: rconHost},
		events,
	)
	rconClient.Start()
	go func() {
		for range events {
		}
	}()

	exporter, err := rotation.NewServerExporter(
		rotation.ServerExporterConfig{VotingCfgPath: votingCfgPath},
		rconClient,
	)
	if err != nil {
		return fmt.Errorf("initiate server exporter: %w", err)
	}
	reader, err := rotation.NewTailReader(ctx, rotation.TailReaderConfig{LogPath: logFile})
	if err != nil {
		return fmt.Errorf("initiate tail reader: %w", err)
	}
	defer func() {
		if closeErr := reader.Close(); closeErr != nil {
			slog.Error("close tail reader", slog.String("error", closeErr.Error()))
		}
	}()
	runner := rotation.NewRunner(reader, planner, exporter)

	if err := runner.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

const (
	envLogFile       = "LOG_FILE"
	envPlannerConfig = "PLANNER_CONFIG"
	envVotingCfgPath = "VOTING_CFG_PATH"
	envRCONHost      = "RCON_HOST"
	envRCONPassword  = "RCON_PASSWORD"
)

type plannerConfig struct {
	Groups []groupConfig    `json:"groups"`
	Deck   []deckSlotConfig `json:"deck"`
}

func (cfg plannerConfig) toRotationConfig() ([]rotation.Group, []rotation.DeckSlot) {
	groups := make([]rotation.Group, 0, len(cfg.Groups))
	for _, group := range cfg.Groups {
		worlds := make([]rotation.World, 0, len(group.Worlds))
		for _, world := range group.Worlds {
			worlds = append(worlds, rotation.World{
				Name:         world.Name,
				Weight:       world.Weight,
				Cooldown:     world.Cooldown,
				ModeVersions: world.ModeVersions,
			})
		}
		groups = append(groups, rotation.Group{
			Name:   group.Name,
			Weight: group.Weight,
			Worlds: worlds,
		})
	}

	deck := make([]rotation.DeckSlot, 0, len(cfg.Deck))
	for _, slot := range cfg.Deck {
		deck = append(deck, rotation.DeckSlot{
			Mode:     slot.Mode,
			Count:    slot.Count,
			Cooldown: slot.Cooldown,
		})
	}

	return groups, deck
}

type groupConfig struct {
	Name   string        `json:"name"`
	Weight int           `json:"weight"`
	Worlds []worldConfig `json:"worlds"`
}

type worldConfig struct {
	Name         string              `json:"name"`
	Weight       int                 `json:"weight"`
	Cooldown     int                 `json:"cooldown"`
	ModeVersions map[string][]string `json:"mode_versions"`
}

type deckSlotConfig struct {
	Mode     string `json:"mode"`
	Count    int    `json:"count"`
	Cooldown int    `json:"cooldown"`
}

func loadPlannerConfig(path string) (plannerConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return plannerConfig{}, fmt.Errorf("read %q: %w", path, err)
	}
	var cfg plannerConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return plannerConfig{}, fmt.Errorf("decode %q: %w", path, err)
	}
	return cfg, nil
}

func shuffle(groups []rotation.Group) {
	for _, group := range groups {
		rand.Shuffle(len(group.Worlds), func(i, j int) {
			group.Worlds[i], group.Worlds[j] = group.Worlds[j], group.Worlds[i]
		})
		for _, world := range group.Worlds {
			for _, versions := range world.ModeVersions {
				rand.Shuffle(len(versions), func(i, j int) {
					versions[i], versions[j] = versions[j], versions[i]
				})
			}
		}
	}
}

func requireEnv(name string) (string, error) {
	value := os.Getenv(name)
	if value == "" {
		return "", fmt.Errorf("%s is not set", name)
	}
	return value, nil
}
