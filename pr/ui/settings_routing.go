package ui

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"path/filepath"
	"runtime"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/verify"
)

type routingCatalog struct {
	Frameworks []parsers.Framework          `json:"frameworks"`
	Aliases    map[string]parsers.Framework `json:"aliases"`
	Linters    []string                     `json:"linters"`
	OS         string                       `json:"os"`
}

type whenSample struct {
	When       string            `json:"when"`
	OS         string            `json:"os"`
	CI         bool              `json:"ci"`
	Frameworks []string          `json:"frameworks"`
	Linters    []string          `json:"linters"`
	Changed    []string          `json:"changed"`
	Env        map[string]string `json:"env"`
}

type whenResult struct {
	Matches bool `json:"matches"`
}

func registerRoutingSettings(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/settings/remote", func(w http.ResponseWriter, _ *http.Request) {
		aliases := make(map[string]parsers.Framework)
		for _, name := range parsers.FrameworkNames() {
			framework, err := parsers.ParseFramework(name)
			if err != nil {
				respondError(w, http.StatusInternalServerError, err.Error())
				return
			}
			aliases[name] = framework
		}
		respondJSON(w, http.StatusOK, routingCatalog{Frameworks: parsers.AllFrameworks, Aliases: aliases, Linters: verify.BuiltinLinterNames, OS: runtime.GOOS})
	})
	mux.HandleFunc("POST /api/settings/remote/when", func(w http.ResponseWriter, r *http.Request) {
		var sample whenSample
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&sample); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		if decoder.Decode(&struct{}{}) != io.EOF {
			respondError(w, http.StatusBadRequest, "expected one JSON sample")
			return
		}
		ok, err := remote.PreviewWhen(sample.When, sample.OS, remote.PlanInput{
			Changed: sample.Changed, Frameworks: sample.Frameworks, Linters: sample.Linters, CI: sample.CI, Env: sample.Env,
		})
		if err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondJSON(w, http.StatusOK, whenResult{Matches: ok})
	})
}

func validateRouting(path string, draft verify.RemoteConfig) error {
	if err := draft.Validate(); err != nil || len(draft.Rules) == 0 {
		return err
	}
	trace, err := verify.LoadGavelConfigTrace(filepath.Dir(path))
	if err != nil {
		return err
	}
	runners := make(map[string]verify.RemoteRunner)
	for _, source := range trace.Sources {
		if source.Path == path {
			break
		}
		maps.Copy(runners, source.Config.Remote.Runners)
	}
	maps.Copy(runners, draft.Runners)
	draft.Runners = runners
	return remote.ValidateRules(draft)
}

func addRoutingOpenAPI(document map[string]any) error {
	schemas := document["components"].(map[string]any)["schemas"].(map[string]any)
	paths := document["paths"].(map[string]any)
	sample, err := todoOpenAPISchema(&whenSample{}, schemas)
	if err != nil {
		return err
	}
	for _, op := range []struct {
		method, path, id, summary string
		result                    any
	}{
		{"get", "/api/settings/remote", "routingCatalog", "List remote routing options", &routingCatalog{}},
		{"post", "/api/settings/remote/when", "previewWhen", "Evaluate a remote rule condition against a sample", &whenResult{}},
	} {
		result, err := todoOpenAPISchema(op.result, schemas)
		if err != nil {
			return err
		}
		responses := map[string]any{"200": map[string]any{"description": op.summary, "content": map[string]any{
			"application/json": map[string]any{"schema": map[string]any{"$ref": "#/components/schemas/" + result}}}}}
		operation := map[string]any{"operationId": op.id, "summary": op.summary, "responses": responses}
		if op.method == "post" {
			operation["requestBody"] = jsonRequestBody(sample)["requestBody"]
			responses["400"] = map[string]any{"description": "Invalid expression or sample"}
		}
		paths[op.path] = map[string]any{op.method: operation}
	}
	return nil
}
