package logging

import (
	"time"

	"github.com/SuperNinjaFat/Recipe-API/lib/config"
	"github.com/getsentry/sentry-go"
	sentryhook "github.com/getsentry/sentry-go/logrus"
	"github.com/sirupsen/logrus"
)

// Set up Sentry logging functionality
func initSentryHook() error {
	// Load DSN and Environment settings from sample config
	dsn := config.SetFromOptionalEnv("Sentry logging DSN", "RECIPEAPI_LOG_SENTRY_DSN", "")
	if dsn == "" {
		Logger.Info("[sentry logging] No dsn set in the config to set up sentry logging, Sentry logging not enabled.")
		return nil
	}

	// Initialize sentry off of settings
	clientOptions := sentry.ClientOptions{
		Environment:      "production",
		Dsn:              dsn,
		AttachStacktrace: true,
		Debug:            true,
		EnableLogs:       true,
	}

	// Set up Sentry hook
	hook, err := sentryhook.NewEventHook(logrus.AllLevels, clientOptions)
	if err != nil {
		sentryHookErrEntry := Logger.WithError(err)
		if err.Error() == "[Sentry] DsnParseError: invalid scheme" {
			sentryHookErrEntry.Warn("Couldn't set up Sentry hook due to invalid Sentry DSN scheme. Please verify the DSN setting in the config.")
		} else {
			sentryHookErrEntry.Error("Encountered an error setting up Sentry hook")
		}
		return err
	}
	Logger.AddHook(hook)

	return nil
}

func FlushSentry() bool {
	// Flush buffered events before the program terminates.
	return sentry.Flush(2 * time.Second)
}
