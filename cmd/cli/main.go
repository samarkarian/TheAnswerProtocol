package main

import (
	"fmt"

	"github.com/samarkarian/TheAnswerProtocol/internal/client"
)

func main() {
	_, err := client.Dial("localhost:4243")
	if err != nil {
		fmt.Printf("err: %v\n", err)
	}
	for {
	}
}
