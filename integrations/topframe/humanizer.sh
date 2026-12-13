#!/bin/sh
# Top Frame plugin for Humanizer: one menu-bar line plus an Open button.
# Reads the running app's loopback status; never starts or changes anything.
set -u
PORT=47615
STATE="$HOME/Library/Application Support/Humanizer Desktop/service/instance.json"
if [ -f "$STATE" ]; then
  found=$(sed -n 's/.*"port"[[:space:]]*:[[:space:]]*\([0-9][0-9]*\).*/\1/p' "$STATE" | head -1)
  [ -n "$found" ] && PORT="$found"
fi

body=$(curl -s -m 2 "http://127.0.0.1:$PORT/app/status" || true)
line="✍️"
label=""
if [ -n "$body" ]; then
  label=$(printf '%s' "$body" | sed -n 's/.*"ollama"[^}]*"label"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -1)
  if [ -z "$label" ]; then
    line="✍️"
  else
    short=$(printf '%s' "$label" | sed 's/^.*Humanizer //')
    [ -n "$short" ] || short="ready"
    line="✍️ $short"
  fi
fi

printf '%s\n' "$line"
printf -- '---\n'
printf 'Open Humanizer | href=humanizer://open\n'
if [ -n "$body" ]; then
  printf 'Open in browser | href=http://127.0.0.1:%s\n' "$PORT"
fi