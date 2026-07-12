// Demo of a hot-reloadable API that handles updates to its config through a sidecar.
package main

import (
	"demo-k8s-sidecar/internal/config"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
)

type Server struct {
	Store *config.ConfigStore
}

func (s *Server) printConfig(w http.ResponseWriter, r *http.Request) {
	// transform the config to Json
	configJson, err := json.Marshal(s.Store.Get())
	if err != nil {
		slog.Error("Error marshalling config into json", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "Error printing config")
		return
	}
	// return the config to the caller
	w.Header().Set("Content-Type", "application/json")
	// return status http 200 OK
	w.WriteHeader(http.StatusOK)
	// print the json config
	w.Write(configJson)
}

func main() {
	configServer := Server{Store: &config.ConfigStore{}}
	// Load the configuration json file
	configFilePath := os.Getenv("CONFIG_FILE_PATH")
	if configFilePath != "" {
		configuration, err := config.LoadConfigFromFile(configFilePath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				slog.Info("No configuration file found, server will use the default configuration")
			} else {
				slog.Error("Error reading configuration file", "error", err)
				os.Exit(1)
			}
		}
		if configuration != nil {
			// Set the configuration from the configuration file
			slog.Info("Configuration file successfully read", "Config Name", configuration.Name, "Api Version", configuration.ApiVersion, "Allowed IPs", configuration.AllowedIPs, "Allow Experimental features", configuration.ExperimentalFeatureFlagEnabled)
			configServer.Store.Set(configuration)
		}
	}
	// If nothing is loaded, we use a default value
	if configServer.Store.Get() == nil { // .Get returns nil if the store has not been Set yet
		slog.Info("Setting up the web server with the default config values")
		// The config has not been set, use default
		configServer.Store.Set(&config.Config{
			Name:                           "I am the default config!",
			ApiVersion:                     1,
			AllowedIPs:                     []string{"127.0.0.1"},
			ExperimentalFeatureFlagEnabled: false,
		})
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", configServer.printConfig)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	slog.Info("Starting the web server", "addr", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("Error starting web server", "error", err)
		os.Exit(1)
	}
}
