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

# The generator reads a retagged copy of the schema, so res/ stays a verbatim copy of the published one.
# It must live under the repo root because Docker only mounts ${PWD}.
RETAGGED_SPEC="res/.retagged-schema.yaml"

# Moves the Fraud Labels operations from the Fingerprint tag to a Labels tag, so the generator emits
# them in a separate LabelsAPI interface. Labels is the tag these operations have in the upstream
# schema source; the published schema for SDKs collapses every tag into Fingerprint.
#
# openapi.FingerprintAPI (aliased as fingerprint.API for the deprecated WithFingerprintAPI option) must
# stay at its 8 methods until the next major version, because adding methods to it breaks every
# customer implementation. Any new operation in the schema needs a non-Fingerprint tag here. If one is
# missed, it lands in FingerprintAPI and the 8-method test doubles stop compiling:
# options_test.go FingerprintApiImpl and functional_test/functional_test.go MockFingerprintAPI.
retag_spec() {
  node - res/fingerprint-server-api-v4.yaml "$RETAGGED_SPEC" <<'JS'
const fs = require('fs');
const [source, destination] = process.argv.slice(2);

const labelsOperations = new Set([
  'submitEventFraudLabels',
  'startFraudLabelsUpload',
  'submitBulkFraudLabels',
  'listLabelSubmissions',
  'getLabelSubmission',
]);

const lines = fs.readFileSync(source, 'utf8').split('\n');

lines.forEach((line, i) => {
  const match = line.match(/^\s+operationId: (\w+)$/);
  if (match && labelsOperations.has(match[1])) {
    let j = i - 1;
    while (!/^\s+tags:$/.test(lines[j])) {
      j--;
    }
    lines[j + 1] = lines[j + 1].replace('- Fingerprint', '- Labels');
  }
});

fs.writeFileSync(destination, lines.join('\n'));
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
retag_spec
prepare_directory
run_generator
move_docs
gofmt -w .