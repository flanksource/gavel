package verify

// oidcSchema documents a commons-db OIDCSource: an access token given in
// exchange for the identity a workload already has.
func oidcSchema() map[string]any {
	scopes := func(desc string) map[string]any { return arrayOf(desc, map[string]any{"type": "string"}) }
	return object("An access token given in exchange for the identity this workload already has. Set exactly one of exchange, gcp and azure.",
		map[string]any{
			"identity": oidcIdentitySchema(),
			"exchange": object("Any provider that has OAuth 2.0 token exchange (RFC 8693). Set exactly one of issuer and tokenURL.", map[string]any{
				"issuer":   stringProp("Issuer whose configuration says where it gives tokens."),
				"tokenURL": stringProp("Endpoint that gives tokens."),
				"audience": stringProp("Audience of the access token."),
				"scopes":   scopes("Scopes of the access token."),
				"clientID": stringProp("Client to ask as."),
				"clientSecretRef": object("Secret that proves the client, for a provider that wants more than the token.", map[string]any{
					"name": stringProp("Name of the secret."),
					"key":  stringProp("Key within it."),
				}),
			}),
			"gcp": object("A Google access token.", map[string]any{
				"provider":       stringProp("projects/<number>/locations/global/workloadIdentityPools/<pool>/providers/<provider>. Only the gcp identity can go without."),
				"serviceAccount": stringProp("Email of the service account to act as."),
				"scopes":         scopes("Scopes of the access token; https://www.googleapis.com/auth/cloud-platform when there are none."),
			}),
			"azure": object("A Microsoft Entra access token.", map[string]any{
				"tenantID":  stringProp("Tenant of the application with the federated credential. Only the azure identity can go without."),
				"clientID":  stringProp("Client ID of that application."),
				"scope":     stringProp("Scope of the access token, e.g. https://vault.azure.net/.default."),
				"authority": stringProp("Authority of a sovereign cloud."),
			}),
		})
}

func oidcIdentitySchema() map[string]any {
	return object("Who the token to exchange is about. Set exactly one kind of identity.", map[string]any{
		"audience": stringProp("Audience of the token to exchange. gcp and azure have a default, and a token file has its own."),
		"serviceAccount": object("A Kubernetes service account. Set exactly one of name and tokenFile.", map[string]any{
			"name":      stringProp("Service account in gavel's namespace."),
			"tokenFile": stringProp("Projected token of this pod."),
		}),
		"eksPodIdentity": object("The AWS role that EKS Pod Identity gives this pod.", map[string]any{
			"region": stringProp("AWS region; AWS_REGION when empty."),
		}),
		"ec2Instance": object("The AWS role of this instance.", map[string]any{
			"region": stringProp("AWS region; AWS_REGION when empty, or else that of the instance."),
		}),
		"spiffe": object("A workload that has a JWT-SVID, read from a file or else from the Workload API.", map[string]any{
			"tokenFile": stringProp("File that holds the JWT-SVID."),
			"socket":    stringProp("Socket of the Workload API; SPIFFE_ENDPOINT_SOCKET when empty."),
			"id":        stringProp("Which of the workload's SPIFFE IDs to use; its default one when empty."),
		}),
		"gcp": object("The service account of this GKE pod or virtual machine.", map[string]any{}),
		"azure": object("The workload identity of this AKS pod, or else its managed identity.", map[string]any{
			"clientID": stringProp("Client ID; AZURE_CLIENT_ID when empty."),
		}),
	})
}
