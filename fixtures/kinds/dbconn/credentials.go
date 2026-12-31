package dbconn

import (
	"slices"
	"strings"

	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/models"
)

// credentialProperties are the connection properties that hold a credential.
var credentialProperties = []string{"password", "bearer", "token", "clientsecret", "key", "secret", "sessiontoken", "secretkey", "apikey", "privatekey"}

// webhookTypes are the connections whose URL lets whoever has it post.
var webhookTypes = []string{models.ConnectionTypeDiscord, models.ConnectionTypeSlackWebhook, models.ConnectionTypeTeams, models.ConnectionTypeWebhook, models.ConnectionTypeGenericWebhook}

// Credentials are the values of a hydrated connection that let their holder in:
// never its address or its user.
func Credentials(connection *models.Connection) []string {
	credentials := []string{connection.Password, connection.Certificate}
	for _, secret := range connection.Secrets {
		credentials = append(credentials, secret.ValueStatic)
	}
	for name, value := range connection.Properties {
		name = strings.NewReplacer("_", "", "-", "").Replace(strings.ToLower(name))
		if slices.Contains(credentialProperties, name) {
			credentials = append(credentials, value)
		}
	}
	if headers, err := dbcontext.ConnectionHeaders(connection); err == nil {
		for _, header := range headers {
			credentials = append(credentials, header.ValueStatic)
		}
	}
	if slices.Contains(webhookTypes, connection.Type) || strings.Contains(connection.URL, "@") {
		credentials = append(credentials, connection.URL)
	}
	return credentials
}
