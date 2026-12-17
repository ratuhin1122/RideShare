#!/bin/sh
set -eu

while true; do
  /tmp/driver-service &
  child_pid=$!
  printf '%s\n' "$child_pid" > /tmp/driver-service.pid

  exit_code=0
  wait "$child_pid" || exit_code=$?
  rm -f /tmp/driver-service.pid

  if [ "$exit_code" -ne 143 ]; then
    exit "$exit_code"
  fi
done
