// SPDX-FileCopyrightText: 2026 gahtens <gahtens@rhoti.com>
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package rotation

import (
	"context"
	"fmt"
	"io"
	"log/slog"

	"github.com/gahtens/squad-world-rotator/internal/wheel"
	"github.com/go-ozzo/ozzo-validation/v4"
	"github.com/nxadm/tail"
)

type TailReader struct {
	tail   *tail.Tail
	ctx    context.Context
	cancel context.CancelFunc
}

func NewTailReader(ctx context.Context, cfg TailReaderConfig) (*TailReader, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}
	file := cfg.LogPath
	ctx, cancel := context.WithCancel(ctx)
	t, err := tail.TailFile(file, tail.Config{
		Location:      &tail.SeekInfo{Offset: 0, Whence: io.SeekEnd},
		ReOpen:        true,
		Follow:        true,
		CompleteLines: true,
		MustExist:     true,
	})
	if err != nil {
		cancel()
		return nil, fmt.Errorf("initiate tail: %w", err)
	}
	slog.Info("runner started", slog.String("file", file))
	return &TailReader{
		tail:   t,
		ctx:    ctx,
		cancel: cancel,
	}, nil
}

func (r *TailReader) Lines() (<-chan LineResult, error) {
	lines := make(chan LineResult)
	go func() {
		defer close(lines)
		for {
			select {
			case <-r.ctx.Done():
				return
			case line, ok := <-r.tail.Lines:
				if !ok {
					return
				}
				result := LineResult{Line: line.Text, Err: line.Err}
				select {
				case lines <- result:
				case <-r.ctx.Done():
					return
				}
			}
		}
	}()
	return lines, nil
}

func (r *TailReader) Close() error {
	r.cancel()
	if err := r.tail.Stop(); err != nil {
		return fmt.Errorf("stop tail: %w", err)
	}
	return nil
}

type TailReaderConfig struct {
	LogPath string
}

func (c TailReaderConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.LogPath, validation.Required, validation.By(wheel.IsFile)),
	)
}
