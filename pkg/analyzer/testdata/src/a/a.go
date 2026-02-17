package a

import "log/slog"

func checkLogs() {
	slog.Info("bad message") // ok
	slog.Info("Bad message") // error: want "log message should start with a lowercase letter"
	slog.Info("Привет")      // error: want "log message should start with a lowercase letter" "log message should be in English only"
	slog.Info("hello123")    // ok
	slog.Info("hello!")      // error: want "log message should not contain special characters or emojis"

	slog.Info("user password change") // want "log message contains potentially sensitive data: password"
	slog.Error("failed with token")   // want "log message contains potentially sensitive data: token"
	slog.Debug("leak of secret data") // want "log message contains potentially sensitive data: secret"
}
