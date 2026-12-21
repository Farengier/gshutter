package internal

import (
	"fmt"
	"log/slog"
	"sync"
)

var (
	ErrInvalidArgument = fmt.Errorf("invalid argument")
	ErrNotFound        = fmt.Errorf("node not found")
)

const (
	ROOT = Name("root")
)

type Manager struct {
	treeRoot *Node
	lst      map[Name]*Node
	log      *slog.Logger

	onceStop *sync.Once
	stopCh   chan struct{}
}

func Manage() Manager {
	root := NewNode(ROOT, nil, nil)
	return Manager{
		treeRoot: root,
		lst:      map[Name]*Node{ROOT: root},
		stopCh:   make(chan struct{}),
		onceStop: &sync.Once{},
		log:      slog.New(slog.DiscardHandler),
	}
}

func (m Manager) WithLogger(l *slog.Logger) {
	m.log = l
}

func (m Manager) Add(n Name, dependsOn []Name, ck CloseKill, opts ...Opt) error {
	if len(dependsOn) == 0 {
		return fmt.Errorf("%w: dependencies list is empty", ErrInvalidArgument)
	}
	_, ok := m.lst[n]
	if ok {
		return fmt.Errorf("%w: name %s already registered", ErrInvalidArgument, n)
	}

	opts = append(opts, WithLogger(m.log))
	nNode := NewNode(n, ck, opts...)
	parents := make([]*Node, 0, len(dependsOn))
	for _, pnn := range dependsOn {
		pn, ok := m.lst[pnn]
		if !ok {
			return fmt.Errorf("parent %s: %w", pnn, ErrNotFound)
		}
		parents = append(parents, pn)
	}

	for _, pn := range parents {
		pn.AppendDependency(nNode)
	}
	m.lst[n] = nNode
	return nil
}

func (m Manager) Stop() {
	m.onceStop.Do(func() { close(m.stopCh) })
}

func (m Manager) WaitForGracefulShutdown() {
	<-m.stopCh
	m.treeRoot.Shutdown()
}
