package config

import (
	"errors"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"strconv"
)

type Config struct {
	Environment string
	Address     string
	LogLevel    slog.Level
}

func Load() (Config, error) {
	return load(os.LookupEnv)
}

func load(lookup func(string) (string, bool)) (Config, error) {
	value := func(key, fallback string) string {
		if v, ok := lookup(key); ok {
			return v
		}
		return fallback
	}

	env := value("APP_ENV", "development")
	switch env {
	case "development", "test", "production":
	default:
		return Config{}, errors.New("APP_ENV must be development, test or production")
	}

	allow := value("HTTP_ALLOW_NON_LOOPBACK", "false")
	if allow != "true" && allow != "false" {
		return Config{}, errors.New("HTTP_ALLOW_NON_LOOPBACK must be true or false")
	}

	host := value("HTTP_HOST", "127.0.0.1")
	if host == "localhost" {
		host = "127.0.0.1"
	}
	ip, err := netip.ParseAddr(host)
	if host == "0.0.0.0" && allow != "true" {
		return Config{}, errors.New("HTTP_HOST 0.0.0.0 requires HTTP_ALLOW_NON_LOOPBACK=true")
	}
	if err != nil || ip.Zone() != "" || (!ip.IsLoopback() && host != "0.0.0.0") {
		return Config{}, errors.New("HTTP_HOST must be localhost, a loopback IP address or explicitly enabled 0.0.0.0")
	}

	port, err := strconv.ParseUint(value("HTTP_PORT", "8080"), 10, 16)
	if err != nil || port == 0 {
		return Config{}, errors.New("HTTP_PORT must be an integer from 1 to 65535")
	}

	var level slog.Level
	switch value("LOG_LEVEL", "info") {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		return Config{}, errors.New("LOG_LEVEL must be debug, info, warn or error")
	}
	return Config{Environment: env, Address: net.JoinHostPort(ip.String(), strconv.FormatUint(port, 10)), LogLevel: level}, nil
}
