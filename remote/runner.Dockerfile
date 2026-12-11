FROM docker.io/flanksource/base-image-gavel-runner:0.11.0@sha256:20c3b02456230b4fbf1499770f716449fbe8f3b93db89f19c637b394fa4ef870

COPY --chmod=0755 gavel /usr/local/bin/gavel
