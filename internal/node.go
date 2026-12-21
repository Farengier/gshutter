package internal

import (
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

type cfg struct {
	shutdownTimeout time.Duration
	closeTimeout    time.Duration
	killTimeout     time.Duration
}

type Opt func(n *Node)

// WithShutdownTimeout Sets full node shutdown timeout including calls to dependencies
func WithShutdownTimeout(t time.Duration) Opt {
	return func(n *Node) { n.cfg.shutdownTimeout = t }
}

// WithCloseTimeout Sets single node close timeout: only this Close() error call
func WithCloseTimeout(t time.Duration) Opt {
	return func(n *Node) { n.cfg.closeTimeout = t }
}

// WithKillTimeout Sets single node kill timeout: only this Kill() call
func WithKillTimeout(t time.Duration) Opt {
	return func(n *Node) { n.cfg.killTimeout = t }
}

// WithLogger Sets logger
func WithLogger(l *slog.Logger) Opt {
	return func(n *Node) { n.log = l }
}

type Node struct {
	name         Name
	dependencies []*Node
	closeKiller  CloseKill
	cfg          cfg
	log          *slog.Logger

	onceShutdown *sync.Once
	shutdownCh   chan struct{}

	onceClose    *sync.Once
	closeCh      chan struct{}
	closeSucceed atomic.Bool

	onceKill *sync.Once
	killCh   chan struct{}
}

func NewNode(n Name, ck CloseKill, opts ...Opt) *Node {
	node := &Node{
		name:        n,
		closeKiller: ck,
		cfg: cfg{
			shutdownTimeout: time.Second * 30,
			closeTimeout:    time.Second * 10,
			killTimeout:     time.Second * 5,
		},
		log:          slog.New(slog.DiscardHandler),
		onceShutdown: &sync.Once{},
		shutdownCh:   make(chan struct{}),
		onceClose:    &sync.Once{},
		closeCh:      make(chan struct{}),
		onceKill:     &sync.Once{},
		killCh:       make(chan struct{}),
	}

	for _, opt := range opts {
		if opt == nil {
			continue
		}
		opt(node)
	}
	return node
}

func (n *Node) AppendDependency(dn *Node) {
	n.dependencies = append(n.dependencies, dn)
}

func (n *Node) Shutdown() {
	n.onceShutdown.Do(func() {
		defer close(n.shutdownCh)
		fnWithTimeout(
			n,
			func() struct{} {
				wg := sync.WaitGroup{}
				wg.Add(len(n.dependencies))

				for _, d := range n.dependencies {
					go func() {
						defer wg.Done()
						d.Shutdown()
					}()
				}
				wg.Wait()

				n.log.Debug("all deps done, closing", slog.String("node", string(n.name)))
				n.closekill()
				return struct{}{}
			},
			n.cfg.shutdownTimeout,
		)
	})
	<-n.shutdownCh
}

func (n *Node) closekill() {
	n.onceClose.Do(func() {
		defer close(n.closeCh)
		n.log.Debug("close started", slog.String("node", string(n.name)))

		fnWithTimeout(
			n,
			func() bool {
				if n.closeKiller == nil {
					return true
				}
				err := n.closeKiller.Close()
				return err == nil
			},
			n.cfg.closeTimeout,
		)
	})
	<-n.closeCh

	if n.closeSucceed.Load() {
		return
	}
	n.onceKill.Do(func() {
		defer close(n.killCh)
		n.log.Debug("kill started", slog.String("node", string(n.name)))

		fnWithTimeout(
			n,
			func() struct{} {
				if n.closeKiller == nil {
					return struct{}{}
				}
				n.closeKiller.Kill()
				return struct{}{}
			},
			n.cfg.killTimeout,
		)
	})
	<-n.killCh
}

func fnWithTimeout[T any](_ *Node, fn func() T, to time.Duration) {
	t := time.NewTimer(to)
	doneCh := make(chan T)
	go func() {
		defer close(doneCh)
		doneCh <- fn()
	}()
	select {
	case <-t.C:
	case <-doneCh:
	}
}
