#!/bin/sh
# Offline repository checks; tests use a stand-in ExifTool and temporary files.
set -eu
cd "$(dirname "$0")"

# Help succeeds; unsupported commands and extra arguments exit 2.
usage() {
    echo 'usage: ./x [check|test|hooks|--help]' >&2
    echo 'check (default): gofmt, go vet, shell syntax and go test; test accepts go test arguments' >&2
    exit "${1:-2}"
}
command=${1-check}
if [ "$#" -gt 0 ]; then shift; fi
case "$command" in
    check)
        [ "$#" -eq 0 ] || usage
        unformatted=$(gofmt -l .)
        [ -z "$unformatted" ] || { echo "gofmt: $unformatted" >&2; exit 1; }
        go vet ./...
        for script in x install.sh .github/release/package.sh; do sh -n "$script"; done
        ./x test
        ;;
    test) go test "$@" ./... ;;
    hooks)
        [ "$#" -eq 0 ] || usage
        npx --yes husky@9.1.7; printf 'Pre-commit hook installed (Husky).\n'
        ;;
    -h|--help|help)
        [ "$#" -eq 0 ] || usage
        usage 0
        ;;
    *) usage ;;
esac
