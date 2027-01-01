#!/bin/sh
# Offline checks for the Kogen specification. Installs nothing.
# Node modules come from ./node_modules (npm ci, once) or $KOGEN_SPEC_NODE_MODULES.
# The Quint runs are independent, so they run in up to $KOGEN_SPEC_JOBS lanes at once (default:
# half the CPU count, from 2 to 4: a Quint run keeps about two cores busy); their output is printed in the fixed order below and the first
# failing one in that order decides the result, exactly as in a sequential run.
set -eu
cd "$(dirname "$0")"
NM="${KOGEN_SPEC_NODE_MODULES:-$PWD/node_modules}"
export KOGEN_SPEC_NODE_MODULES="$NM"
Q="$NM/.bin/quint"
[ -x "$Q" ] || { echo "check: quint not found in $NM (run npm ci in spec/ or set KOGEN_SPEC_NODE_MODULES)"; exit 3; }
[ "$("$Q" --version)" = "0.33.0" ] || { echo "check: quint must be 0.33.0"; exit 3; }

echo "== Gherkin parse, tags, requirement coverage, step vocabulary, trace"
node tools/check.mjs

JOBS="${KOGEN_SPEC_JOBS:-$( (nproc || getconf _NPROCESSORS_ONLN || sysctl -n hw.ncpu) 2>/dev/null | head -n 1)}"
case "$JOBS" in ''|*[!0-9]*|0) JOBS=1 ;; esac
if [ -z "${KOGEN_SPEC_JOBS:-}" ]; then
  JOBS=$((JOBS / 2))
  [ "$JOBS" -lt 2 ] && JOBS=2
  [ "$JOBS" -gt 4 ] && JOBS=4
fi

T=$(mktemp -d "${TMPDIR:-/tmp}/kogen-spec-check.XXXXXX")
trap 'rm -rf "$T"' EXIT
# On an interrupt, stop the lanes and every Quint run below them, so nothing is left running.
descendants() { for c in $(pgrep -P "$1" 2>/dev/null); do echo "$c"; descendants "$c"; done; }
stop_all() {
  trap '' INT TERM HUP
  : >"$T/fail.0" # no lane starts another task
  all=""
  for p in $LANES; do all="$all $p $(descendants "$p")"; done
  # shellcheck disable=SC2086
  [ -z "$all" ] || kill $all 2>/dev/null || true
  wait 2>/dev/null || true
  exit 130
}
trap stop_all INT TERM HUP
N=0
LANES="" # the lane pids: dash's jobs -p lists nothing inside a trap, so they are kept here

# task NAME CMD...: CMD is a shell function; its output and status go to $T/N.out and $T/N.rc.
add() { N=$((N + 1)); eval "task_$N() { $*; }"; }

# Recorded seeds and bounds (change them only together with this README section).
run() { # file invariant seed samples steps [witness...]
  file=$1
  inv=$2
  seed=$3
  samples=$4
  steps=$5
  shift 5
  echo "== quint run $file --invariant $inv (seed $seed, $samples samples, $steps steps)"
  if [ "$#" -gt 0 ]; then
    out=$("$Q" run --backend typescript "quint/$file" --invariant "$inv" --seed "$seed" --max-samples "$samples" --max-steps "$steps" --verbosity 1 --witnesses "$@" 2>&1) || { echo "$out"; echo "check: invariant $inv violated in $file"; return 1; }
  else
    out=$("$Q" run --backend typescript "quint/$file" --invariant "$inv" --seed "$seed" --max-samples "$samples" --max-steps "$steps" --verbosity 1 2>&1) || { echo "$out"; echo "check: invariant $inv violated in $file"; return 1; }
  fi
  echo "$out" | grep -E '^\[ok\]' || { echo "$out"; echo "check: quint failed on $file without [ok]"; return 1; }
  for w in "$@"; do
    if ! printf '%s\n' "$out" | awk -v prefix="$w was witnessed in " '
      index($0, prefix) == 1 {
        rest = substr($0, length(prefix) + 1)
        if (match(rest, /^[0-9]+/)) {
          n = substr(rest, RSTART, RLENGTH) + 0
          if (n > 0) { found = 1; exit 0 }
        }
      }
      END { exit(found ? 0 : 1) }
    '; then
      echo "check: non-vacuity failed: $file never reached ($w)"
      return 1
    fi
    echo "== non-vacuity ok: $file reaches ($w)"
  done
}
typecheck_test() { # model
  echo "== quint typecheck + test $1.qnt"
  "$Q" typecheck "quint/$1.qnt" || return 1
  out=$("$Q" test --backend typescript "quint/$1.qnt" --match Test --seed 1 --max-samples 50 2>&1) || { echo "$out"; echo "check: quint tests failed in $1.qnt"; return 1; }
  echo "$out" | grep -E 'passing'
}

# Non-vacuity: each witness expression must be reached in at least one explored trace
# of the same Safety simulation run; missing lines, zero counts, or Quint errors fail.
for f in shaping build run_control recovery stages; do add typecheck_test "$f"; done
add run shaping.qnt Safety 7 2000 20 \
  "'st == Building'" \
  "'st == Built'"
add run build.qnt Safety 11 3000 60 \
  "'phase == Done'" \
  "'reason == \"baseline_changed\"'" \
  "'reason == \"review_invalid\"'" \
  "'reason == \"review_blocked\"'" \
  "'reason == \"build_blocked\"'" \
  "'reason == \"head_moved\"'" \
  "'reason == \"context_exhausted\"'" \
  "'reason == \"provider\"'" \
  "'reason == \"commit_failed\"'" \
  "'reason == \"hook_changed_commit\"'" \
  "'phase == Interrupted'"
add run run_control.qnt Safety 3 3000 30 \
  "'status == Ended and signal == SigInt'" \
  "'status == Ended and signal == SigTerm'" \
  "'status == Ended and signal == SigHup'" \
  "'status == Ended and signal == InternalError'" \
  "'status == Ended and signal == InternalError and committed'" \
  "'refusal == \"build_running\"'"
add run recovery.qnt Safety 11 100 30 \
  "'s.phase == \"landed\"'"
add run stages.qnt Safety 13 500 30 \
  "'s.phase == \"landed\"'"

# Lane L runs tasks L, L+JOBS, ... in order. The Quint simulations come first, so they spread
# over the lanes before the short checks fill them. As in a sequential run, nothing starts after
# a failure: a task is skipped once a task before it has failed (tasks already running finish).
earlier_failed() { # n
  for f in "$T"/fail.*; do
    [ -e "$f" ] || continue
    [ "${f##*.}" -lt "$1" ] && return 0
  done
  return 1
}
lane() {
  n=$1
  while [ "$n" -le "$N" ]; do
    if earlier_failed "$n"; then :
    elif "task_$n" >"$T/$n.out" 2>&1; then echo 0 >"$T/$n.rc"
    else echo 1 >"$T/$n.rc"; : >"$T/fail.$n"; fi
    n=$((n + JOBS))
  done
}
l=1
while [ "$l" -le "$JOBS" ] && [ "$l" -le "$N" ]; do lane "$l" & LANES="$LANES $!"; l=$((l + 1)); done
wait

n=1
while [ "$n" -le "$N" ]; do
  cat "$T/$n.out"
  [ "$(cat "$T/$n.rc")" = 0 ] || exit 1
  n=$((n + 1))
done
echo "spec checks: all ok"
