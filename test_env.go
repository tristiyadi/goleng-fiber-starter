package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("No .env file")
	}
	fmt.Println("DB_HOST:", os.Getenv("DB_HOST"))
}
