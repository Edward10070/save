package config

import (
	"os"
	"strconv"
	"strings"
)

// Config contains only process-level configuration. Domain configuration belongs
// in MongoDB and must not be baked into service images.
type Config struct {
	Env      string
	Version  string
	Service  string
	HTTPAddr string
	RPCAddr  string
	LogLevel string

	IncidentRPCAddr    string
	UserRPCAddr        string
	IMRPCAddr          string
	UserBootstrapToken string
	AuthSecret         string

	MongoURI      string
	MongoDatabase string

	KafkaBrokers []string
	KafkaEnabled bool
	KafkaGroupID string

	RedisAddr    string
	RedisEnabled bool

	InfluxURL      string
	InfluxMarketDB string
	InfluxRiskDB   string
	InfluxToken    string
	MinIOEndpoint  string
}

func Load(service string) Config {
	httpAddr, rpcAddr := serviceAddresses(service)
	environment := env("RISK_MESH_ENV", "local")
	bootstrapToken := env("USER_BOOTSTRAP_TOKEN", "")
	if bootstrapToken == "" && environment == "local" {
		bootstrapToken = "riskmesh-local-bootstrap"
	}
	return Config{
		Env:                environment,
		Version:            env("RISK_MESH_VERSION", "0.1.0"),
		Service:            service,
		HTTPAddr:           env("HTTP_ADDR", httpAddr),
		RPCAddr:            env("RPC_ADDR", rpcAddr),
		LogLevel:           env("LOG_LEVEL", "INFO"),
		IncidentRPCAddr:    env("INCIDENT_RPC_ADDR", "127.0.0.1:9091"),
		UserRPCAddr:        env("USER_RPC_ADDR", "127.0.0.1:9095"),
		IMRPCAddr:          env("IM_RPC_ADDR", "127.0.0.1:9096"),
		UserBootstrapToken: bootstrapToken,
		AuthSecret:         env("AUTH_SECRET", "riskmesh-local-auth-secret"),
		MongoURI:           env("MONGO_URI", "mongodb://127.0.0.1:27017/riskmesh?replicaSet=rs0&directConnection=true"),
		MongoDatabase:      env("MONGO_DATABASE", "riskmesh"),
		KafkaBrokers:       split(env("KAFKA_BROKERS", "127.0.0.1:29092")),
		KafkaEnabled:       boolEnv("KAFKA_ENABLED", false),
		KafkaGroupID:       env("KAFKA_GROUP_ID", "riskmesh-local"),
		RedisAddr:          env("REDIS_ADDR", "127.0.0.1:6379"),
		RedisEnabled:       boolEnv("REDIS_ENABLED", false),
		InfluxURL:          env("INFLUX_URL", "http://127.0.0.1:8181"),
		InfluxMarketDB:     env("INFLUX_DATABASE_MARKET", "nexus_market_hot"),
		InfluxRiskDB:       env("INFLUX_DATABASE_RISK", "nexus_risk_hot"),
		InfluxToken:        env("INFLUX_TOKEN", ""),
		MinIOEndpoint:      env("MINIO_ENDPOINT", "127.0.0.1:9000"),
	}
}

func serviceAddresses(service string) (string, string) {
	switch strings.TrimSpace(service) {
	case "api-gateway":
		return ":8080", ":9090"
	case "incident-service":
		return ":8081", ":9091"
	case "risk-service":
		return ":8082", ":9090"
	case "im-gateway":
		return ":8083", ":9090"
	case "market-service":
		return ":8084", ":9090"
	case "user-service":
		return ":8085", ":9095"
	case "im-service":
		return ":8086", ":9096"
	case "voice-orchestrator":
		return ":8087", ":9090"
	default:
		return ":8080", ":9090"
	}
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func boolEnv(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func split(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if item := strings.TrimSpace(part); item != "" {
			result = append(result, item)
		}
	}
	return result
}
