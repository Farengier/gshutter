package gshutter

import (
	"log/slog"

	"github.com/Farengier/gshutter/internal"
)

const (
	ROOT = internal.ROOT
)

var (
	ErrInvalidArgument = internal.ErrInvalidArgument
	ErrNotFound        = internal.ErrNotFound
)

var Shutter = internal.Manage()

var CloseKiller = internal.NewCloseKiller

// Options for node
var (
	WithCloseTimeout    = internal.WithCloseTimeout
	WithKillTimeout     = internal.WithKillTimeout
	WithShutdownTimeout = internal.WithShutdownTimeout
)

type (
	Name    = internal.Name
	Manager = internal.Manager
)

func Manage() Manager {
	return internal.Manage()
}

func WithLogger(l *slog.Logger) {
	Shutter.WithLogger(l)
}

func Add(n Name, dependsOn []Name, ck internal.CloseKill, opts ...internal.Opt) error {
	return Shutter.Add(n, dependsOn, ck, opts...)
}

func Stop() {
	Shutter.Stop()
}

func WaitForGracefulShutdown() {
	Shutter.WaitForGracefulShutdown()
}
