# Shared output helpers for the operator scripts. Each step prints one line
# prefixed with WAIT, PASS or FAIL; fail also stops the script.
# shellcheck shell=bash

fail() {
  printf 'FAIL | %s\n' "$1" >&2
  exit 1
}

phase() {
  printf 'WAIT | %s\n' "$1"
}

pass() {
  printf 'PASS | %s\n' "$1"
}
