package main

import (
	controller "backend/Controller"
	"fmt"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("env file path err : ", err)
	}
	controller.StartServer()
}
