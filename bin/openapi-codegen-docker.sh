#!/bin/bash

set -e

SDK_DIR="internal/openapi"
PACKAGE_VERSION=$(node -p "require('./package.json').version")

prepare_directory(){
  rm -rf "$SDK_DIR"
  rm -rf docs
  mkdir -p "$SDK_DIR"
  cp .openapi-generator-ignore "$SDK_DIR"
}

cleanup() {
  LIST_FILE=".openapi-generator/FILES"
  
  if [[ ! -f "$LIST_FILE" ]]; then
      echo "Error: File '$LIST_FILE' not found."
      exit 1
  fi
  
  while IFS= read -r filepath || [[ -n "$filepath" ]]; do
      # Skip empty lines
      [[ -z "$filepath" ]] && continue
  
      # Check if the target file exists before removing
      if [[ -e "$filepath" ]]; then
          rm "$filepath"
          if [[ $? -eq 0 ]]; then
              echo "Successfully removed: '$filepath'"
          else
              echo "Failed to remove: $filepath"
          fi
      else
          echo "Skip: '$filepath' does not exist."
      fi
      
    done < "$LIST_FILE"
}

# The generator reads a retagged copy, so res/ stays identical to the published schema.
# It lives under the repo root because Docker only mounts ${PWD}.
RETAGGED_SPEC="res/.retagged-schema.yaml"

# Moves the label operations to a Labels tag so they generate into LabelsAPI. SDK users implement
# FingerprintAPI (as fingerprint.API) for WithFingerprintAPI, so it must keep its 8 methods until the
# next major version; new operations need their own tag here too. If one is missed, FingerprintApiImpl
# in options_test.go stops compiling.
retag_spec() {
  node - res/fingerprint-server-api-v4.yaml "$RETAGGED_SPEC" <<'JS'
const fs = require('fs');
const [source, destination] = process.argv.slice(2);
const ops = 'submitEventFraudLabels|startFraudLabelsUpload|submitBulkFraudLabels|listLabelSubmissions|getLabelSubmission';
const pattern = new RegExp(`- Fingerprint(\\n\\s+operationId: (?:${ops})\\n)`, 'g');
fs.writeFileSync(destination, fs.readFileSync(source, 'utf8').replace(pattern, '- Labels$1'));
JS
}

run_generator() {
  docker run --rm -u "$(id -u):$(id -g)" -v "${PWD}:/local" openapitools/openapi-generator-cli:v7.23.0@sha256:5ffccd3b0d4ac57eac443e1c9b3e2f2bb7f0a21ffe6c6701f3690d7edc78bf2d generate \
      -c /local/openapi-config.yml \
      -i "/local/$RETAGGED_SPEC" \
      -t /local/template \
      --additional-properties=packageVersion="$PACKAGE_VERSION"
      # Note: 'packageVersion' is not configured via config file because we need to inject its value at runtime
      # Please use the config file for all other configuration
}

move_docs() {
  # Move generated docs to the root directory
  if [ -d "$SDK_DIR/docs" ]; then
      mkdir -p docs
      mv "$SDK_DIR"/docs/* docs/
      rm -rf "$SDK_DIR/docs"
  fi
  
  # Move generated README to the root directory
  if [ -f "$SDK_DIR/README.md" ]; then
      mv "$SDK_DIR/README.md" README.md
  fi
}

trap 'rm -f "$RETAGGED_SPEC"' EXIT
# Retag before prepare_directory, so a failure stops before generated files are deleted.
retag_spec
prepare_directory
run_generator
move_docs
gofmt -w .