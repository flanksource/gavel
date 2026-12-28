package commands

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/formatters/excel"
	"github.com/flanksource/gavel/externalissues/jira"
	"github.com/spf13/cobra"
)

type externalIssueRef struct {
	IDs []string `args:"true" required:"true"`
}

func (o externalIssueRef) one() (string, error) {
	if len(o.IDs) != 1 || strings.TrimSpace(o.IDs[0]) == "" {
		return "", fmt.Errorf("exactly one Jira issue key or attachment ID is required")
	}
	return o.IDs[0], nil
}

type externalIssueList struct {
	JQL    string `flag:"jql" required:"true" help:"Jira JQL query"`
	Limit  int    `flag:"limit" help:"Maximum number of issues"`
	After  string `flag:"after" help:"Pagination cursor"`
	Fields string `flag:"fields" help:"Comma-separated Jira fields to include"`
}

type externalIssueGet struct {
	externalIssueRef
	Full    bool   `flag:"full" default:"true" help:"Render the complete description, attachments and comments"`
	TTL     string `flag:"ttl" default:"24h" help:"Reuse synced issues for this duration; zero always syncs"`
	SyncDir string `flag:"sync-dir" help:"Cache base directory containing domain/project-code folders"`
}

type externalIssueSync struct {
	Since       string   `flag:"since" help:"Sync issues updated since a duration (7d), ISO date, or RFC3339 timestamp"`
	Statuses    []string `flag:"status" split:"false" help:"Status name patterns, with commons wildcards and ! exclusions"`
	Filters     []string `flag:"filter" split:"false" help:"Repeatable FIELD=PATTERNS issue filters; field ID or display name"`
	IDs         []string `args:"true" clicky:"cli-file-read" help:"Project keys, issue keys/IDs, APP-10..APP-50 ranges, or @issues.xlsx:[Sheet!]Column / @issues.csv:Column"`
	From        string   `flag:"from" help:"Resync a saved Markdown file in place using its frontmatter"`
	Force       bool     `flag:"force" help:"Refresh downloads and extraction without reusing cached artifacts"`
	SyncDir     string   `flag:"sync-dir" help:"Cache base directory (default XDG_CACHE_HOME/.gavel/jira)"`
	Attachments *bool    `flag:"attachments" help:"Download attachments and link to local files"`
	Extract     *bool    `flag:"extract" help:"Download attachments and include PDF/DOCX Markdown with images in attachments/cas (requires uvx)"`
}

type externalIssueCreate struct {
	Project string `flag:"project" required:"true" help:"Project key"`
	Type    string `flag:"type" required:"true" help:"Issue type name, such as Bug or Task"`
	Summary string `flag:"summary" required:"true" help:"Issue title"`
	externalIssueFields
}

type externalIssueUpdate struct {
	externalIssueRef
	Summary string `flag:"summary" help:"Issue title"`
	externalIssueFields
}

func (o externalIssueUpdate) issueFields() jira.IssueFields {
	fields := o.externalIssueFields.issueFields()
	fields.Summary = o.Summary
	return fields
}

func (o externalIssueCreate) issueFields() jira.IssueFields {
	fields := o.externalIssueFields.issueFields()
	fields.Project, fields.Type, fields.Summary = o.Project, o.Type, o.Summary
	return fields
}

func (o externalIssueFields) issueFields() jira.IssueFields {
	return jira.IssueFields{Description: o.Description, Priority: o.Priority, Labels: o.Labels, Components: o.Components, Parent: o.Parent, Fields: o.Fields}
}

type externalIssueFields struct {
	Description string   `flag:"description" clicky:"cli-file-read" help:"Description in Markdown; @file reads it from a file"`
	Priority    string   `flag:"priority" help:"Priority name"`
	Labels      []string `flag:"label" help:"Labels"`
	Components  []string `flag:"component" help:"Component names"`
	Parent      string   `flag:"parent" help:"Parent issue key"`
	Fields      []string `flag:"field" split:"false" help:"Repeatable ID=VALUE for other fields; a VALUE starting with { or [ is sent as JSON, and a rich-text field's VALUE is Markdown"`
}

