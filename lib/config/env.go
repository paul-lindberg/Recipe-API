package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadEnvFile() {
	err := godotenv.Load()
	if err != nil {
		if os.IsNotExist(err) {
			log.Println("[env loading] [INFO] No .env file found, reading from environment directly.")
		} else {
			log.Fatal("[env loading] [FATAL] Encountered an error loading env file:", err)
		}
	} else {
		log.Println("[env loading] [INFO] .env file loaded successfully, using it for settings.")
	}
}

func SetFromRequiredEnv(parameterFriendlyName string, parameterName string) string {
	envValue := os.Getenv(parameterName)
	if envValue == "" {
		log.Fatal("[env loading] [FATAL] No " + parameterFriendlyName + " provided. Please set " + parameterName + " in your environment.")
	}
	return envValue
}

func SetFromOptionalEnv(parameterFriendlyName string, parameterName string, defaultValue string) string {
	envValue := os.Getenv(parameterName)
	if envValue == "" {
		log.Println("[env loading] [WARNING] No " + parameterFriendlyName + " provided. Defaulting to \"" + defaultValue + "\" for the value. Set " + parameterName + " in your environment to change.")
		envValue = defaultValue
	}
	return envValue
}
