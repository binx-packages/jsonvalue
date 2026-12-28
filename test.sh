#!/bin/sh
# Runs the package's tests with coverage: ./test.sh [binx test arguments]
#
# Every line must run (100%). The JSONTestSuite parsing cases are in
# tests/data/JSONTestSuite (MIT, see NOTICE).
set -eu
cd "$(dirname "$0")"

binx test --coverage --min 100 "$@"