type externalCommentCreate struct {
	externalIssueRef
	Body string `flag:"body" required:"true" help:"Comment in Markdown"`
}

type externalAttachmentUpload struct {
	externalIssueRef
	Files []string `flag:"file" required:"true" help:"File paths to upload"`
}

type externalAttachmentDelete struct {
	externalIssueRef
	Yes bool `flag:"yes" help:"Confirm permanent deletion"`
}

type externalAttachmentDownload struct {
	externalIssueRef
	Output string `flag:"output" required:"true" help:"Destination file path"`
}

func Register(rootCmd *cobra.Command) {
	excel.Use()
	root := &cobra.Command{Use: "external-issues", Short: "Work with issues in external systems"}
	provider := &cobra.Command{Use: "jira", Short: "Work with Jira through its REST API"}
	root.AddCommand(provider)
	rootCmd.AddCommand(root)
	flags := &jiraCommandOptions{}
	provider.PersistentFlags().StringVar(&flags.site, "site", "", "Jira site URL or Atlassian site prefix")
	provider.PersistentFlags().StringVar(&flags.profile, "profile", "", "TWG credential profile")
	provider.PersistentFlags().BoolVar(&flags.noCache, "no-cache", false, "Rebuild the Jira field metadata cache")
	flags.registerSync(provider)
	flags.registerReads(provider)
	flags.registerWrites(provider)
	flags.registerComments(provider)
	flags.registerAttachments(provider)
}

type jiraCommandOptions struct {
	site    string
	profile string
	noCache bool
}

func (flags *jiraCommandOptions) client(ctx context.Context) (*jira.Client, error) {
	return newJiraClient(ctx, jira.ClientOptions{Site: flags.site, Profile: flags.profile})
}

func jiraCatalogStore() jira.CatalogStore {
	return jira.CatalogStore{Dir: os.Getenv("GAVEL_JIRA_CACHE_DIR")}
}

func (flags *jiraCommandOptions) registerSync(provider *cobra.Command) {
	syncCmd := clicky.AddNamedCommandWithContext("sync", provider, externalIssueSync{}, func(ctx context.Context, opts externalIssueSync) (jira.SyncResults, error) {
		options := jira.SyncOptions{Keys: opts.IDs, Dir: opts.SyncDir, From: opts.From, Force: opts.Force, NoCache: flags.noCache, Store: jiraCatalogStore(), Since: opts.Since, Statuses: opts.Statuses, Filters: opts.Filters}
		resolved, selectedSite, err := jira.ResolveSyncFile(options, flags.site)
		if err != nil {
			return nil, err
		}
		options = resolved
		if opts.Attachments != nil {
			options.Attachments = *opts.Attachments
		}
		if opts.Extract != nil {
			options.Extract = *opts.Extract
		}
		if options.Extract && opts.Attachments != nil && !*opts.Attachments {
			return nil, fmt.Errorf("extraction requires attachments; disable extraction as well")
		}
		if err := options.Validate(); err != nil {
			return nil, err
		}
		c, err := newJiraClient(ctx, jira.ClientOptions{Site: selectedSite, Profile: flags.profile, Credentials: jira.Credentials{CloudID: options.CloudID}})
		if err != nil {
			return nil, err
		}
		return c.Sync(ctx, options)
	})
	syncCmd.Use = "sync [project|id|APP-10..APP-50...]"
	syncCmd.Short = "Sync Jira issues to local Markdown files"
	syncCmd.Long = "Sync Jira issues to local Markdown files. Combine project keys, issue keys or IDs, and inclusive same-project ranges (APP-10..APP-50). --since selects updated issues; --status and --filter FIELD=PATTERNS select issues using commons matching. Read issue keys or IDs from an Excel column with @file.xlsx:Column, @file.xlsx:Sheet!Column, or @file.xlsx:#2!Column. Column is the header text, and worksheet positions start at one. Quote the entire argument when it contains spaces or !. Empty cells are skipped."
	syncCmd.Example = `  # Combine projects and inclusive issue ranges with selection filters
  gavel external-issues jira sync APP OPS APP-10..APP-50 --since 7d --status '!Done,!Closed' --filter 'Priority=High*,Critical'

  # Read the Issue Key column from the first worksheet
  gavel external-issues jira sync '@issues.xlsx:Issue Key'

  # Select a named worksheet or the second worksheet
  gavel external-issues jira sync '@issues.xlsx:Sprint Backlog!Issue Key'
  gavel external-issues jira sync '@issues.xlsx:#2!Issue Key'

  # Use a workbook path with spaces and download attachments
  gavel external-issues jira sync '@./exports/Sprint issues.xlsx:Issue Key' --attachments

  # Extract PDF/DOCX attachments into Markdown under a custom directory
  gavel external-issues jira sync '@issues.xlsx:Sprint Backlog!Issue Key' --extract --sync-dir ./issues

  # Combine an Excel column with another workbook and an explicit issue key
  gavel external-issues jira sync '@issues.xlsx:Issue Key' '@follow-up.xlsx:Issue Key' EXAMPLE-99

  # Read a CSV column instead
  gavel external-issues jira sync '@issues.csv:Issue Key'`
}

