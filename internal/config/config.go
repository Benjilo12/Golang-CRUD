package config

import (
	"os"
	"github.com/joho/godotenv"
	"fmt"
)


//? Config holds the configuration values for the application
type Config struct {
	MongoURI     string
	Port         string
	MongoDBName string
}


//? Load reads the configuration values from environment variables and returns a Config struct
func Load() (Config, error) {
	// Load environment variables from .env file, reads the .env file and sets the environment variables accordingly
	//os.getenv => reads the value of an environment variable, if the variable is not found, it returns an empty string
	if err := godotenv.Load(); err != nil {
		return Config{}, fmt.Errorf("error loading .env file: %v", err)
	}
	mongoURI, err := extractEnv("MONGO_URI")
	if err != nil {
		return Config{}, err
	}

	mongoDBName, err := extractEnv("MONGO_DB_NAME")
	if err != nil {
		return Config{}, err
	}

	port, err := extractEnv("PORT")
	if err != nil {
		return Config{}, err
	}
	return Config{
		MongoURI:     mongoURI,
		MongoDBName: mongoDBName,
		Port:         port,
	}, nil
}


//? extractEnv retrieves the value of an environment variable and returns an error if the variable is not set
func extractEnv(key string) (string, error) {
val := os.Getenv(key)

if val == "" {
	return "", fmt.Errorf("environment variable %s not set", key)
}
return val, nil
}