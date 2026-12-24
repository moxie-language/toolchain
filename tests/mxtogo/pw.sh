#!/bin/bash
# Playwright runner for transpiled Moxie wasm.
#   tests/mxtogo/pw.sh run <app.wasm> <wasm_exec.js>   (used by wasm.sh)
#   tests/mxtogo/pw.sh <fixture dirs...>               (emit, build, browser)
set -u
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
PWLIBS=${PWLIBS:-$HOME/mxc-builds/pwlibs}
export LD_LIBRARY_PATH=$PWLIBS/root/usr/lib/x86_64-linux-gnu${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}
export PW=${PW:-$HOME/mxc-builds/pw/node_modules/playwright}
export CHROME=${CHROME:-$HOME/.cache/ms-playwright/chromium-1255/chrome-linux64/chrome}

if [ "${1:-}" = run ]; then
    shift
    exec node "$ROOT/tests/mxtogo/pwrun.js" "$1" "$2" "${3:-}"
fi
exec "$ROOT/tests/mxtogo/wasm.sh" "$@"