func (flags *jiraCommandOptions) registerReads(provider *cobra.Command) {
	clicky.AddNamedCommandWithContext("get", provider, externalIssueGet{}, func(ctx context.Context, opts externalIssueGet) (jira.Issue, error) {
		id, err := opts.one()
		if err != nil {
			return jira.Issue{}, err
		}
		ttl, err := time.ParseDuration(opts.TTL)
		if err != nil {
			return jira.Issue{}, fmt.Errorf("invalid --ttl %q: %w", opts.TTL, err)
		}
		options, err := jiraClientOptions(ctx, jira.ClientOptions{Site: flags.site, Profile: flags.profile})
		if err != nil {
			return jira.Issue{}, err
		}
		return jira.Read(ctx, jira.ReadOptions{Key: id, Full: opts.Full, TTL: ttl, Dir: opts.SyncDir, NoCache: flags.noCache, Store: jiraCatalogStore(), Client: options})
	})
	clicky.AddNamedCommandWithContext("list", provider, externalIssueList{}, func(ctx context.Context, opts externalIssueList) ([]jira.Issue, error) {
		c, err := flags.client(ctx)
		if err != nil {
			return nil, err
		}
		var fields []string
		if opts.Fields != "" {
			fields = strings.Split(opts.Fields, ",")
		}
		return c.List(ctx, jira.SearchOptions{JQL: opts.JQL, Limit: opts.Limit, After: opts.After, Fields: fields, NoCache: flags.noCache, Store: jiraCatalogStore()})
	})
}

func (flags *jiraCommandOptions) registerWrites(provider *cobra.Command) {
	// withCatalog checks fields before any request, then gives them the field
	// catalog when --field needs it to recognise rich-text fields.
	withCatalog := func(ctx context.Context, fields jira.IssueFields, check func(jira.IssueFields) (map[string]any, error)) (*jira.Client, jira.IssueFields, error) {
		if _, err := check(fields); err != nil {
			return nil, fields, err
		}
		c, err := flags.client(ctx)
		if err != nil || len(fields.Fields) == 0 {
			return c, fields, err
		}
		fields.Catalog, err = c.Catalog(ctx, jira.CatalogOptions{NoCache: flags.noCache, Store: jiraCatalogStore()})
		return c, fields, err
	}
	createCmd := clicky.AddNamedCommandWithContext("create", provider, externalIssueCreate{}, func(ctx context.Context, opts externalIssueCreate) (jira.CreatedIssue, error) {
		c, fields, err := withCatalog(ctx, opts.issueFields(), jira.IssueFields.CreateFields)
		if err != nil {
			return jira.CreatedIssue{}, err
		}
		return c.CreateIssue(ctx, fields)
	})
	updateCmd := clicky.AddNamedCommandWithContext("update", provider, externalIssueUpdate{}, func(ctx context.Context, opts externalIssueUpdate) (jira.CreatedIssue, error) {
		key, err := opts.one()
		if err != nil {
			return jira.CreatedIssue{}, err
		}
		c, fields, err := withCatalog(ctx, opts.issueFields(), jira.IssueFields.UpdateFields)
		if err != nil {
			return jira.CreatedIssue{}, err
		}
		return c.UpdateIssue(ctx, key, fields)
	})
	updateCmd.Use = "update KEY"
	updateCmd.Short = "Update the given fields of an issue"
	updateCmd.Example = `  # Replace an issue's description from a Markdown file
  gavel external-issues jira update EXAMPLE-9 --description @defect.md`
	createCmd.Short = "Create an issue"
	createCmd.Example = `  # Create a bug with a Markdown description read from a file
  gavel external-issues jira create --project EXAMPLE --type Bug --summary "Undo appends a stack trace" --description @defect.md --priority High

  # Set a select custom field by ID
  gavel external-issues jira create --project EXAMPLE --type Task --summary "Follow up" --field 'customfield_10010={"value":"Yes"}'`
}

