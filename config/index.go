package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type envConfig struct {
	AppPort string
}

func (e *envConfig) LoadConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Panic("ENV file not loaded")
	}

	e.AppPort = loadString("APP_PORT", ":8080")
}

var Config envConfig

func init() {
	Config.LoadConfig() // Runds automatically when the program starts
}

func loadString(key string, fallback string) string {
	val, ok := os.LookupEnv(key) // Look for "APP_PORT" in environment

	if !ok {
		log.Panic("APP_PORT is not loaded") // Crash if not found
		return fallback
	}
	return val // Return the value that was found.

}
