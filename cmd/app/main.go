package main

import (
	"fmt"
	"lina/internal/app"
)

func main() {
	fmt.Println("Hello")
	a := app.NewApp()
	a.Run()
}
