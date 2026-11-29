package main

import (
	"fmt"

	"github.com/olexandr-m/go-gator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("error reading config: %v", err)
		return
	}

	err = cfg.SetUser("olexandr")
	if err != nil {
		fmt.Printf("error setting user: %v", err)
		return
	}

	cfg, err = config.Read()
	if err != nil {
		fmt.Printf("error reading updated config: %v", err)
		return
	}

	fmt.Printf("Read config successfully: %+v\n", cfg)
}
