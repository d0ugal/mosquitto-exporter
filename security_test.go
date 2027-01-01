package main

import (
	"fmt"
	"strings"
	"testing"
)

// The MQTT client ignores TLS settings for a plaintext scheme, so the password
// would cross the network unencrypted although TLS was asked for.
func TestTLSWithPlaintextEndpointIsRefused(t *testing.T) {
	for _, endpoint := range []string{"tcp://broker:1883", "mqtt://broker:1883", "ws://broker:9001"} {
		t.Setenv("MOSQUITTO_BROKER_ENDPOINT", endpoint)
		t.Setenv("MOSQUITTO_TLS_ENABLED", "true")

		if _, err := LoadConfig(""); err == nil {
			t.Errorf("TLS with %s was accepted", endpoint)
		}
	}
}

func TestInsecureSkipVerifyFalseDoesNotEnableTLS(t *testing.T) {
	t.Setenv("MOSQUITTO_TLS_INSECURE_SKIP_VERIFY", "false")

	cfg, err := LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Mosquitto.TLS.Enabled {
		t.Error("TLS was enabled")
	}
}

func TestMisspeltBooleanIsRefused(t *testing.T) {
	t.Setenv("MOSQUITTO_TLS_ENABLED", "yes please")

	if _, err := LoadConfig(""); err == nil {
		t.Error("an unreadable MOSQUITTO_TLS_ENABLED was ignored")
	}
}

func TestBrokerPasswordIsNotDisplayed(t *testing.T) {
	t.Setenv("MOSQUITTO_BROKER_ENDPOINT", "tcp://user:hunter2@broker:1883")

	cfg, err := LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}

	if shown := fmt.Sprint(cfg.GetDisplayConfig()); strings.Contains(shown, "hunter2") {
		t.Errorf("password is displayed: %s", shown)
	}
}
