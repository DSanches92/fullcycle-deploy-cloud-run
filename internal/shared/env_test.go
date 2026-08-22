package shared

import (
	"testing"
)

func TestNewEnv_Success(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PORT", "9090")
	t.Setenv("WEATHER_API_KEY", "test-key")

	env, err := NewEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if env.Port != "9090" {
		t.Errorf("Port = %q, want %q", env.Port, "9090")
	}
	if env.WeatherAPIKey != "test-key" {
		t.Errorf("WeatherAPIKey = %q, want %q", env.WeatherAPIKey, "test-key")
	}
}

func TestNewEnv_DefaultPort(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PORT", "")
	t.Setenv("WEATHER_API_KEY", "test-key")

	env, err := NewEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if env.Port != "8080" {
		t.Errorf("Port = %q, want default %q", env.Port, "8080")
	}
}

func TestNewEnv_MissingAPIKey(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("WEATHER_API_KEY", "")

	env, err := NewEnv()
	if env != nil {
		t.Errorf("expected nil env, got %+v", env)
	}
	if err == nil {
		t.Fatal("expected error for missing WEATHER_API_KEY, got nil")
	}
	if err.Error() != "WEATHER_API_KEY is required" {
		t.Errorf("error = %q, want %q", err.Error(), "WEATHER_API_KEY is required")
	}
}
