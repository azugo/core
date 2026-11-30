package core

import (
	"os"
	"testing"

	"azugo.io/core/config"

	"github.com/go-quicktest/qt"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func newTestApp() (*App, func(), *observer.ObservedLogs, error) {
	os.Setenv("ENVIRONMENT", string(EnvironmentDevelopment))
	a := New()

	conf := config.New()
	if err := conf.Load(nil, conf, string(a.Env())); err != nil {
		return nil, func() {}, nil, err
	}
	a.AppName = "Test"
	a.SetVersion("1.0.0", "test")
	a.SetConfig(nil, conf)

	observedZapCore, observedLogs := observer.New(zap.InfoLevel)
	if err := a.ReplaceLogger(zap.New(observedZapCore)); err != nil {
		return nil, func() {}, nil, err
	}

	return a, func() {
		a.Stop()
		_ = os.Unsetenv("ENVIRONMENT")
	}, observedLogs, nil
}

func TestNewApp(t *testing.T) {
	a, cleanup, logs, err := newTestApp()
	qt.Assert(t, qt.IsNil(err))
	qt.Assert(t, qt.IsNotNil(a))

	t.Cleanup(cleanup)

	err = a.Start()
	qt.Assert(t, qt.IsNil(err))

	qt.Check(t, qt.Equals(a.Env(), EnvironmentDevelopment))
	qt.Check(t, qt.HasLen(logs.All(), 0))
	qt.Check(t, qt.Equals(a.String(), "Test 1.0.0 (built with test)"))
}

func TestAppHTTPClientNamedConfiguration(t *testing.T) {
	a := New()

	conf := config.New()
	conf.AddModifier(func(v *viper.Viper) {
		v.Set("http_client.clients.api.base_url", "http://api.test")
		v.Set("http_client.clients.api.max_response_body", 1024)
	})
	qt.Assert(t, qt.IsNil(conf.Load(nil, conf, string(a.Env()))))
	a.SetConfig(nil, conf)
	qt.Assert(t, qt.IsNil(a.Start()))
	t.Cleanup(a.Stop)

	c, err := a.HTTPClient("api")
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(c.BaseURL(), "http://api.test"))
}
