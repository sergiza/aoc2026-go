#!/usr/bin/env bash
cd "$(dirname "$0")" || exit
day=$(find src -mindepth 1 -maxdepth 1 -type d ! -name template -printf '%f\n' | sort | fzf) || exit
go run "./src/$day"
