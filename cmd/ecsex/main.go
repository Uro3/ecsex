package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Uro3/ecsex"
)

func main() {
	ctx := context.Background()
	if err := ecsex.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "[Error] %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}
