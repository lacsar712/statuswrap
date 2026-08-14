package main

import (
	"fmt"

	"example.com/statuswrap/internal/status"
)

func main() {
	err := status.Wrap("get", status.ErrNotFound)
	fmt.Println(err, status.IsNotFound(err))
}
