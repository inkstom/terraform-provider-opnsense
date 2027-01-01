#!/usr/bin/env bash
# Run a command against a throwaway OPNsense VM. Every CI system (GitHub, Gitea) and local runs
# use this file; keep it identical in terraform-provider-opnsense and opnsense-go.
#
#   scripts/ci/acc-vm.sh -- <command...>     boot a VM from the prepared image, run the command
#   scripts/ci/acc-vm.sh --build <out.qcow2> only build a prepared image (GitHub's image job)
#
# Prepared image: the bsd.ac qcow2 of OPNSENSE_VERSION (checked against OPNSENSE_SHA1), upgraded by
# scripts/upgrade-opnsense.py (fails unless it lands on OPNSENSE_TARGET_PATCH, when set), with the
# plugins in scripts/opnsense-plugins.txt installed, shut down cleanly.
#   OPNSENSE_IMAGE=<path>   use this prepared image (GitHub passes the image artifact)
#   otherwise it is built once per key under ${OPNSENSE_IMAGE_CACHE:-/cache/opnsense-images}, under flock
#   so concurrent jobs share one build. The key is the inputs GitHub's image cache uses: sha1, target
#   patch and a hash of the upgrade/install scripts and plugin list; with no target patch, the ISO week.
# Each run boots a qcow2 overlay (OPNSENSE_VM_MEMORY MiB, default 3072) with its own free port,
# guest agent socket and console log, so parallel jobs can share a host, plus the two spare
# restrict=on NICs (vtnet1, vtnet2) the LAGG tests use. The command runs with OPNSENSE_URI,
# OPNSENSE_API_KEY, OPNSENSE_API_SECRET and OPNSENSE_ALLOW_INSECURE exported; the script exits with
# its status, prints the console tail on failure, and always kills the VM and deletes the overlay.
set -euo pipefail

usage() { sed -n '2,6p' "$0" >&2; exit 2; }

SCRIPTS=$(cd "$(dirname "$0")/.." && pwd)
MEMORY=${OPNSENSE_VM_MEMORY:-3072}
RUN_DIR=$(mktemp -d "${RUNNER_TEMP:-${TMPDIR:-/tmp}}/acc-vm.XXXXXX")
export QEMU_GA_SOCKET=$RUN_DIR/qga.sock
QEMU_PID='' WATCHDOG_PID='' PARTIAL=''

cleanup() {
  local rc=$?
  if [ "$rc" -ne 0 ] && [ -s "$RUN_DIR/console.log" ]; then
    echo "--- OPNsense console (last 100 lines) ---"
    tail -n 100 "$RUN_DIR/console.log" || true
  fi
  [ -z "$QEMU_PID" ] || { kill -9 "$QEMU_PID" 2>/dev/null; wait "$QEMU_PID" 2>/dev/null; } || true
  [ -z "$WATCHDOG_PID" ] || kill "$WATCHDOG_PID" 2>/dev/null || true
  [ -z "$PARTIAL" ] || rm -f "$PARTIAL"
  rm -rf "$RUN_DIR"
  exit "$rc"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

free_port() {
  python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])'
}

# start_vm <disk> <nics>: nics=1 for image builds (as GitHub's image job), 3 for test runs.
start_vm() {
  local disk=$1 nics=$2 extra=()
  if [ "$nics" = 3 ]; then
    # shellcheck disable=SC2054 # commas are qemu option syntax
    extra=(-netdev user,id=lagg.1,restrict=on -device virtio-net,netdev=lagg.1
           -netdev user,id=lagg.2,restrict=on -device virtio-net,netdev=lagg.2)
  fi
  for _ in 1 2 3; do  # another job can take the free port before qemu binds it
    OPNSENSE_WEB_PORT=$(free_port)
    export OPNSENSE_WEB_PORT
    # -nographic with stdin from /dev/null, as the GitHub job ran it, keeps the guest's serial layout.
    qemu-system-x86_64 -accel kvm -accel tcg -cpu max -m "$MEMORY" -smp 2 -hda "$disk" \
      -netdev "user,id=user.0,hostfwd=tcp:127.0.0.1:${OPNSENSE_WEB_PORT}-:443" \
      -device virtio-net,netdev=user.0 \
      "${extra[@]}" \
      -chardev "file,path=$RUN_DIR/console.log,id=qga0" -device isa-serial,chardev=qga0 \
      -device virtio-serial \
      -chardev "socket,path=$RUN_DIR/virtconsole.sock,server=on,wait=off,id=qvt0" \
      -device virtconsole,chardev=qvt0 \
      -chardev "socket,path=$QEMU_GA_SOCKET,server=on,wait=off,id=qvsp0" \
      -device virtserialport,chardev=qvsp0,name=org.qemu.guest_agent.0 \
      -nographic </dev/null >"$RUN_DIR/qemu.log" 2>&1 &
    QEMU_PID=$!
    sleep 3
    if kill -0 "$QEMU_PID" 2>/dev/null; then
      grep -i 'falling back' "$RUN_DIR/qemu.log" || true
      # A runner that SIGKILLs this script on cancel skips the EXIT trap; don't leave the VM running.
      ( while kill -0 $$ 2>/dev/null; do sleep 5; done
        kill -9 "$QEMU_PID" 2>/dev/null; rm -rf "$RUN_DIR" ) </dev/null >/dev/null 2>&1 &
      WATCHDOG_PID=$!
      echo "VM started (qemu pid $QEMU_PID, web port $OPNSENSE_WEB_PORT, ${MEMORY} MiB)"
      return 0
    fi
    QEMU_PID=''
    cat "$RUN_DIR/qemu.log" >&2
  done
  echo "qemu did not start" >&2
  return 1
}

