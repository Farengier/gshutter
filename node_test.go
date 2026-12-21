package gshutter_test

import (
	"fmt"
	"time"

	"github.com/Farengier/gshutter"
)

func ExampleManage_tree() {
	const (
		dl1_1 = gshutter.Name("L1-1")
		dl1_2 = gshutter.Name("L1-2")
		dl2_1 = gshutter.Name("L2-1")
	)
	m := gshutter.Manage()
	m.Add(
		dl1_1,
		[]gshutter.Name{gshutter.ROOT},
		gshutter.CloseKiller(func() error {
			time.Sleep(time.Millisecond * 10)
			fmt.Println("L1-1")
			return nil
		}, func() {}),
	)
	m.Add(
		dl1_2,
		[]gshutter.Name{gshutter.ROOT},
		gshutter.CloseKiller(func() error {
			time.Sleep(time.Millisecond * 20)
			fmt.Println("L1-2")
			return nil
		}, func() {}),
	)
	m.Add(
		dl2_1,
		[]gshutter.Name{dl1_1, dl1_2},
		gshutter.CloseKiller(func() error {
			time.Sleep(time.Millisecond * 10)
			fmt.Println("L2-1")
			return nil
		}, func() {}),
	)
	go func() {
		time.Sleep(time.Millisecond * 10)
		m.Stop()
	}()
	m.WaitForGracefulShutdown()

	//Output:
	// L2-1
	// L1-1
	// L1-2
}
