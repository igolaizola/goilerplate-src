#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'EOF'
Usage: scripts/regenerate.sh [tenancy/framework/database/payment/mail]

Refresh local generated branches with the latest stable goilerplate v4
release. Omit the profile to refresh all 96 combinations.

Tenancy:    teams, no-teams
Frameworks: htmx, datastar, svelte, headless
Databases:  sqlite, postgres
Payments:   stripe, polar, creem
Mailers:    smtp, resend

Set GOILERPLATE_VERSION to use a specific v4 release.
EOF
}

if [[ ${1:-} == --help || ${1:-} == -h ]]; then
  usage
  exit 0
fi

profile=${1:-}
if (( $# > 1 )) || [[ $# == 1 && ! $profile =~ ^(teams|no-teams)/(htmx|datastar|svelte|headless)/(sqlite|postgres)/(stripe|polar|creem)/(smtp|resend)$ ]]; then
  usage >&2
  exit 2
fi

# Run from the repository root regardless of the caller's directory.
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
workspace=$(mktemp -d)
trap 'rm -rf -- "$workspace"' EXIT

# Install one CLI version for the entire run and use its resolved version in commits.
version=${GOILERPLATE_VERSION:-latest}
GOBIN="$workspace" GOWORK=off go install "github.com/axadrn/goilerplate/v4/cmd/goilerplate@$version"
export NO_COLOR=1
version=$("$workspace/goilerplate" version)
printf 'Using goilerplate %s\n' "$version"

write_commit_message() {
  local previous_version=$1
  local upstream="$workspace/upstream.git"
  local release="refs/tags/$version"
  local previous_release="refs/tags/$previous_version"

  # Skip push and pull request CI for the snapshot commit itself.
  printf 'Regenerate with %s [skip ci]\n\n' "$version"
  if [[ $previous_version == "$version" ]]; then
    printf 'No upstream commits changed. Goilerplate remains at %s.\n' "$version"
    return
  fi

  # Fetch upstream history once, and only when a snapshot needs it.
  if [[ ! -d "$upstream" ]]; then
    git clone --quiet --bare --filter=blob:none https://github.com/axadrn/goilerplate.git "$upstream"
  fi

  if [[ -z $previous_version ]]; then
    printf 'Upstream Goilerplate history through %s\n\n' "$version"
    git -C "$upstream" log --reverse --abbrev=7 --format='- %h %s' "$release" --
    return
  fi

  printf 'Upstream Goilerplate %s to %s\n\n' "$previous_version" "$version"
  printf 'Upstream commits added\n\n'
  git -C "$upstream" log --reverse --abbrev=7 --format='- %h %s' "$previous_release..$release" --
  if ! git -C "$upstream" merge-base --is-ancestor "$previous_release" "$release"; then
    printf '\nUpstream commits removed\n\n'
    git -C "$upstream" log --reverse --abbrev=7 --format='- %h %s' "$release..$previous_release" --
  fi
}

refresh() {
  local tenancy framework database payment mail
  local branch="src/$1"
  local ref="refs/heads/$branch"
  local project="$workspace/$branch"
  local tree previous commit previous_version=
  local workspaces=false
  local -a content=() parents=()

  IFS=/ read -r tenancy framework database payment mail <<< "$1"
  if [[ $tenancy == teams ]]; then
    workspaces=true
  fi

  # Blog and docs require a server-rendered frontend.
  case "$framework" in
    htmx|datastar) content=(--content blog,docs) ;;
  esac

  # Generate a fresh Git repository with isolated Git configuration.
  GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 "$workspace/goilerplate" new \
    --name 'My App' --module github.com/igolaizola/goilerplate \
    --framework "$framework" --database "$database" --payment "$payment" --mail "$mail" \
    --workspaces="$workspaces" --oauth google,github --storage --api --mcp "${content[@]}" "$project" >/dev/null

  # Compare complete trees, including goilerplate.lock, to detect unchanged snapshots.
  tree=$(git -C "$project" rev-parse 'HEAD^{tree}')
  if previous=$(git rev-parse --verify --quiet "$ref"); then
    if [[ $tree == "$(git rev-parse "$previous^{tree}")" ]]; then
      printf '%s is current\n' "$branch"
      return
    fi
    parents=(-p "$previous")
    previous_version=$(git show "$previous:goilerplate.lock" | jq -er '.template_version | strings | select(length > 0)')
  fi

  write_commit_message "$previous_version" > "$workspace/commit-message"
  # Import the tree and create a commit in the existing snapshot branch's history.
  git fetch --quiet --no-tags --no-write-fetch-head "$project" HEAD
  commit=$(git commit-tree "$tree" "${parents[@]}" -F "$workspace/commit-message")
  # Queue ref updates and guard against another process moving a branch.
  if [[ -n $previous ]]; then
    printf 'update %s %s %s\n' "$ref" "$commit" "$previous" >> "$workspace/refs"
  else
    printf 'create %s %s\n' "$ref" "$commit" >> "$workspace/refs"
  fi
}

if [[ -n $profile ]]; then
  refresh "$profile"
else
  for framework in htmx datastar svelte headless; do
    for database in sqlite postgres; do
      for payment in stripe polar creem; do
        for mail in smtp resend; do
          stack="$framework/$database/$payment/$mail"
          refresh "teams/$stack"
          refresh "no-teams/$stack"
        done
      done
    done
  done
fi

if [[ -s "$workspace/refs" ]]; then
  # Updating a checked-out ref would leave its index and working tree stale.
  worktrees=$(git worktree list --porcelain)
  while read -r _ ref _; do
    if grep -Fxq "branch $ref" <<< "$worktrees"; then
      printf 'Cannot refresh %s while it is checked out.\n' "${ref#refs/heads/}" >&2
      exit 1
    fi
  done < "$workspace/refs"
  # Move the branch refs together after all requested snapshots are ready.
  git update-ref --stdin < "$workspace/refs"
  while read -r _ ref commit _; do
    printf '%s updated to %s\n' "${ref#refs/heads/}" "$commit"
  done < "$workspace/refs"
fi
