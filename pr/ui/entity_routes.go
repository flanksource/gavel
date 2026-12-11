package ui

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	captaincli "github.com/flanksource/captain/pkg/cli"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/clicky/route"
	"github.com/flanksource/clicky/rpc"
	"github.com/flanksource/gavel/comments"
	commentapi "github.com/flanksource/gavel/comments/clicky"
	gitentity "github.com/flanksource/gavel/git/entity"
	"github.com/flanksource/gavel/internal/database"
	prentity "github.com/flanksource/gavel/pr/entity"
	"github.com/spf13/cobra"
)

// registerEntities declares every dashboard entity in clicky's process-global
// registry. It runs once: a second declaration would duplicate every generated
// command and route.
var registerEntities = sync.OnceValue(func() error {
	if err := RegisterComments(); err != nil {
		return err
	}
	if err := registerTodoEntity(); err != nil {
		return fmt.Errorf("register the todos entity: %w", err)
	}
	registerProjectEntity()
	captaincli.RegisterPromptEntity()
	prentity.Register(prentity.Deps{})
	gitentity.Register()
	return nil
})

// RegisterEntities declares the comments, comment-lint, todo, project, prompt,
// pr, worktree and branch entities. The process generates them into its one command tree
// (clicky.GenerateCLI) after calling it, and hands that tree to SetEntityRoot.
func RegisterEntities() error {
	return registerEntities()
}

var (
	entityRootMu sync.RWMutex
	entityRoot   *cobra.Command
)

// SetEntityRoot installs the process's command tree: the one root every
// registered entity was generated into, beside the CLI's plain commands. The
// dashboard's /api/v1 routes, its OpenAPI document, /api/entities and the chat's
// entity tools are all derived from it, so an operation reaches every surface or
// none. Like the entity registry it is process-wide: every Server — the local
// dashboard and each hosted organization's — serves the same tree.
func SetEntityRoot(root *cobra.Command) {
	entityRootMu.Lock()
	defer entityRootMu.Unlock()
	entityRoot = root
}

// entityCommandRoot is the tree SetEntityRoot installed.
func entityCommandRoot() (*cobra.Command, error) {
	entityRootMu.RLock()
	defer entityRootMu.RUnlock()
	if entityRoot == nil {
		return nil, fmt.Errorf("no entity command tree: call ui.SetEntityRoot with the root the entities were generated into before serving")
	}
	return entityRoot, nil
}

// IsEntityOperation reports whether op is a generated entity operation. A
// process tree also holds plain CLI commands, some of them nested under an
// entity command (RegisterSubCommandFn); only entity operations are served.
func IsEntityOperation(op *rpc.RPCOperation) bool {
	return op != nil && op.Clicky != nil && op.Clicky.Entity != ""
}

// registerEntityRoutes mounts the generated entity surface:
//
//	/api/v1/<entity>...     every entity operation and action
//	GET /api/entities       the catalog the selection toolbar renders from
//	GET /api/v1/openapi.json the generated document the chat's context picker
//	                        lists TODOs and projects from
//	/api/chat, /api/chat/   the assistant, whose tools are the same operations
//
// The generated document is served beside /api/openapi.json rather than merged
// into it: that hand-built document describes the /api/projects CRUD routes, and
// one document carrying two project surfaces would leave every client to guess
// which one it meant.
func (s *Server) registerEntityRoutes(router *route.Router) {
	root, err := entityCommandRoot()
	if err != nil {
		// A missing tree means the dashboard would silently serve a toolbar and
		// an assistant with no operations behind them.
		panic("ui: " + err.Error())
	}
	server := rpc.NewSwaggerServer(&rpc.ServeConfig{
		Title:      "gavel",
		SkipHealth: true,
		Executor:   &rpc.ExecutorConfig{Enabled: true, PathPrefix: "/api/v1"},
		Include:    IsEntityOperation,
	}, root, nil)
	server.RegisterExecutionRoutes(router)
	resolve := func(ctx context.Context) (*comments.Service, error) { return OpenComments(withEntityServer(ctx, s)) }
	router.Raw("GET /api/v1/comments/events", commentapi.Stream(resolve), route.Meta{Entity: "comments", Verb: "events", ReadOnly: true})
	router.Raw("POST /api/v1/comments/batch", commentapi.Batch(resolve), route.Meta{Entity: "comments", Verb: "batch"})
	commentapi.RegisterDeliveryRoutes(router, resolve)
	commentapi.RegisterProposalRoutes(router, resolve)
	commentapi.RegisterReadRoutes(router, resolve)
	router.Raw("POST /api/v1/comments/{id}/attachments", commentapi.Attachments(resolve), route.Meta{Entity: "comments", Verb: "attach", IDParam: "id"})
	router.Raw("GET /api/v1/comments/{id}/attachments/{attachment}", commentapi.Attachments(resolve), route.Meta{Entity: "comments", Verb: "download", IDParam: "id", ReadOnly: true})
	router.MountGenerated("GET /api/entities", http.HandlerFunc(server.HandleEntities))
	router.MountGenerated("GET /api/v1/openapi.json", commentapi.OpenAPI(http.HandlerFunc(server.HandleOpenAPIJSON), "/api/v1"))
	chat := &lazyChatHandler{root: root, catalog: s.toolCatalog, workDir: s.todoWorkDir()}
	router.MountGenerated("/api/chat", chat)
	router.MountGenerated("/api/chat/", chat)
}

// lazyChatHandler opens the chat service on its first request rather than when
// the mux is built: `gavel serve` opens the process database (with migrations)
// after the handler exists, and opening it here first would pin it unmigrated.
// A failed open is not cached, so chat recovers once the database is reachable.
type lazyChatHandler struct {
	root    *cobra.Command
	catalog ToolCatalog
	workDir string
	mu      sync.Mutex
	handler http.Handler
}

func (h *lazyChatHandler) ServeHTTP(w http.ResponseWriter, request *http.Request) {
	handler, err := h.resolve(request.Context())
	if err != nil {
		http.Error(w, fmt.Sprintf("Gavel chat requires the TODO database: %v", err), http.StatusServiceUnavailable)
		return
	}
	handler.ServeHTTP(w, request)
}

func (h *lazyChatHandler) resolve(ctx context.Context) (http.Handler, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.handler != nil {
		return h.handler, nil
	}
	pool, err := database.Require(ctx, "Gavel chat")
	if err != nil {
		return nil, err
	}
	db, err := captaindb.Use(pool)
	if err != nil {
		return nil, fmt.Errorf("open the chat database: %w", err)
	}
	chat, err := newGavelChatServer(h.root, h.catalog, h.workDir, db)
	if err != nil {
		return nil, err
	}
	h.handler = chat.Handler()
	return h.handler, nil
}
