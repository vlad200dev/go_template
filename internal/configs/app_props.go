package configs

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type AppProps struct {
	Env                   string
	DBHost                string
	DBPort                string
	DBUser                string
	DBPassword            string
	DBName                string
	ServerPort            string
	ConnectionPoolSize    int
	IdleConnetions        int
	MaxConnectionLifetime int
	MaxIdleTime           int
	HealthCheckPeriod     int
	MockoonBaseURL        string
	RedisAddress          string
	RedisPwd              string
	RedisDB               int
	RedisPoolSize         int
	RedisMinIdleConns     int
	TokenSecret           string
	TokenTTL              int
	KafkaBrokers          string
	KafkaTopic            string
	KafkaGroupID          string
}

func LoadAppProps() (*AppProps, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	cfg := &AppProps{
		Env:                   getEnv("ENV", "dev"),
		DBHost:                getEnv("POSTGRES_HOST", "localhost"),
		DBPort:                getEnv("POSTGRES_PORT", "5432"),
		DBUser:                getEnv("POSTGRES_USER", "postgres"),
		DBPassword:            getEnv("POSTGRES_PASSWORD", "postgres"),
		DBName:                getEnv("POSTGRES_DB", "postgres"),
		ServerPort:            getEnv("SERVER_PORT", "8080"),
		ConnectionPoolSize:    getEnvAsInt("POSTGRES_CONNECTION_POOL", 20),
		IdleConnetions:        getEnvAsInt("POSTGRES_IDLE_CONNECTIONS", 20),
		MaxConnectionLifetime: getEnvAsInt("POSTGRES_MAX_CONN_LIFETIME", 30),
		MaxIdleTime:           getEnvAsInt("POSTGRES_MAX_IDL_TIME", 5),
		HealthCheckPeriod:     getEnvAsInt("POSTGRES_HEALTH_CHECK_PERIOD", 1),
		MockoonBaseURL:        getEnv("MOCKOON_BASE_URL", "http://localhost:9098"),
		RedisAddress:          getEnv("REDIS_ADDRESS", "localhost:6379"),
		RedisPwd:              getEnv("REDIS_PASSWORD", "pwd"),
		RedisDB:               getEnvAsInt("REDIS_DB", 0),
		RedisPoolSize:         getEnvAsInt("REDIS_POOL_SIZE", 50),
		RedisMinIdleConns:     getEnvAsInt("REDIS_MIN_IDLE_CONNS", 10),
		TokenSecret:           getEnv("AUTH_TOKEN_SECRET", "secret"),
		TokenTTL:              getEnvAsInt("AUTH_REDIS_TTL", 60),
		KafkaBrokers:          getEnv("KAFKA_BROKERS", "localhost:9092"),
		KafkaTopic:            getEnv("KAFKA_TOPIC", "my-topic"),
		KafkaGroupID:          getEnv("KAFKA_GROUP_ID", "my-group"),
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvAsInt(name string, defaultVal int) int {
	if valStr := os.Getenv(name); valStr != "" {
		if val, err := strconv.Atoi(valStr); err == nil {
			return val
		}
	}
	return defaultVal
}
