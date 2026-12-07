package verify

type ExternalIssuesConfig struct {
	Jira JiraConfig `yaml:"jira,omitempty" json:"jira,omitempty"`
}

type JiraConfig struct {
	IgnoreFields []string         `yaml:"ignoreFields,omitempty" json:"ignoreFields,omitempty" merge:"append,unique"`
	CacheScopes  []JiraCacheScope `yaml:"cacheScopes,omitempty" json:"cacheScopes,omitempty"`
}

type JiraCacheScope struct {
	Tenant     string   `yaml:"tenant" json:"tenant"`
	Connection string   `yaml:"connection" json:"connection"`
	JQL        string   `yaml:"jql" json:"jql"`
	Fields     []string `yaml:"fields,omitempty" json:"fields,omitempty"`
}
