package main

import (
	"context"
	"fmt"

	"github.com/PodySIN/task-5/pkg/conveyer"
	"github.com/PodySIN/task-5/pkg/handlers"
)

func main() {
	c := conveyer.New(5)

	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "src", "mid")
	c.RegisterSeparator(handlers.SeparatorFunc, "mid", []string{"out1", "out2"})
	c.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"out1", "out2"}, "final")

	items := []string{"hello", "world", "foo", "bar", "baz"}
	for _, item := range items {
		if err := c.Send("src", item); err != nil {
			fmt.Println("send:", err)
			return
		}
	}

	ctx, cancel := context.WithCancel(context.TODO())
	defer cancel()

	go c.Run(ctx)

	for range items {
		res, err := c.Recv("final")
		if err != nil {
			fmt.Println("recv:", err)
			return
		}
		fmt.Printf("recv: %q\n", res)
	}
}