stop_vm() {  # after a guest shutdown: wait up to 2 minutes for qemu to exit, then kill it
  local i
  for i in $(seq 1 60); do
    kill -0 "$QEMU_PID" 2>/dev/null || { echo "VM exited after $((i * 2))s"; break; }
    sleep 2
  done
  kill -9 "$QEMU_PID" 2>/dev/null || true
  wait "$QEMU_PID" 2>/dev/null || true
  kill "$WATCHDOG_PID" 2>/dev/null || true
  QEMU_PID='' WATCHDOG_PID=''
}

wait_for_agent() {
  python3 - "$SCRIPTS" <<'EOF'
import importlib, sys
sys.path.insert(0, sys.argv[1])
if not importlib.import_module("upgrade-opnsense").wait_for_agent(max_wait_s=420):
    sys.exit("ERROR: guest agent not ready after 420s")
print("Guest agent is ready", flush=True)
EOF
}

build_image() {  # <out.qcow2>
  local out=$1
  : "${OPNSENSE_VERSION:?set OPNSENSE_VERSION}" "${OPNSENSE_SHA1:?set OPNSENSE_SHA1}"
  mkdir -p "$(dirname "$out")"
  PARTIAL=$out.partial
  curl -fsSL --retry 3 -o "$PARTIAL" "https://files.bsd.ac/opnsense-qemu/opnsense-${OPNSENSE_VERSION}.qcow2"
  echo "$OPNSENSE_SHA1  $PARTIAL" | sha1sum -c -
  start_vm "$PARTIAL" 1
  python3 "$SCRIPTS/upgrade-opnsense.py"
  python3 "$SCRIPTS/install-plugins.py"
  python3 "$SCRIPTS/shutdown-opnsense.py"
  stop_vm
  mv "$PARTIAL" "$out"
  PARTIAL=''
  echo "Built $out"
}

ensure_image() {  # sets IMAGE
  if [ -n "${OPNSENSE_IMAGE:-}" ]; then
    IMAGE=$OPNSENSE_IMAGE
    return
  fi
  : "${OPNSENSE_VERSION:?set OPNSENSE_VERSION and OPNSENSE_SHA1, or OPNSENSE_IMAGE}"
  : "${OPNSENSE_SHA1:?set OPNSENSE_VERSION and OPNSENSE_SHA1, or OPNSENSE_IMAGE}"
  local cache=${OPNSENSE_IMAGE_CACHE:-/cache/opnsense-images} inputs
  inputs=$(cat "$SCRIPTS/upgrade-opnsense.py" "$SCRIPTS/install-plugins.py" "$SCRIPTS/opnsense-plugins.txt" \
    | sha256sum | cut -c1-16)
  IMAGE=$cache/opnsense-${OPNSENSE_SHA1}-${OPNSENSE_TARGET_PATCH:-$(date -u +%G-w%V)}-kvm-${inputs}.qcow2
  mkdir -p "$cache"
  exec 9>"$IMAGE.lock"
  if ! flock -n 9; then
    echo "Waiting for another job to build $IMAGE"
    flock 9
  fi
  [ -f "$IMAGE" ] || build_image "$IMAGE"
  exec 9>&-
  touch "$IMAGE" "$IMAGE.lock"
  # shortcut: images (and locks) unused for 14 days are pruned by age; a per-key LRU would only matter
  # if disk got tight.
  find "$cache" -maxdepth 1 -name 'opnsense-*' -mtime +14 -delete
  echo "Using image $IMAGE"
}

case ${1:-} in
  --build)
    [ $# -eq 2 ] || usage
    build_image "$2"
    exit 0
    ;;
  --) shift ;;
  *) usage ;;
esac
[ $# -gt 0 ] || usage

ensure_image
qemu-img create -q -f qcow2 -F qcow2 -b "$(realpath "$IMAGE")" "$RUN_DIR/overlay.qcow2"
start_vm "$RUN_DIR/overlay.qcow2" 3
wait_for_agent
# create-apikey.py prints key=/secret= lines on stderr only; its stdout is the safe log.
python3 "$SCRIPTS/create-apikey.py" 2>"$RUN_DIR/apikey"
OPNSENSE_API_KEY=$(sed -n 's/^key=//p' "$RUN_DIR/apikey")
OPNSENSE_API_SECRET=$(sed -n 's/^secret=//p' "$RUN_DIR/apikey")
rm -f "$RUN_DIR/apikey"
[ -n "$OPNSENSE_API_KEY" ] && [ -n "$OPNSENSE_API_SECRET" ] || { echo "no API key from create-apikey.py" >&2; exit 1; }
export OPNSENSE_API_KEY OPNSENSE_API_SECRET
export OPNSENSE_URI=https://127.0.0.1:$OPNSENSE_WEB_PORT OPNSENSE_ALLOW_INSECURE=true
python3 "$SCRIPTS/configure-opnsense.py"

rc=0
"$@" || rc=$?
exit "$rc"
