#!/bin/sh
# Checks whether the current branch is behind its upstream.
#
#   behind.sh push   exit 1 if behind, so lefthook refuses the push
#   behind.sh note   print one line if behind, always exit 0
#
# It fetches the upstream branch and nothing else. It never pulls, merges,
# rebases or touches the working tree. With no upstream, no network, or a
# fetch slower than GOLINGS_FETCH_TIMEOUT seconds (default 4), it says
# nothing and exits 0.

mode=${1:-note}
limit=${GOLINGS_FETCH_TIMEOUT:-4}

upstream=$(git rev-parse --abbrev-ref --symbolic-full-name '@{u}' 2>/dev/null) || exit 0
branch=$(git symbolic-ref --quiet --short HEAD 2>/dev/null) || exit 0
remote=$(git config "branch.$branch.remote") || exit 0
merge=$(git config "branch.$branch.merge") || exit 0
[ "$remote" = "." ] && exit 0

# Fetch in the background and kill it if it takes too long. POSIX sh has no
# timeout command, and macOS does not ship one.
GIT_TERMINAL_PROMPT=0 git fetch --quiet --no-tags "$remote" "$merge" \
    </dev/null >/dev/null 2>&1 &
fetch=$!
( sleep "$limit"; kill "$fetch" ) >/dev/null 2>&1 &
watch=$!
wait "$fetch"
ok=$?
kill "$watch" 2>/dev/null
[ "$ok" -eq 0 ] || exit 0

count=$(git rev-list --count "HEAD..$upstream" 2>/dev/null) || exit 0
[ "$count" -gt 0 ] || exit 0

if [ "$mode" = push ]; then
    cat >&2 <<MSG
golings: $branch is $count commit(s) behind $upstream. Push refused.
Update first, then push again:

    git pull --rebase

To push anyway: git push --no-verify, or LEFTHOOK_EXCLUDE=behind git push
MSG
    exit 1
fi

echo "golings: $branch is $count commit(s) behind $upstream. Run git pull to update."
exit 0
