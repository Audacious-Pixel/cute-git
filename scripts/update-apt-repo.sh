#!/usr/bin/env bash
#
# Refresh the GitHub Pages-hosted APT repo for cute-git.
#
# Downloads the .deb assets from the latest (or a specified) GitHub release,
# regenerates the Packages/Release indexes with dpkg-scanpackages + apt-ftparchive,
# signs the Release file with GPG, and writes everything to docs/apt/ for
# GitHub Pages to serve.
#
# Required tools: curl, jq, dpkg-scanpackages, apt-ftparchive, gpg, gzip
#
# Environment variables:
#   REPO_OWNER     GitHub owner             (default: Audacious-Pixel)
#   REPO_NAME      GitHub repository name   (default: cute-git)
#   APT_DIR        Output directory         (default: docs/apt)
#   DIST           APT suite/codename       (default: stable)
#   COMPONENT      APT component            (default: main)
#   RELEASE_TAG    Specific tag to ingest   (default: latest release)
#   GPG_KEY_ID     GPG key id to sign with  (signing skipped if empty)
#   GPG_PASSPHRASE Passphrase for the key   (optional)
#   GH_TOKEN       GitHub token             (optional; avoids API rate limits)

set -euo pipefail

REPO_OWNER="${REPO_OWNER:-Audacious-Pixel}"
REPO_NAME="${REPO_NAME:-cute-git}"
APT_DIR="${APT_DIR:-docs/apt}"
DIST="${DIST:-stable}"
COMPONENT="${COMPONENT:-main}"
RELEASE_TAG="${RELEASE_TAG:-}"
GPG_KEY_ID="${GPG_KEY_ID:-}"
GPG_PASSPHRASE="${GPG_PASSPHRASE:-}"

ARCHES=(amd64 arm64)

log() { printf '\033[1;36m==>\033[0m %s\n' "$*"; }

require() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "missing required tool: $1" >&2
    exit 1
  fi
}

require curl
require jq
require dpkg-scanpackages
require apt-ftparchive
require gpg
require gzip

# --- Resolve release ---------------------------------------------------------

if [ -n "${RELEASE_TAG}" ]; then
  API_URL="https://api.github.com/repos/${REPO_OWNER}/${REPO_NAME}/releases/tags/${RELEASE_TAG}"
  log "Fetching release ${RELEASE_TAG}"
else
  API_URL="https://api.github.com/repos/${REPO_OWNER}/${REPO_NAME}/releases/latest"
  log "Fetching latest release"
fi

CURL_AUTH=()
if [ -n "${GH_TOKEN:-}" ]; then
  CURL_AUTH=(-H "Authorization: Bearer ${GH_TOKEN}")
fi

RELEASE_JSON=$(curl -sSL "${CURL_AUTH[@]}" \
  -H "Accept: application/vnd.github+json" \
  -H "X-GitHub-Api-Version: 2022-11-28" \
  "${API_URL}")

TAG_NAME=$(echo "${RELEASE_JSON}" | jq -r '.tag_name // empty')
if [ -z "${TAG_NAME}" ]; then
  echo "Could not resolve release tag from ${API_URL}" >&2
  echo "${RELEASE_JSON}" >&2
  exit 1
fi
log "Release: ${TAG_NAME}"

# --- Download .deb assets ----------------------------------------------------

POOL="${APT_DIR}/pool/${COMPONENT}"
mkdir -p "${POOL}"

DEB_URLS=$(echo "${RELEASE_JSON}" | jq -r '.assets[]? | select(.name | endswith(".deb")) | .browser_download_url')
if [ -z "${DEB_URLS}" ]; then
  echo "No .deb assets found in release ${TAG_NAME}" >&2
  exit 1
fi

while IFS= read -r url; do
  [ -z "${url}" ] && continue
  fname="${url##*/}"
  if [ -f "${POOL}/${fname}" ]; then
    log "Skipping ${fname} (already present)"
    continue
  fi
  log "Downloading ${fname}"
  curl -sSL --fail "${CURL_AUTH[@]}" -o "${POOL}/${fname}" "${url}"
done <<< "${DEB_URLS}"

# --- Generate per-arch Packages indexes --------------------------------------

for arch in "${ARCHES[@]}"; do
  DIST_DIR="${APT_DIR}/dists/${DIST}/${COMPONENT}/binary-${arch}"
  mkdir -p "${DIST_DIR}"
  (
    cd "${APT_DIR}"
    dpkg-scanpackages --multiversion --arch "${arch}" "pool/${COMPONENT}" \
      > "dists/${DIST}/${COMPONENT}/binary-${arch}/Packages"
    gzip -9kf "dists/${DIST}/${COMPONENT}/binary-${arch}/Packages"
  )
  log "Generated index for ${arch}"
done

# --- Generate Release file ---------------------------------------------------

APT_CONF=$(mktemp)
trap 'rm -f "${APT_CONF}"' EXIT
cat > "${APT_CONF}" <<EOF
APT::FTPArchive::Release {
  Origin "${REPO_OWNER}";
  Label "${REPO_NAME}";
  Suite "${DIST}";
  Codename "${DIST}";
  Architectures "${ARCHES[*]}";
  Components "${COMPONENT}";
  Description "${REPO_NAME} APT repository";
};
EOF

(
  cd "${APT_DIR}/dists/${DIST}"
  apt-ftparchive -c "${APT_CONF}" release . > Release
)
log "Wrote Release"

# --- Sign Release ------------------------------------------------------------

RELEASE_FILE="${APT_DIR}/dists/${DIST}/Release"
if [ -n "${GPG_KEY_ID}" ]; then
  GPG_OPTS=(--batch --yes --pinentry-mode loopback --default-key "${GPG_KEY_ID}")
  if [ -n "${GPG_PASSPHRASE}" ]; then
    GPG_OPTS+=(--passphrase "${GPG_PASSPHRASE}")
  fi

  gpg "${GPG_OPTS[@]}" -abs -o "${RELEASE_FILE}.gpg" "${RELEASE_FILE}"
  gpg "${GPG_OPTS[@]}" --clearsign -o "${APT_DIR}/dists/${DIST}/InRelease" "${RELEASE_FILE}"
  log "Signed Release with ${GPG_KEY_ID}"

  # Publish the public key at a stable path.
  gpg --armor --export "${GPG_KEY_ID}" > "${APT_DIR}/audacious-pixel.gpg"
  log "Exported public key to ${APT_DIR}/audacious-pixel.gpg"
else
  log "GPG_KEY_ID not set — skipping signing (repo will be unsigned)"
fi

log "Done. APT tree at ${APT_DIR}"
