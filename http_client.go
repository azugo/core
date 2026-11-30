package core

import (
	"azugo.io/core/http"
)

func (a *App) initHTTPClient() {
	if a.httpClient != nil {
		return
	}

	opts := []http.Option{
		http.Instrumenter(a.Instrumenter()),
		http.Context(a.bgctx),
	}

	if a.config != nil && a.config.Ready() && a.config.HTTPClient != nil {
		opts = append(opts, a.config.HTTPClient)
	}

	a.httpClient = http.NewClient(opts...)
}

// HTTPClient returns the application HTTP client, optionally using a named configuration.
func (a *App) HTTPClient(name ...string) (http.Client, error) {
	a.initHTTPClient()

	if len(name) > 0 {
		return a.httpClient.WithConfiguration(name[0])
	}

	return a.httpClient, nil
}
