package examples

import (
	"log"
	"log/slog"

	"go.uber.org/zap"
)

func badExamples() {
	slog.Error("Failed to connect to database")
	zap.L().Info("Starting server on port 8080")
	zap.L().Error("Failed to connect")

	slog.Info("ошибка подключения к базе данных")
	zap.L().Info("запуск сервера")
	zap.L().Warn("ошибка подключения")

	slog.Warn("warning: something went wrong...")
	zap.L().Info("server started! 🚀")
	zap.L().Error("connection failed!!!")
	zap.L().Warn("something went wrong...")

	slog.Debug("api_key=supersecret")
	zap.L().Info("user password: admin123")
	zap.L().Debug("api_key=supersecret")
	zap.L().Warn("token: abc123")

	password := "secret"
	apiKey := "key123"
	log.Print("user password: " + password)
	slog.Info("token: " + "abc123")
	zap.L().Info("api_key=" + apiKey)
	slog.Warn("secret" + " value exposed")
}

func goodExamples() {
	slog.Error("failed to connect to database")
	slog.Info("server started")
	slog.Error("connection failed")
	slog.Warn("something went wrong")
	slog.Debug("api request completed")

	zap.L().Info("starting server on port 8080")
	zap.L().Error("failed to connect to database")
	zap.L().Debug("request completed")
	zap.L().Warn("something went wrong")
	zap.L().Info("user authenticated successfully")
}
