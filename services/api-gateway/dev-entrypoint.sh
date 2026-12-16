#!/bin/sh
set -eu

if [ ! -x /tmp/api-gateway ]; then
  go build -o /tmp/api-gateway.new .
  mv /tmp/api-gateway.new /tmp/api-gateway
fi

while true; do
  /tmp/api-gateway &
  child_pid=$!
  printf '%s\n' "$child_pid" > /tmp/api-gateway.pid

  exit_code=0
  wait "$child_pid" || exit_code=$?
  rm -f /tmp/api-gateway.pid

  if [ "$exit_code" -ne 143 ]; then
    exit "$exit_code"
  fi
done
