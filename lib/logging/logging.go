package logging

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/SuperNinjaFat/Recipe-API/lib/config"
	"github.com/sirupsen/logrus"
)

var Logger *logrus.Logger

func InitLogger() {
	Logger = logrus.New()

	// Set up daily log rotation
	currentDate := time.Now()
	dateString := fmt.Sprintf("%d-%02d-%02d", currentDate.Year(), currentDate.Month(), currentDate.Day())
	pathParts := strings.Split(config.SetFromOptionalEnv("Log filepath", "RECIPEAPI_LOG_PATH", "recipeApi.log"), ".log")
	filePath := fmt.Sprintf("%s%s.log", pathParts[0], dateString)

	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		logrus.Warnf("[init logger] [WARN] Encountered an error opening/creating log file \"%s\", unable to use for logging: %s", filePath, err)
	} else {
		logrus.Infof("[init logger] [INFO] logfile \"%s\" opened/created successfully, setting as log output.", filePath)
		Logger.SetOutput(file)
	}

	Logger.SetFormatter(&logrus.JSONFormatter{})
	Logger.ReportCaller = true

	// Set log level from config
	logLevel := config.SetFromOptionalEnv("Log level", "RECIPEAPI_LOG_LEVEL", "info")

	level, err := logrus.ParseLevel(logLevel)
	if err != nil {
		logrus.Warnf("Invalid log level '%s', defaulting to info", logLevel)
		level = logrus.InfoLevel
	}
	Logger.SetLevel(level)

	// Set up Sentry
	err = initSentryHook()
	if err != nil {
		Logger.Warn("[sentry logging] Encountered an error setting up Sentry hook with logging, Sentry logging not enabled.")
	}
}
