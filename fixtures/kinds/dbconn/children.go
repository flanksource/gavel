package dbconn

import (
	"fmt"
	"net/url"

	"github.com/flanksource/commons-db/connection"
	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/models"
)

// sqlTypes are the connection types whose children are their SQL target.
var sqlTypes = map[string]bool{
	models.ConnectionTypeSQLServer: true, models.ConnectionTypePostgres: true,
	models.ConnectionTypeMySQL: true, models.ConnectionTypeClickHouse: true,
}

// Children are a resolved connection's non-secret fields, for a fixture to read
// beside the connection itself: name, type and the reference it resolved as,
// then by type an AWS account, region, profile and role; a Kubernetes context,
// kubeconfig and namespace; a SQL host, port and database; and any other
// connection's URL without its credentials. Passwords, keys, tokens and user
// names are never children.
func Children(resolved *Resolved) (map[string]any, error) {
	c := resolved.Connection
	if c == nil {
		return nil, fmt.Errorf("connection %s resolved to nothing", resolved.Ref)
	}
	children := map[string]any{"name": c.Name, "type": c.Type, "ref": resolved.Ref}
	set := func(name, value string) {
		if value != "" {
			children[name] = value
		}
	}
	switch {
	case c.Type == models.ConnectionTypeAWS:
		for _, key := range []string{"account", "region", "profile", "assumeRole"} {
			set(key, c.Properties[key])
		}
		set("endpoint", publicURL(c.URL))
	case c.Type == models.ConnectionTypeKubernetes:
		set("context", c.Properties[dbcontext.KubeContextProperty])
		set("kubeconfig", c.Properties[dbcontext.KubeconfigProperty])
		set("namespace", c.Properties[dbcontext.KubeNamespaceProperty])
	case sqlTypes[c.Type]:
		var sql connection.SQLConnection
		if err := sql.FromModel(*c); err != nil {
			return nil, fmt.Errorf("connection %s: %w", resolved.Ref, err)
		}
		target, err := sql.Target()
		if err != nil {
			return nil, fmt.Errorf("connection %s: %w", resolved.Ref, err)
		}
		set("host", target.Host)
		set("port", target.Port)
		set("database", target.Database)
	default:
		set("url", publicURL(c.URL))
	}
	return children, nil
}

// publicURL is raw without user information or query parameters, which can
// carry credentials; a value that is not a URL is dropped.
func publicURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return ""
	}
	parsed.User, parsed.RawQuery, parsed.Fragment = nil, "", ""
	return parsed.String()
}
