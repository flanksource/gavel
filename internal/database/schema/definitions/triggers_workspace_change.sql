CREATE TRIGGER gavel_workspace_change
AFTER INSERT OR UPDATE OR DELETE ON public.todo_issues
FOR EACH ROW EXECUTE FUNCTION public.gavel_notify_workspace_change();

CREATE TRIGGER gavel_workspace_change
AFTER INSERT OR UPDATE OR DELETE ON public.todo_issue_events
FOR EACH ROW EXECUTE FUNCTION public.gavel_notify_workspace_change();

CREATE TRIGGER gavel_workspace_change
AFTER INSERT OR UPDATE OR DELETE ON public.todo_issue_aliases
FOR EACH ROW EXECUTE FUNCTION public.gavel_notify_workspace_change();

CREATE TRIGGER gavel_workspace_change
AFTER INSERT OR UPDATE OR DELETE ON public.todo_issue_prompt_runs
FOR EACH ROW EXECUTE FUNCTION public.gavel_notify_workspace_change();

CREATE TRIGGER gavel_workspace_change
AFTER INSERT OR UPDATE OR DELETE ON public.todo_issue_plans
FOR EACH ROW EXECUTE FUNCTION public.gavel_notify_workspace_change();

CREATE TRIGGER gavel_workspace_change
AFTER INSERT OR UPDATE OR DELETE ON public.todo_run_landings
FOR EACH ROW EXECUTE FUNCTION public.gavel_notify_workspace_change();

CREATE TRIGGER gavel_workspace_change
AFTER INSERT OR UPDATE OR DELETE ON public.todo_labels
FOR EACH ROW EXECUTE FUNCTION public.gavel_notify_workspace_change();

CREATE TRIGGER gavel_workspace_change
AFTER INSERT OR UPDATE OR DELETE ON public.todo_workspaces
FOR EACH ROW EXECUTE FUNCTION public.gavel_notify_workspace_change();

CREATE TRIGGER gavel_workspace_change
AFTER INSERT OR UPDATE OR DELETE ON public.repos
FOR EACH ROW EXECUTE FUNCTION public.gavel_notify_workspace_change();

CREATE TRIGGER gavel_workspace_change
AFTER INSERT OR UPDATE OR DELETE ON public.projects
FOR EACH ROW EXECUTE FUNCTION public.gavel_notify_workspace_change();
