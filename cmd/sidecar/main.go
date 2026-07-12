package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func main() {
	// Get Kube config
	config, err := rest.InClusterConfig()
	if err != nil {
		if errors.Is(err, rest.ErrNotInCluster) {
			slog.Error("This application is not running as a Kubernetes pod. Exiting")
			os.Exit(1)
		} else {
			slog.Error("Unexpected error", "error", err)
			os.Exit(1)
		}
	}
	// Get the pod namespace
	namespace, err := os.ReadFile("/var/run/secrets/kubernetes.io/serviceaccount/namespace")
	if err != nil {
		slog.Error("Unable to read namespace file", "error", err)
		os.Exit(1)
	}
	// convert to a string
	namespaceString := strings.TrimSpace(string(namespace))
	// Create the client
	clientSet, err := kubernetes.NewForConfig(config)
	if err != nil {
		slog.Error("Error creating clientSet", "error", err)
		os.Exit(1)
	}
	// build the ConfigMap Endpoint
	// config map name, filtered on configmap app-config
	selector := fields.OneTermEqualSelector("metadata.name", "app-config")
	watcher, err := clientSet.CoreV1().ConfigMaps(namespaceString).Watch(context.Background(), metav1.ListOptions{
		FieldSelector: selector.String(),
	})
	// TODO: add the for over the watcher and act on events
}
