package main

import (
    "github.com/joho/godotenv"
    "github.com/VAISHAKH-GK/syncdraft-core/internal/server"
)

func main() {
    godotenv.Load()
    server.Run()
}