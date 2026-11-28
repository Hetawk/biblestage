#!/bin/sh
set -eu

cd "$(dirname "$0")"
npm ci --prefix site
npm run build --prefix site
touch internal/website/dist/.gitkeep
go build -o server ./cmd/api
