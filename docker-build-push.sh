#!/usr/bin/env bash

semantic=$(git describe --tags | cut -f1 -d'-')
version=$(git describe --tags | cut -f1,2 -d'-')
REVISION=$(git rev-parse HEAD)$(git diff --quiet HEAD || echo -dirty)

BUILDER=$(docker buildx create) || exit 1

docker buildx build \
  --label "org.opencontainers.image.revision=${REVISION}" \
  --label "org.opencontainers.image.source=https://github.com/modfin/bellman" \
  --label "se.modularfinance.image.path=." \
  --builder "${BUILDER}" \
  --platform linux/amd64,linux/arm64 \
  -f ./Dockerfile \
  -t modfin/bellman:latest \
  -t modfin/bellman:"${semantic}" \
  -t modfin/bellman:"${version}" \
  --push \
  .

docker buildx rm "${BUILDER}"