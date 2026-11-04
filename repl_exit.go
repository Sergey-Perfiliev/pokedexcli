package main

import (
	"errors"
	"fmt"
	"os"
)

func commandExit(cfg *config, param string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return errors.New("Program exit!")
}
