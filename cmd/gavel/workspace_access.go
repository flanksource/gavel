package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/flanksource/gavel/serve/workspaceauth"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

func init() {
	access := &cobra.Command{Use: "workspace-access", Short: "Manage hosted workspace SSH access as an organization admin"}
	var req workspaceauth.Issue
	var key string
	var ttl time.Duration
	grant := &cobra.Command{Use: "grant <repo-id> <user-id>", Args: cobra.ExactArgs(2), Short: "Grant a registered key access or issue a workspace token", RunE: func(cmd *cobra.Command, args []string) error {
		var err error
		if req.RepoID, err = uuid.Parse(args[0]); err != nil {
			return err
		}
		if req.UserID, err = uuid.Parse(args[1]); err != nil {
			return err
		}
		if ttl <= 0 {
			return errors.New("positive --ttl required")
		}
		req.ExpiresAt = time.Now().Add(ttl)
		if key != "" {
			id, err := uuid.Parse(key)
			if err != nil {
				return err
			}
			req.KeyID = &id
		}
		server, err := openGavelServer(cmd.Context())
		if err != nil {
			return err
		}
		var response map[string]string
		if err := server.call(cmd.Context(), "POST", "/api/workspace/access", req, &response); err != nil {
			return err
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(response)
	}}
	grant.Flags().StringVar(&req.Workspace, "workspace", "", "Limit the credential to this workspace name")
	grant.Flags().StringVar(&key, "key", "", "Registered SSH key UUID. Omit to issue a one-time-displayed token")
	grant.Flags().DurationVar(&ttl, "ttl", time.Hour, "Credential lifetime")
	grant.Flags().BoolVar(&req.Policy.Create, "create", false, "Allow creating a workspace")
	grant.Flags().BoolVar(&req.Policy.Remove, "remove", false, "Allow removing a workspace")
	grant.Flags().BoolVar(&req.Policy.Shell, "shell", false, "Allow interactive shells with full guest access")
	grant.Flags().BoolVar(&req.Policy.Worker, "worker", false, "Allow fixture and test code execution with file sync")
	grant.Flags().BoolVar(&req.Policy.Sticky, "sticky", false, "Allow a worker to retain its actor and caches")
	grant.Flags().IntSliceVar(&req.Policy.Ports, "port", nil, "Allow a worker loopback port")
	grant.Flags().BoolVar(&req.Policy.Exec, "exec", false, "Allow arbitrary commands in the guest")
	grant.Flags().StringArrayVar(&req.Policy.Commands, "command", nil, "Allow an exact command (pwd, id, uname -m)")
	access.AddCommand(grant, &cobra.Command{Use: "revoke <id>", Args: cobra.ExactArgs(1), Short: "Revoke a workspace grant", RunE: func(cmd *cobra.Command, args []string) error {
		id, err := uuid.Parse(args[0])
		if err != nil {
			return err
		}
		server, err := openGavelServer(cmd.Context())
		if err != nil {
			return err
		}
		if err := server.call(cmd.Context(), "DELETE", "/api/workspace/access?id="+id.String(), nil, nil); err != nil {
			return fmt.Errorf("revoke workspace access: %w", err)
		}
		return nil
	}})
	rootCmd.AddCommand(access)
}
