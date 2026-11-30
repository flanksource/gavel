package jsonlint

type EditorSchemaOptions struct {
	Data          []byte
	Path          string
	Override      string
	RemoteSchemas bool
	// AllowedRemoteSchemas are remote schema URLs the editor user approved
	// fetching while RemoteSchemas is off.
	AllowedRemoteSchemas []string
}
