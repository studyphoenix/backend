package config

import (
	"os"
	"strconv"

	"github.com/TwiN/logr"
)

func loadEnvVarSettings(conf *Config) {
	frontendUrl, ok := os.LookupEnv("FRONTEND_URL")
	if ok {
		(*conf).Urls.FrontendURL = frontendUrl
	}
	backendUrl, ok := os.LookupEnv("BACKEND_URL")
	if ok {
		(*conf).Urls.BackendURL = backendUrl
	}
	defaultRedirect, ok := os.LookupEnv("DEFAULT_REDIRECT")
	if ok {
		(*conf).Urls.DefaultRedirect = defaultRedirect
	}
	dataDir, ok := os.LookupEnv("DATA_DIR")
	if ok {
		(*conf).Datadir = dataDir
	}

	testingMode, ok := os.LookupEnv("TEST_MODE")
	if ok && testingMode == "true" {
		logr.Warn("Testing mode enabled")
		(*conf).Urls.DefaultRedirect = "/"
		(*conf).TestingMode = true
		apikey := "magic_key_api_key_test_mode_studyphoenix"
		(*conf).ApiKey = &apikey
	}

	magicApiKey, ok := os.LookupEnv("MAGIC_KEY_API_KEY")
	if ok {
		(*conf).ApiKey = &magicApiKey
	}

	magicKeyNoLogin, ok := os.LookupEnv("MAGIC_KEY_NO_LOGIN")
	if ok {
		active, err := strconv.ParseBool(magicKeyNoLogin)
		if err != nil {
			(*conf).MagicRequiresLogin = new(false)
		} else {
			(*conf).MagicRequiresLogin = &active
		}
	}
}
