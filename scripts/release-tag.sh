#!/usr/bin/env bash
set -euo pipefail

ref="refs/tags/v${VERSION}"
status=0
refs=$(git ls-remote --exit-code --tags origin "${ref}" "${ref}^{}") || status=$?
if [[ ${status} == 0 ]]; then
  actual=$(awk -v ref="${ref}" '
    $2 == ref { tag = $1 }
    $2 == ref "^{}" { peeled = $1 }
    END { print peeled ? peeled : tag }
  ' <<< "${refs}")
  if [[ ${actual} != "${COMMIT}" ]]; then
    echo "Remote tag ${ref} targets ${actual}, expected build commit ${COMMIT}." >&2
    exit 1
  fi
elif [[ ${status} != 2 || ${GITHUB_REF_TYPE} == tag ]]; then
  echo "Could not resolve required remote tag ${ref}." >&2
  exit 1
elif [[ $1 == prepare ]]; then
  # The create-only API rejects a tag that appeared after the lookup.
  gh api --method POST "repos/${GITHUB_REPOSITORY}/git/refs" -f "ref=${ref}" -f "sha=${COMMIT}" >/dev/null
fi
