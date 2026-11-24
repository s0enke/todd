package runner

// baseRepo runs the command that follows in a throwaway git repo, built
// where the command runs (in the container): its HEAD holds the files of
// .todd-base/, its index adds the files .todd-new lists, so `git diff HEAD`
// is the change. Only those files are in the repo; the rest of the tree is
// untracked. No system or global git config is read, and safe.directory is
// open: the container user need not own the shadow copy. .git goes when
// the shell exits, as the host user may not remove it; the command's exit
// code stays (poc/361-git-diff-lines).
const baseRepo = `set -e
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=safe.directory GIT_CONFIG_VALUE_0='*'
trap 'rm -rf .git' EXIT
git init -q
mkdir -p .todd-base
git --work-tree=.todd-base add -A
git -c user.name=todd -c user.email=todd@localhost commit -q --allow-empty -m base
if [ -s .todd-new ]; then xargs -0 git add -N -- < .todd-new; fi
rm -rf .todd-base .todd-new
set +e
"$@"`

// BaseRepo is argv run in the base repo: a diff-mode mutation tool's
// command (#361, ADR 0010).
func BaseRepo(argv []string) []string {
	return append([]string{"sh", "-c", baseRepo, "sh"}, argv...)
}
