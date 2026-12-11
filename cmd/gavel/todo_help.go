package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

const todoLongHelp = `Run, check, and manage TODOs — units of work an AI coding agent implements
and gavel verifies with their persisted definition-of-done fixture.

A TODO is a PostgreSQL-backed issue with a title, body, status, priority,
acceptance criteria, verification fixtures, and execution history. Todos come
from source TODO/FIXME comments ('todo sync'), explicit portable imports
('todo import'), or by hand ('todo create --title').

Every todo moves through the project's lifecycle: an ordered set of steps —
triage, plan, verify, run by default — each a captain prompt plus the CEL
predicates that decide when it applies and which status its result lands.
'todo steps' lists them; 'todo run --step' names one.

Run on its own, 'todo' lists the current workspace's open TODOs.`

const todoExamples = `  gavel todo list
  gavel todo list --all             # list every registered project
  gavel todo list --all --done      # include verified/completed items
  gavel todo list --parent <id>     # list one TODO's children
  gavel todo get <id>
  gavel todo create --title "Fix the parser" --body @issue.md
  gavel todo run --follow <id>      # run the next step here, answering approvals
  gavel todo run --follow --step plan <id>
  gavel todo steps <id>             # which steps apply to this todo now
  gavel todo check <id>             # run the issue's definition of done`

const todoRunExamples = `  gavel todo run --follow <id>                 # the next lifecycle step, in this terminal
  gavel todo run --follow --step plan <id>     # propose a reviewable plan first
  gavel todo run --follow --dry-run <id>       # print the prompt and spec only
  gavel todo run <id> <id>                     # dispatch the run step; the dashboard follows them`

// describeTodoCommands gives the generated todo commands the long help and
// examples a reader of --help needs; the entity declares only their verbs.
func describeTodoCommands(root *cobra.Command) error {
	todo, _, err := root.Find([]string{"todo"})
	if err != nil || todo == root {
		return fmt.Errorf("the todo entity was not generated into %s: %v", root.Name(), err)
	}
	run, _, err := todo.Find([]string{"run"})
	if err != nil || run == todo {
		return fmt.Errorf("the todo entity has no run command: %v", err)
	}
	todo.Short, todo.Long, todo.Example = "Automated TODO execution and fixture-backed verification", todoLongHelp, todoExamples
	run.Example = todoRunExamples
	return nil
}
