package main

import (
	"context"
	"fmt"

	"github.com/PodySIN/task-5/pkg/conveyer"
	"github.com/PodySIN/task-5/pkg/handlers"
)

const bufferSize = 5

func main() {
	pipeline := conveyer.New(bufferSize)

	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "src", "mid")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "mid", []string{"out1", "out2"})
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"out1", "out2"}, "final")

	items := []string{"hello", "world", "foo", "bar", "baz"}
	for _, item := range items {
		if err := pipeline.Send("src", item); err != nil {
			fmt.Printf("failed to send message %q to channel %q: %v\n", item, "src", err)

			return
		}
	}

	ctx, cancel := context.WithCancel(context.TODO())
	defer cancel()

	errCh := make(chan error, 1)
	go func() { errCh <- pipeline.Run(ctx) }()

	for range items {
		res, err := pipeline.Recv("final")
		if err != nil {
			fmt.Printf("failed to receive message from channel %q: %v\n", "final", err)

			return
		}

		fmt.Printf("recv: %q\n", res)
	}

	cancel()

	if err := <-errCh; err != nil {
		fmt.Printf("conveyer stopped with error: %v\n", err)
	}
}
