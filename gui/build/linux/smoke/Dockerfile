# SPDX-License-Identifier: Apache-2.0
# Native Linux runtime smoke environment, not a distributable application image.
FROM ubuntu:24.04
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends libgtk-4-1 libwebkitgtk-6.0-4 xvfb xauth dbus-x11 imagemagick ca-certificates fonts-noto-cjk && rm -rf /var/lib/apt/lists/*
RUN useradd -m monatrack
USER monatrack
WORKDIR /tmp
