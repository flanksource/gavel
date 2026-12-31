package client

// The names the API lists its entities by.

func (b Builder) GetID() string   { return b.Capacity.Org }
func (b Builder) GetName() string { return b.Capacity.Org }

func (w Workspace) GetID() string   { return w.ID }
func (w Workspace) GetName() string { return w.Repo }

func (j Job) GetID() string   { return j.ID }
func (j Job) GetName() string { return j.Command }

func (a Artifact) GetID() string   { return a.ID }
func (a Artifact) GetName() string { return a.Name }
