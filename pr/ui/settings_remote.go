package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/verify"
)

// remoteSettings is what the settings page edits remote: with: the form that
// `gavel remote edit` asks, and the names that rules select.
type remoteSettings struct {
	Schema     json.RawMessage              `json:"schema"`
	Defaults   map[string]any               `json:"defaults"`
	Frameworks []parsers.Framework          `json:"frameworks"`
	Aliases    map[string]parsers.Framework `json:"aliases"`
	Linters    []string                     `json:"linters"`
	OS         string                       `json:"os"`
}

type remoteRunnerAnswers struct {
	Name   string              `json:"name"`
	Base   verify.RemoteRunner `json:"base"`
	Values map[string]any      `json:"values"`
}

type remoteWhenSample struct {
	When       string            `json:"when"`
	OS         string            `json:"os"`
	CI         bool              `json:"ci"`
	Frameworks []string          `json:"frameworks"`
	Linters    []string          `json:"linters"`
	Changed    []string          `json:"changed"`
	Env        map[string]string `json:"env"`
}

type remoteWhenResult struct {
	Matches bool `json:"matches"`
}

func registerRemoteSettings(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/settings/remote", handleRemoteSettings)
	mux.HandleFunc("POST /api/settings/remote/runner/form", handleRemoteRunnerForm)
	mux.HandleFunc("POST /api/settings/remote/runner", handleRemoteRunner)
	mux.HandleFunc("POST /api/settings/remote/when", handleRemoteWhen)
}

func handleRemoteSettings(w http.ResponseWriter, _ *http.Request) {
	aliases := make(map[string]parsers.Framework)
	for _, name := range parsers.FrameworkNames() {
		framework, err := parsers.ParseFramework(name)
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		aliases[name] = framework
	}
	defaults, err := verify.NewRunnerForm(verify.RemoteRunner{}).
		Merge(verify.RunnerForm{Runtime: verify.RuntimeSSH, Image: verify.DefaultRunnerImage}).Values()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, remoteSettings{
		Schema: verify.RunnerFormSchema(verify.RunnerFormOptions{Edit: true}), Defaults: defaults,
		Frameworks: parsers.AllFrameworks, Aliases: aliases, Linters: verify.BuiltinLinterNames, OS: runtime.GOOS,
	})
}

func handleRemoteRunnerForm(w http.ResponseWriter, r *http.Request) {
	var runner verify.RemoteRunner
	if err := decodeRemoteSettings(w, r, &runner); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	values, err := verify.NewRunnerForm(runner).Values()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, values)
}

func handleRemoteRunner(w http.ResponseWriter, r *http.Request) {
	var answers remoteRunnerAnswers
	if err := decodeRemoteSettings(w, r, &answers); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	runner, err := answers.runner()
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, runner)
}

func (a remoteRunnerAnswers) runner() (verify.RemoteRunner, error) {
	form, err := verify.ParseRunnerForm(a.Values)
	if err != nil {
		return verify.RemoteRunner{}, err
	}
	runner, err := form.Runner(a.Base)
	if err != nil {
		return verify.RemoteRunner{}, err
	}
	return runner, verify.RemoteConfig{Runners: map[string]verify.RemoteRunner{a.Name: runner}}.Validate()
}

func handleRemoteWhen(w http.ResponseWriter, r *http.Request) {
	var sample remoteWhenSample
	if err := decodeRemoteSettings(w, r, &sample); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	matches, err := remote.PreviewWhen(sample.When, sample.OS, remote.PlanInput{
		Changed: sample.Changed, Frameworks: sample.Frameworks, Linters: sample.Linters, CI: sample.CI, Env: sample.Env,
	})
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, remoteWhenResult{Matches: matches})
}

func decodeRemoteSettings(w http.ResponseWriter, r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("decode request: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request must contain one JSON object")
	}
	return nil
}

// validateRemoteSettings checks the remote section to be written to path, whose
// rules may name the runners of the layers before it. An unchanged section
// passes: a user's rule may name a runner that only some projects have.
func validateRemoteSettings(path string, draft verify.RemoteConfig) error {
	stored, err := verify.LoadSingleGavelConfig(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if reflect.DeepEqual(stored.Remote, draft) {
		return nil
	}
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

func addRemoteSettingsOpenAPI(document map[string]any) error {
	schemas := document["components"].(map[string]any)["schemas"].(map[string]any)
	paths := document["paths"].(map[string]any)
	for _, op := range []struct {
		method, path, id, summary string
		request, result           any
	}{
		{"get", "/api/settings/remote", "remoteSettings", "Get the runner form and the names that remote rules select", nil, &remoteSettings{}},
		{"post", "/api/settings/remote/runner/form", "remoteRunnerForm", "Get a runner's values in the runner form", &verify.RemoteRunner{}, nil},
		{"post", "/api/settings/remote/runner", "remoteRunner", "Check runner form values and get the runner to save", &remoteRunnerAnswers{}, &verify.RemoteRunner{}},
		{"post", "/api/settings/remote/when", "remoteWhen", "Evaluate a remote rule condition on a sample", &remoteWhenSample{}, &remoteWhenResult{}},
	} {
		result := map[string]any{"type": "object"}
		if op.result != nil {
			name, err := todoOpenAPISchema(op.result, schemas)
			if err != nil {
				return err
			}
			result = map[string]any{"$ref": "#/components/schemas/" + name}
		}
		responses := map[string]any{"200": map[string]any{"description": op.summary, "content": map[string]any{
			"application/json": map[string]any{"schema": result}}}}
		operation := map[string]any{"operationId": op.id, "summary": op.summary, "responses": responses}
		if op.request != nil {
			name, err := todoOpenAPISchema(op.request, schemas)
			if err != nil {
				return err
			}
			maps.Copy(operation, jsonRequestBody(name))
			responses["400"] = map[string]any{"description": "Invalid request"}
		}
		paths[op.path] = map[string]any{op.method: operation}
	}
	return nil
}
