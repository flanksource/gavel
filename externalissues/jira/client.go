package jira

import (
	"context"
	"fmt"
	"slices"

	"github.com/flanksource/commons-db/connection"
	commonsdbjira "github.com/flanksource/commons-db/jira"
	"github.com/flanksource/commons-db/types"
	httpclient "github.com/flanksource/commons/http"
	"github.com/flanksource/gavel/internal/httpx"
)

// ClientOptions selects how a Client authenticates. A set Connection is used as
// given (already hydrated) and excludes Site, Profile and Credentials; without
// one the credentials come from Credentials, the environment or twg.
type ClientOptions struct {
	Site         string
	Profile      string
	Credentials  Credentials
	Connection   *connection.JiraConnection
	HTTP         *httpclient.Client
	IgnoreFields []string
}

type Client struct {
	Site         string
	api          *commonsdbjira.Client
	ignoreFields []string
}

func NewClient(ctx context.Context, options ClientOptions) (*Client, error) {
	conn, err := resolveConnection(ctx, options)
	if err != nil {
		return nil, err
	}
	client := options.HTTP
	if client == nil {
		client = httpclient.NewClient().InsecureSkipVerify(false)
	}
	if err := httpx.Configure(ctx, "jira", client); err != nil {
		return nil, err
	}
	api, err := commonsdbjira.NewClient(ctx, conn, commonsdbjira.WithHTTPClient(client))
	if err != nil {
		return nil, err
	}
	return &Client{Site: api.Site(), api: api, ignoreFields: slices.Clone(options.IgnoreFields)}, nil
}

// CloudID is the Atlassian cloud id requests are routed by, empty when they go
// straight to the site.
func (c *Client) CloudID() string { return c.api.CloudID() }

func resolveConnection(ctx context.Context, options ClientOptions) (connection.JiraConnection, error) {
	if options.Connection != nil {
		if options.Site != "" || options.Profile != "" || options.Credentials != (Credentials{}) {
			return connection.JiraConnection{}, fmt.Errorf("jira connection cannot be combined with a site, profile or credentials")
		}
		return *options.Connection, nil
	}
	credentials, site, err := discoverCredentials(ctx, options)
	if err != nil {
		return connection.JiraConnection{}, err
	}
	if options.Credentials.CloudID != "" {
		credentials.CloudID = options.Credentials.CloudID
	}
	if site == "" && credentials.AccessToken == "" {
		return connection.JiraConnection{}, fmt.Errorf("jira site is required: use --site, JIRA_URL, ATLASSIAN_SITE or TWG_SITE")
	}
	return connectionFromCredentials(credentials, site), nil
}

func connectionFromCredentials(credentials Credentials, site string) connection.JiraConnection {
	conn := connection.JiraConnection{URL: site, CloudID: credentials.CloudID}
	if credentials.AccessToken != "" {
		conn.Bearer = types.EnvVar{ValueStatic: credentials.AccessToken}
	}
	if credentials.APIToken != "" || credentials.Username != "" {
		conn.Username = types.EnvVar{ValueStatic: credentials.Username}
		conn.Password = types.EnvVar{ValueStatic: credentials.APIToken}
	}
	return conn
}

func normalizeSite(site string) (string, error) {
	return connection.JiraConnection{URL: site}.Site()
}
