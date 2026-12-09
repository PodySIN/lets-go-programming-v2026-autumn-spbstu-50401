package main

import (
	"context"
	"fmt"
	"os"

	"github.com/PodySIN/task-5/pkg/conveyer"
	"github.com/PodySIN/task-5/pkg/handlers"
)

const bufferSize = 5

func main() {
	c := conveyer.New(bufferSize)

	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "src", "mid")
	c.RegisterSeparator(handlers.SeparatorFunc, "mid", []string{"out1", "out2"})
	c.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"out1", "out2"}, "final")

	items := []string{"hello", "world", "foo", "bar", "baz"}
	for _, item := range items {
		if err := c.Send("src", item); err != nil {
			fmt.Fprintln(os.Stdout, "send:", err)

			return
		}
	}

	ctx, cancel := context.WithCancel(context.TODO())
	defer cancel()

	errCh := make(chan error, 1)
	go func() { errCh <- c.Run(ctx) }()

	for range items {
		res, err := c.Recv("final")
		if err != nil {
			fmt.Fprintln(os.Stdout, "recv:", err)

			return
		}

		fmt.Fprintf(os.Stdout, "recv: %q\n", res)
	}

	cancel()

	if err := <-errCh; err != nil {
		fmt.Fprintln(os.Stdout, "run:", err)
	}
}
