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
	return func(n *Node) { n.log = l.With(slog.String("node", string(n.name))) }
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
	if n == nil {
		return
	}
	n.onceShutdown.Do(func() {
		defer close(n.shutdownCh)

		n.log.Debug("Shutdown node")
		defer n.log.Debug("Shutdown completed")

		fnWithTimeout(
			n,
			func() {
				if len(n.dependencies) > 0 {
					n.log.Debug("Calling dependencies")
					wg := sync.WaitGroup{}
					wg.Add(len(n.dependencies))

					for _, d := range n.dependencies {
						go func() {
							defer wg.Done()
							d.Shutdown()
						}()
					}
					wg.Wait()
					n.log.Debug("All deps done, closing")
				} else {
					n.log.Debug("No deps, closing")
				}

				n.closekill()
			},
			n.cfg.shutdownTimeout,
		)
	})
	<-n.shutdownCh
}

func (n *Node) closekill() {
	n.onceClose.Do(func() {
		defer close(n.closeCh)
		n.log.Debug("Close started")
		defer n.log.Debug("Close finished")

		fnWithTimeout(
			n,
			func() {
				if n.closeKiller == nil {
					n.closeSucceed.Store(true)
					return
				}
				err := n.closeKiller.Close()
				n.closeSucceed.Store(err == nil)
				return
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
		n.log.Debug("Kill started")
		defer n.log.Debug("Kill finished")

		fnWithTimeout(
			n,
			func() {
				if n.closeKiller == nil {
					return
				}
				n.closeKiller.Kill()
			},
			n.cfg.killTimeout,
		)
	})
	<-n.killCh
}

func fnWithTimeout(_ *Node, fn func(), to time.Duration) {
	t := time.NewTimer(to)
	doneCh := make(chan struct{})
	go func() {
		defer close(doneCh)
		fn()
	}()
	select {
	case <-t.C:
	case <-doneCh:
	}
}
