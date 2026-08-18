package config

import "testing"

func TestLoadReadsAndNormalizesEnvironment(t *testing.T) {
	t.Setenv("RISK_MESH_ENV", " test ")
	t.Setenv("HTTP_ADDR", " :18080 ")
	t.Setenv("KAFKA_BROKERS", " broker-a:9092, ,broker-b:9092 ")
	t.Setenv("KAFKA_ENABLED", "true")
	t.Setenv("REDIS_ENABLED", "not-a-bool")

	value := Load("unit-service")
	if value.Service != "unit-service" || value.Env != "test" || value.HTTPAddr != ":18080" {
		t.Fatalf("unexpected loaded config: %+v", value)
	}
	if len(value.KafkaBrokers) != 2 || value.KafkaBrokers[0] != "broker-a:9092" || value.KafkaBrokers[1] != "broker-b:9092" {
		t.Fatalf("unexpected brokers: %#v", value.KafkaBrokers)
	}
	if !value.KafkaEnabled || value.RedisEnabled {
		t.Fatalf("unexpected boolean configuration: kafka=%v redis=%v", value.KafkaEnabled, value.RedisEnabled)
	}
}

func TestLoadUsesDefaultsForEmptyEnvironment(t *testing.T) {
	for _, key := range []string{"RISK_MESH_ENV", "RISK_MESH_VERSION", "HTTP_ADDR", "RPC_ADDR", "KAFKA_BROKERS", "KAFKA_ENABLED", "REDIS_ENABLED"} {
		t.Setenv(key, "")
	}
	value := Load("defaults")
	if value.Env != "local" || value.Version != "0.1.0" || value.HTTPAddr != ":8080" || value.RPCAddr != ":9090" {
		t.Fatalf("defaults not applied: %+v", value)
	}
	if len(value.KafkaBrokers) != 1 || value.KafkaBrokers[0] != "127.0.0.1:29092" || value.KafkaEnabled || value.RedisEnabled {
		t.Fatalf("unexpected default dependencies: %+v", value)
	}
}

func TestLoadUsesIndependentGoLandServicePorts(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("RPC_ADDR", "")
	t.Setenv("RISK_MESH_ENV", "local")
	t.Setenv("USER_BOOTSTRAP_TOKEN", "")
	for service, want := range map[string][2]string{
		"api-gateway":        {":8080", ":9090"},
		"incident-service":   {":8081", ":9091"},
		"risk-service":       {":8082", ":9090"},
		"im-gateway":         {":8083", ":9090"},
		"market-service":     {":8084", ":9090"},
		"user-service":       {":8085", ":9095"},
		"im-service":         {":8086", ":9096"},
		"voice-orchestrator": {":8087", ":9090"},
	} {
		value := Load(service)
		if value.HTTPAddr != want[0] || value.RPCAddr != want[1] {
			t.Fatalf("service=%s http=%s rpc=%s want=%v", service, value.HTTPAddr, value.RPCAddr, want)
		}
	}
	if Load("user-service").UserBootstrapToken != "riskmesh-local-bootstrap" {
		t.Fatal("local user bootstrap token default was not applied")
	}
}

func TestBoolEnvAndSplit(t *testing.T) {
	t.Setenv("BOOL_TEST", "false")
	if boolEnv("BOOL_TEST", true) {
		t.Fatal("false environment value was not parsed")
	}
	t.Setenv("BOOL_TEST", "invalid")
	if !boolEnv("BOOL_TEST", true) {
		t.Fatal("invalid environment value should use fallback")
	}
	if got := split(" a, ,b,, "); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("split=%#v", got)
	}
}
