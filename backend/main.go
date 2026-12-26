package main

import (
	controller "backend/Controller"
	"fmt"
)

func main() {
	fmt.Println("hello new world !")
	controller.CreateServer(":8080")
}
