FROM docker.io/flanksource/base-image-gavel-runner:0.11.0@sha256:20c3b02456230b4fbf1499770f716449fbe8f3b93db89f19c637b394fa4ef870

USER root
RUN apt-get update && apt-get install -y --no-install-recommends bash zsh && rm -rf /var/lib/apt/lists/*
USER 1000:1000

COPY --chmod=0755 gavel /usr/local/bin/gavel
