package events

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"
	"path/filepath"
	"time"

	"github.com/flanksource/commons-db/dbtest"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

var _ = Describe("pgnotify", Label("integration"), func() {
	open := func(runs *recorder, connection map[string]any) (*Listener, error) {
		config, err := json.Marshal(map[string]any{"connection": connection, "channel": "order_events"})
		Expect(err).NotTo(HaveOccurred())
		dir := GinkgoT().TempDir()
		return Open(context.Background(), Options{File: filepath.Join(dir, "e.fixture.yaml"), WorkDir: dir, Run: runs.run, On: fixtures.Triggers{
			Sources: []fixtures.EventSource{{ID: "orders", Kind: "pgnotify", If: "json.total > 10", Config: config}},
			Batch:   fixtures.BatchPolicy{MaxEvents: 1}, MaxPending: 100}})
	}

	It("runs for each notification, also after its connection dropped", func(ctx SpecContext) {
		dsn := dbtest.ForGinkgo(dbtest.Options{Name: "gavel_pgnotify"}).DSN()
		db, err := sql.Open("pgx", dsn)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(db.Close)

		address, err := url.Parse(dsn)
		Expect(err).NotTo(HaveOccurred())
		password, _ := address.User.Password()
		username := address.User.Username()
		address.User = nil
		runs := &recorder{}
		listener, err := open(runs, map[string]any{"type": "postgres", "url": address.String(), "username": username, "password": password})
		Expect(err).NotTo(HaveOccurred())
		serving, cancel := context.WithCancel(ctx)
		done := make(chan error, 1)
		go func() { done <- listener.Serve(serving) }()
		DeferCleanup(func() {
			cancel()
			Eventually(done).WithTimeout(10 * time.Second).Should(Receive(BeNil()))
			Expect(listener.Close()).To(Succeed())
		})

		listening := func() []int {
			var pids []int
			rows, err := db.QueryContext(ctx, `SELECT pid FROM pg_stat_activity WHERE datname = current_database() AND query = 'LISTEN order_events'`)
			Expect(err).NotTo(HaveOccurred())
			defer func() { _ = rows.Close() }()
			for rows.Next() {
				var pid int
				Expect(rows.Scan(&pid)).To(Succeed())
				pids = append(pids, pid)
			}
			Expect(rows.Err()).NotTo(HaveOccurred())
			return pids
		}
		notify := func(payload string) {
			_, err := db.ExecContext(ctx, `SELECT pg_notify('order_events', $1)`, payload)
			Expect(err).NotTo(HaveOccurred())
		}
		Eventually(listening).WithTimeout(20 * time.Second).Should(HaveLen(1))
		notify(`{"total":50}`)
		notify(`{"total":5}`)
		Eventually(runs.contents).WithTimeout(20 * time.Second).Should(Equal([][]string{{`{"total":50}`}}))

		dropped := listening()[0]
		_, err = db.ExecContext(ctx, `SELECT pg_terminate_backend($1)`, dropped)
		Expect(err).NotTo(HaveOccurred())
		Eventually(listening).WithTimeout(20 * time.Second).Should(And(HaveLen(1), Not(ContainElement(dropped))))
		notify(`{"total":70}`)
		Eventually(runs.contents).WithTimeout(20 * time.Second).Should(Equal([][]string{{`{"total":50}`}, {`{"total":70}`}}))
	}, SpecTimeout(2*time.Minute))

	It("refuses a connection that is not Postgres", func() {
		_, err := open(&recorder{}, map[string]any{"type": "http", "url": "https://example.com"})
		Expect(err).To(MatchError(ContainSubstring("not postgres")))
	})
})
