FROM docker.io/flanksource/base-image-gavel-runner:0.12.0@sha256:8a0399831ab65460f3e8d1e2dc25e3d906b0f00992e208185ef57fb18050102a

USER root
RUN apt-get update && apt-get install -y --no-install-recommends bash rsync zsh && rm -rf /var/lib/apt/lists/*
USER 1000:1000

COPY --chmod=0755 gavel /usr/local/bin/gavel
