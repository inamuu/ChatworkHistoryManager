#!/bin/bash

go run ./cmd/cwbackup/main.go backup --all --out ../data/ChatworkHistoryManager/ "$@"
