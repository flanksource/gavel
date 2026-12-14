### command: Verify the rebased PR branch

```yaml
exitCode: 0
cwd: "{{.GIT_ROOT_DIR}}"
```

```bash
set -eu
base='refs/remotes/origin/BASE_BRANCH'
test ! -d "$(git rev-parse --git-path rebase-merge)"
test ! -d "$(git rev-parse --git-path rebase-apply)"
unmerged=$(git ls-files --unmerged)
test -z "$unmerged"
git merge-base --is-ancestor "$base" HEAD
merges=$(git rev-list --merges "$base..HEAD")
test -z "$merges"
git diff --check "$base...HEAD"
```
