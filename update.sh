#!/usr/bin/env bash

set -euo pipefail

## Get latest version of the module
# https://pkg.go.dev/github.com/huaweicloud/huaweicloud-sdk-go-v3?tab=versions
LIB_VERSION=$(go list -u -m -retracted -json github.com/huaweicloud/huaweicloud-sdk-go-v3@latest | jq -r '.Version')
# LIB_VERSION=v0.1.225

SRC_ORG=huaweicloud
DEST_ORG='go-acme'

SRC_REPO_NAME='huaweicloud-sdk-go-v3'
DEST_REPO_NAME=huaweicloudv3dns

SRC_REMOTE="git@github.com:${SRC_ORG}/${SRC_REPO_NAME}.git"
DEST_REMOTE="git@github.com:${DEST_ORG}/${DEST_REPO_NAME}.git"

DEST_BRANCH=servicednsv2

SRC_DIR=$(mktemp -d)
DEST_DIR=$(mktemp -d)

#############

## Fake fork remote
#DEST_REMOTE=$(mktemp -d)
#
#git init -q --bare "${DEST_REMOTE}"
#
#DEST_TEMP=$(mktemp -d)
#git clone -q "${DEST_REMOTE}" "${DEST_TEMP}"
#
#cd "${DEST_TEMP}"
#git switch -q -c ${DEST_BRANCH}
#git commit -q -m "Initial empty commit" --allow-empty
#git push -q -u origin ${DEST_BRANCH}
#cd ..
#
#rm -rf "${DEST_TEMP}"

## Prepare the fork
#git clone -q --single-branch git@github.com:${DEST_ORG}/${DEST_REPO_NAME}.git /tmp/${DEST_REPO_NAME}
#cd /tmp/${DEST_REPO_NAME}
#git checkout --orphan ${DEST_BRANCH}
#git rm -rf .
#git commit -m "chore: initial empty commit." --allow-empty
#git push origin ${DEST_BRANCH}
#exit 0

## Clone original repository

rm -rf "${SRC_DIR}"

git clone -c advice.detachedHead=false -q --branch "${LIB_VERSION}" --single-branch --depth 1 "${SRC_REMOTE}" "${SRC_DIR}"

rm -rf "${SRC_DIR}/.git"

## Clone destination repository

rm -rf "${DEST_DIR}"

git clone -q --branch ${DEST_BRANCH} --single-branch "${DEST_REMOTE}" "${DEST_DIR}"

cd "${DEST_DIR}"

## Remove all files
git rm -f -r --ignore-unmatch '*'

## Copy the code from the sources
cp -r "${SRC_DIR}"/. .

## TRIM

cd "$(dirname "$0")"

# Kept service packages (and everything they depend on within the module).
KEEP_PKGS=(
  ./services/dns/v2/...
)

mod=$(go list -m)

# Compute the in-module directories required by the kept packages (including tests).
keep_dirs=$(go list -deps -test "${KEEP_PKGS[@]}" \
  | grep -E "^${mod}(/|$)" \
  | sed -E "s#^${mod}/?##; s#\.test.*\$##; s#_test\$##; s#\[.*##" \
  | sort -u)

# Remove everything under services/ except the kept packages.
for d in services/*/; do
  d=${d%/}
  [ "$d" = "services/dns" ] && continue
  rm -rf "$d"
done

# Remove the other versions of dns if any.
for d in services/dns/*/; do
  d=${d%/}
  [ "$d" = "services/dns/v2" ] && continue
  rm -rf "$d"
done

# Remove non-code content.
rm -rf .github archive ./*.md VERSION

# Sanity check: every required in-module dir must still exist.
for d in $keep_dirs; do
  [ -z "$d" ] && continue
  [ -d "$d" ] || { echo "missing required dir: $d" >&2; exit 1; }
done

# Switch to mongo-driver v2.
grep -rl --include='*.go' 'go.mongodb.org/mongo-driver/' . \
  | xargs -r sed -i -E 's#"go\.mongodb\.org/mongo-driver/(bson)"#"go.mongodb.org/mongo-driver/v2/\1"#'
go mod edit -droprequire=go.mongodb.org/mongo-driver
go get go.mongodb.org/mongo-driver/v2@latest

# remove all replace directives.
for module in $(go mod edit -json | jq -r '.Replace[].Old.Path'); do
    go mod edit -dropreplace="$module"
done

go mod tidy

# Update direct dependencies
go list -f '{{if not (or .Main .Indirect)}}{{.Path}}{{end}}' -m all | xargs -r go get

go mod tidy
go build ./...
go vet --fix ./...

## Rename the module (go.mod, imports, and any other textual reference).
OLD_MOD="github.com/${SRC_ORG}/${SRC_REPO_NAME}"
NEW_MOD="github.com/${DEST_ORG}/${DEST_REPO_NAME}"
grep -rIl --exclude-dir=.git --exclude=trim.sh -F "$OLD_MOD" . \
  | xargs -r sed -i "s#${OLD_MOD}#${NEW_MOD}#g"

go mod tidy
golangci-lint fmt -Egoimports
go build ./...
go vet --fix ./...

echo "Trim done."

## Commit and Push

git add .
git commit -q -m "feat: update to ${LIB_VERSION}"


git push -q origin "${DEST_BRANCH}"
git tag "${LIB_VERSION}"
git push -q origin "${LIB_VERSION}"

cd ..

rm -rf "${SRC_DIR}"
rm -rf "${DEST_DIR}"

##########################

# echo "${DEST_DIR}"
#
# rm -rf "${DEST_REMOTE}"
