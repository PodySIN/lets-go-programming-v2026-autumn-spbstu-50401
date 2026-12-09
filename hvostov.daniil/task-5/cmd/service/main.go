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
			fmt.Println("failed to send message", item, "to channel src:", err)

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
			fmt.Println("failed to receive message from channel final:", err)

			return
		}

		if res == conveyer.Undefined {
			break
		}

		fmt.Println(res)
	}

	cancel()

	if err := <-errCh; err != nil {
		fmt.Println("pipeline stopped with error:", err)
	}
}
