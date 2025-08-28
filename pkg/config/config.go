package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	// Database
	PostgresUser   string
	PostgresPass   string
	PostgresHost   string
	PostgresPort   string
	PostgresDBName string

	// Keycloak
	KeycloakRealm      string
	KeycloakClientID   string
	KeycloakSecret     string
	KeycloakAuthServer string
}

// LoadConfig loads environment variables from .env file and OS
func LoadConfig() *Config {
	// .env dosyasını yükle
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, falling back to system environment variables")
	}

	cfg := &Config{
		// Postgres
		PostgresUser:   os.Getenv("POSTGRES_USER"),
		PostgresPass:   os.Getenv("POSTGRES_PASSWORD"),
		PostgresHost:   os.Getenv("POSTGRES_HOST"),
		PostgresPort:   os.Getenv("POSTGRES_PORT"),
		PostgresDBName: os.Getenv("POSTGRES_DB"),

		// Keycloak
		KeycloakRealm:      os.Getenv("KEYCLOAK_REALM"),
		KeycloakClientID:   os.Getenv("KEYCLOAK_CLIENT_ID"),
		KeycloakSecret:     os.Getenv("KEYCLOAK_CLIENT_SECRET"),
		KeycloakAuthServer: os.Getenv("KEYCLOAK_AUTH_SERVER"),
	}

	if cfg.PostgresUser == "" || cfg.PostgresPass == "" || cfg.PostgresDBName == "" {
		log.Fatal("Database configuration is missing in environment variables")
	}

	if cfg.KeycloakRealm == "" || cfg.KeycloakClientID == "" || cfg.KeycloakAuthServer == "" {
		log.Fatal("Keycloak configuration is missing in environment variables")
	}

	return cfg
}
