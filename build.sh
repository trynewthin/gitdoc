#!/usr/bin/env bash
# Build gitdoc for all platforms
# Produces ready-to-deploy skill directories under dist/
#
# Output structure:
#   dist/
#   ├── windows/gitdoc/   (SKILL.md + gitdoc.exe)
#   ├── linux/gitdoc/     (SKILL.md + gitdoc)
#   ├── darwin/gitdoc/    (SKILL.md + gitdoc)
#   └── darwin-arm64/gitdoc/ (SKILL.md + gitdoc)
#
# Each platform directory is a complete, self-contained skill folder.
# Copy the matching platform folder to your IDE's skill directory.

set -euo pipefail

VERSION=${1:-"0.1.0"}
DIST_DIR="dist"
SKILL_NAME="gitdoc"

# Clean previous build
rm -rf "$DIST_DIR"

echo "Building gitdoc v${VERSION}..."
echo ""

build_target() {
    local goos=$1 goarch=$2 bin=$3 dir=$4
    local skill_dir="${DIST_DIR}/${dir}/${SKILL_NAME}"

    echo "  → ${dir} (${goos}/${goarch})"

    mkdir -p "$skill_dir"

    # Build binary
    GOOS=$goos GOARCH=$goarch go build -ldflags="-s -w" -o "${skill_dir}/${bin}" .

    # Copy SKILL.md
    cp SKILL.md "$skill_dir/"
}

build_target windows amd64 gitdoc.exe windows
build_target linux   amd64 gitdoc     linux
build_target darwin  amd64 gitdoc     darwin
build_target darwin  arm64 gitdoc     darwin-arm64

echo ""
echo "Done! Skill packages:"
find "$DIST_DIR" -type f | while read -r f; do
    size=$(du -h "$f" | cut -f1)
    echo "  ${f#${DIST_DIR}/}  (${size})"
done

echo ""
echo "Deploy: Copy dist/<platform>/gitdoc/ to your IDE's skill directory."
