package testui_test

import (
	"errors"
	"net/http"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	testui "github.com/flanksource/gavel/testrunner/ui"
)

var _ = Describe("form history", func() {
	const query = testui.FormHistoryPath + "?file=/work/purge.fixture.yaml&step=params"

	It("serves the host's earlier answers to the form asked for", func() {
		srv := testui.NewServer()
		var asked testui.FormHistoryRequest
		srv.SetFormHistory(func(req testui.FormHistoryRequest) ([]testui.FormAnswers, error) {
			asked = req
			return []testui.FormAnswers{{RunID: "run-1", Started: time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC), Values: map[string]any{"db": "lab"}}}, nil
		})

		response := get(srv.Handler(), query)

		Expect(response.Code).To(Equal(http.StatusOK))
		Expect(response.Body.String()).To(MatchJSON(`[{"runId":"run-1","started":"2026-12-01T08:00:00Z","values":{"db":"lab"}}]`))
		Expect(asked).To(Equal(testui.FormHistoryRequest{File: "/work/purge.fixture.yaml", Step: "params"}))
	})

	It("is empty without a history, refuses an unnamed form and reports a failed read", func() {
		srv := testui.NewServer()
		Expect(get(srv.Handler(), query).Body.String()).To(MatchJSON(`[]`))
		Expect(get(srv.Handler(), testui.FormHistoryPath+"?step=params").Code).To(Equal(http.StatusBadRequest))

		srv.SetFormHistory(func(testui.FormHistoryRequest) ([]testui.FormAnswers, error) {
			return nil, errors.New("corrupt snapshot")
		})
		failed := get(srv.Handler(), query)
		Expect(failed.Code).To(Equal(http.StatusInternalServerError))
		Expect(failed.Body.String()).To(ContainSubstring("corrupt snapshot"))
	})

	It("is not readable on a read-only run", func() {
		srv := testui.NewServer()
		srv.SetReadOnly()
		Expect(get(srv.Handler(), query).Code).To(Equal(http.StatusNotFound))
	})
})
