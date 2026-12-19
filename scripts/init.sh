#!/usr/bin/env bash
# Rename this template into a new golangci-lint plugin project.
#
#   scripts/init.sh <module-path> <plugin-name>
#   scripts/init.sh github.com/acme/widget-lint widgetcheck
#
# Rewrites the module path and the plugin name (directory, package,
# register.Plugin name, .golangci.yml, .custom-gcl.yml, fixtures and docs),
# resets README.md and CHANGELOG.md to stubs, and removes itself and the
# template-only CI workflow. Run it once, from a fresh copy of the template.
# Works with both BSD (macOS) and GNU (Linux) sed.
set -euo pipefail

readonly OLD_MODULE="github.com/samgozman/golangci-plugin-template"
readonly OLD_NAME="examplecheck"

usage() {
	echo "usage: $0 <module-path> <plugin-name>" >&2
	echo "  e.g. $0 github.com/acme/widget-lint widgetcheck" >&2
	exit 2
}

[ $# -eq 2 ] || usage
module="$1"
name="$2"

# The module path goes into sed replacements, so allow only characters that are
# valid in a Go module path and inert in sed.
if ! printf '%s' "$module" | grep -Eq '^[A-Za-z0-9][A-Za-z0-9._~/-]*$'; then
	echo "error: invalid module path: $module" >&2
	exit 1
fi

# The plugin name is a Go package name, a directory and a //nolint name, so keep
# it to lower-case letters and digits.
if ! printf '%s' "$name" | grep -Eq '^[a-z][a-z0-9]*$'; then
	echo "error: plugin name must be lower-case letters and digits, starting with a letter: $name" >&2
	exit 1
fi

cd "$(dirname "$0")/.."

if [ ! -d "$OLD_NAME" ]; then
	echo "error: ./$OLD_NAME not found; has this template already been initialised?" >&2
	exit 1
fi

# In-place edit portable across BSD and GNU sed: both accept -i with an attached
# suffix, so write a backup and delete it. The name is swapped before the module
# path, so a new module path that contains the old name is left intact.
replace() {
	sed -i.initbak -e "s|$OLD_NAME|$name|g" -e "s|$OLD_MODULE|$module|g" "$1"
	rm -f "$1.initbak"
}

# -type f skips symlinks, so AGENTS.md stays a link to CLAUDE.md.
find . \( -path ./.git -o -path ./bin \) -prune -o -type f \
	\( -name '*.go' -o -name '*.mod' -o -name '*.md' -o -name '*.yml' -o -name '*.yaml' -o -name Makefile \) \
	-print | while IFS= read -r f; do
	replace "$f"
done

[ "$name" = "$OLD_NAME" ] || mv "$OLD_NAME" "$name"

# The repo name for the README title: the last path element, skipping a /vN
# major-version suffix.
repo="$(printf '%s' "$module" | sed -E 's|/v[0-9]+$||')"
repo="${repo##*/}"

cat > README.md <<EOF
# $repo

A [golangci-lint](https://golangci-lint.run) module plugin, registered as \`$name\`.

Generated from [golangci-plugin-template](https://github.com/samgozman/golangci-plugin-template).

## Usage

\`\`\`bash
make build   # build ./bin/custom-gcl with the plugin compiled in
make run     # lint this repo with it
\`\`\`

See [CONTRIBUTING.md](CONTRIBUTING.md) for development.
EOF

cat > CHANGELOG.md <<'EOF'
# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]
EOF

# Template-only: the workflow that tests this script, and the script itself.
rm -f .github/workflows/template.yml
rm -f scripts/init.sh
rmdir scripts 2>/dev/null || true

cat <<EOF
Initialised $module with plugin "$name".

Next steps:
  - check LICENSE (copyright holder and year)
  - make test && make vet
  - replace the example analyzer nowcall with your own (see CLAUDE.md)
EOF
