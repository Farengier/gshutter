package gshutter

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"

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
	Opt       = internal.Opt
	Name      = internal.Name
	Manager   = internal.Manager
	CloseKill = internal.CloseKill
)

func Manage() Manager {
	return internal.Manage()
}

func WithLogger(l *slog.Logger) {
	Shutter.WithLogger(l)
}

func Add(n Name, dependsOn []Name, ck CloseKill, opts ...Opt) error {
	return Shutter.Add(n, dependsOn, ck, opts...)
}

func Stop() {
	Shutter.Stop()
}

func WaitForGracefulShutdown() {
	Shutter.WaitForGracefulShutdown()
}

func Register() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-ch
		Stop()
	}()
}
