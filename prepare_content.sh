#!/usr/bin/env bash

# Exit on error
set -euo pipefail

# Get the absolute path of the script's directory
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )"
PROJECT_ROOT="$SCRIPT_DIR"
SITE_DIR="$PROJECT_ROOT/site"

# Clear existing content
rm -rf "$SITE_DIR/content"
mkdir -p "$SITE_DIR/content/steps"

# Process the main README.md
# Fix links to point to the steps directory
sed -e 's#(./screenshot.jpg#(/screenshot.jpg#g' \
    -e 's#step\([0-9][0-9]\)/README.md#steps/step-\1#g' \
    -e 's#stepxx/README.md#steps/step-xx#g' \
    "$PROJECT_ROOT/README.md" > "$SITE_DIR/content/_index.md"

# Process each numbered step directory
for STEP_DIR in "$PROJECT_ROOT"/step[0-9][0-9]; do
  if [ -d "$STEP_DIR" ]; then
    STEP_NUM_STR=$(basename "$STEP_DIR" | sed 's/step//')
    # Convert to integer to remove leading zero
    STEP_NUM_INT=$((10#$STEP_NUM_STR))

    # Extract the title from the README
    TITLE=$(head -n 1 "$STEP_DIR/README.md" | sed 's/# //' | sed 's/"/\\"/g')

    # Create a new markdown file for the step
    cat > "$SITE_DIR/content/steps/step-$STEP_NUM_STR.md" << EOL
---
title: "$TITLE"
weight: $STEP_NUM_INT
---
EOL

    # Append the step's README.md, fixing inter-step links
    sed -e 's#../step\([0-9][0-9]\)/README.md#../step-\1/#g' \
        -e 's#../stepxx/README.md#../step-xx/#g' \
        "$STEP_DIR/README.md" >> "$SITE_DIR/content/steps/step-$STEP_NUM_STR.md"

    # Append the step's main.go
    printf "\n## Code for Step %s\n" "$STEP_NUM_STR" >> "$SITE_DIR/content/steps/step-$STEP_NUM_STR.md"
    echo '```go' >> "$SITE_DIR/content/steps/step-$STEP_NUM_STR.md"
    gofmt "$STEP_DIR/main.go" >> "$SITE_DIR/content/steps/step-$STEP_NUM_STR.md"
    echo '```' >> "$SITE_DIR/content/steps/step-$STEP_NUM_STR.md"
  fi
done

# Process the experimental stepxx directory (multiple Go source files)
if [ -d "$PROJECT_ROOT/stepxx" ]; then
  TITLE=$(head -n 1 "$PROJECT_ROOT/stepxx/README.md" | sed 's/# //' | sed 's/"/\\"/g')
  cat > "$SITE_DIR/content/steps/step-xx.md" << EOL
---
title: "$TITLE"
weight: 99
---
EOL

  sed -e 's#../step\([0-9][0-9]\)/README.md#../step-\1/#g' \
      "$PROJECT_ROOT/stepxx/README.md" >> "$SITE_DIR/content/steps/step-xx.md"

  printf "\n## Code for Step XX\n" >> "$SITE_DIR/content/steps/step-xx.md"
  for GO_FILE in "$PROJECT_ROOT"/stepxx/*.go; do
    case "$GO_FILE" in
      *_test.go) continue ;;
    esac
    printf "\n### %s\n\n" "$(basename "$GO_FILE")" >> "$SITE_DIR/content/steps/step-xx.md"
    echo '```go' >> "$SITE_DIR/content/steps/step-xx.md"
    gofmt "$GO_FILE" >> "$SITE_DIR/content/steps/step-xx.md"
    echo '```' >> "$SITE_DIR/content/steps/step-xx.md"
  done
fi

# Copy the screenshot to the static directory
mkdir -p "$SITE_DIR/static"
cp "$PROJECT_ROOT/screenshot.jpg" "$SITE_DIR/static/"

echo "Content preparation complete."
