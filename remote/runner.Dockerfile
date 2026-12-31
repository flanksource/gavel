FROM docker.io/flanksource/base-image-gavel-runner:0.12.2@sha256:86db6bac6c429dea98fb3467dbe2f93d56ed6509bb9356295e6b81d509a2b29b

USER root
RUN apt-get update && apt-get install -y --no-install-recommends bash rsync zsh && rm -rf /var/lib/apt/lists/*
USER 1000:1000

COPY --chmod=0755 gavel /usr/local/bin/gavel
