package main

import (
	"sync"

	"github.com/flanksource/clicky/shutdown"
	"github.com/flanksource/commons-db/plugin/datasource"
	"github.com/flanksource/commons-db/plugin/eventsource"
	"github.com/flanksource/commons-db/plugin/fixturestep"
	"github.com/flanksource/commons-db/query/datasources"
	"github.com/flanksource/commons/logger"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/events"
	"github.com/flanksource/gavel/fixtures/kinds/query"
	"github.com/flanksource/gavel/fixtures/kinds/stepplugin"
)

// The search paths are read at start, before anything a fixture or repository sets.
var (
	eventPluginFamily     = eventsource.Family(events.KindTaken)
	eventPluginSearchPath = eventPluginFamily.SearchPath()
	stepPluginFamily      = fixturestep.Family(fixtures.DefaultKinds.Taken)
	stepPluginSearchPath  = stepPluginFamily.SearchPath()
	dataSourceSearchPath  = datasources.DefaultSearchPath()
)

// stepPlugins are the fixture-<kind> executables of this process's own
// FIXTURE_PLUGINS_DIR and $PATH, looked for once.
var stepPlugins = sync.OnceValue(func() fixtures.KindSource {
	registry := fixturestep.Open(fixturestep.Options{Binaries: stepPluginFamily.Discover(stepPluginSearchPath), Host: "gavel"})
	shutdown.AddHook("fixture step plugins", func() {
		if err := registry.Close(); err != nil {
			logger.Warnf("stop fixture step plugins: %v", err)
		}
	})
	return stepplugin.Source{Registry: registry}
})

// dataSources makes the datasource-<type> executables of this process's own
// DATASOURCE_PLUGINS_DIR and $PATH providers a query step can name, once.
var dataSources = sync.OnceValue(func() error {
	registry := datasource.Open(datasource.Options{Binaries: datasources.Discover(dataSourceSearchPath), Host: "gavel"})
	release, err := datasources.Register(registry)
	if err != nil {
		return err
	}
	shutdown.AddHook("data source plugins", func() {
		release()
		if err := registry.Close(); err != nil {
			logger.Warnf("stop data source plugins: %v", err)
		}
	})
	return nil
})

// eventPlugins are the event-<kind> executables of this process's own
// EVENT_PLUGINS_DIR and $PATH, looked for once.
var eventPlugins = sync.OnceValue(func() *eventsource.Registry {
	registry := eventsource.Open(eventsource.Options{Binaries: eventPluginFamily.Discover(eventPluginSearchPath), Host: "gavel"})
	shutdown.AddHook("event source plugins", func() {
		if err := registry.Close(); err != nil {
			logger.Warnf("stop event source plugins: %v", err)
		}
	})
	return registry
})

func init() {
	fixtures.DefaultKinds.Plugins = stepPlugins
	query.DataSources = dataSources
	events.Plugins = eventPlugins
}

// disablePlugins turns every plugin off: one answers as this process, not as
// the tenant asking.
func disablePlugins() {
	fixtures.ConnectionPlugins = nil
	fixtures.DefaultKinds.Plugins = nil
	query.DataSources = nil
	events.Plugins = nil
}