func (flags *jiraCommandOptions) registerComments(provider *cobra.Command) {
	comments := &cobra.Command{Use: "comment", Short: "Read or create issue comments"}
	provider.AddCommand(comments)
	clicky.AddNamedCommandWithContext("list", comments, externalIssueRef{}, func(ctx context.Context, opts externalIssueRef) (jira.Comments, error) {
		id, err := opts.one()
		if err != nil {
			return nil, err
		}
		c, err := flags.client(ctx)
		if err != nil {
			return nil, err
		}
		return c.Comments(ctx, id)
	})
	clicky.AddNamedCommandWithContext("create", comments, externalCommentCreate{}, func(ctx context.Context, opts externalCommentCreate) (any, error) {
		id, err := opts.one()
		if err != nil {
			return nil, err
		}
		c, err := flags.client(ctx)
		if err != nil {
			return nil, err
		}
		return c.CreateComment(ctx, jira.CommentOptions{Key: id, Body: opts.Body})
	})
}

func (flags *jiraCommandOptions) registerAttachments(provider *cobra.Command) {
	attachments := &cobra.Command{Use: "attachment", Short: "Manage issue attachments"}
	provider.AddCommand(attachments)
	clicky.AddNamedCommandWithContext("list", attachments, externalIssueRef{}, func(ctx context.Context, opts externalIssueRef) ([]jira.Attachment, error) {
		id, err := opts.one()
		if err != nil {
			return nil, err
		}
		c, err := flags.client(ctx)
		if err != nil {
			return nil, err
		}
		return c.Attachments(ctx, id)
	})
	clicky.AddNamedCommandWithContext("upload", attachments, externalAttachmentUpload{}, func(ctx context.Context, opts externalAttachmentUpload) ([]jira.Attachment, error) {
		id, err := opts.one()
		if err != nil {
			return nil, err
		}
		c, err := flags.client(ctx)
		if err != nil {
			return nil, err
		}
		return c.UploadAttachments(ctx, jira.UploadOptions{Key: id, Files: opts.Files})
	})
	clicky.AddNamedCommandWithContext("delete", attachments, externalAttachmentDelete{}, func(ctx context.Context, opts externalAttachmentDelete) (any, error) {
		id, err := opts.one()
		if err != nil {
			return nil, err
		}
		if !opts.Yes {
			return nil, fmt.Errorf("attachment deletion is permanent; pass --yes to confirm")
		}
		c, err := flags.client(ctx)
		if err != nil {
			return nil, err
		}
		return nil, c.DeleteAttachment(ctx, id)
	})
	clicky.AddNamedCommandWithContext("download", attachments, externalAttachmentDownload{}, func(ctx context.Context, opts externalAttachmentDownload) (any, error) {
		id, err := opts.one()
		if err != nil {
			return nil, err
		}
		c, err := flags.client(ctx)
		if err != nil {
			return nil, err
		}
		_, err = c.DownloadAttachment(ctx, jira.DownloadOptions{ID: id, Output: opts.Output})
		return nil, err
	})
}
