package config

import "os"


type Config struct{
	DBHost string
	DBPort string
	DBUser string
	DBPassword string
	DBName string
}

func Load() *Config{
	return &Config{
		DBHost: getEnv("DB_HOST","localhost"),
		DBPort: getEnv("DB_PORT","5432"),
		DBUser: getEnv("DB_USER","user"),
		DBPassword: getEnv("DB_PASSWORD","password"),
		DBName: getEnv("DB_NAME","mydb"),
	}
}

func getEnv(key,defaultValue string) string{
	v := os.Getenv(key)
	if v == "" {
		return defaultValue
	}
	return v
}