package main

import (
	"fmt"
	"github.com/metamedica/metamedica-auth-go/internal/config"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(cfg)
}
