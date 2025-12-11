#!/usr/bin/env bash
set -e
for file in $(find golang -name "*.proto"); do
  protoc --go_out=golang --go-grpc_out=golang     --go_opt=paths=source_relative     --go_grpc_opt=paths=source_relative     "$file"
done
