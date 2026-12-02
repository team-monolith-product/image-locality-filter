# Adopted From
# https://github.com/team-monolith-product/scheduler-plugins/blob/master/build/scheduler/Dockerfile

ARG ARCH
FROM golang:1.25.14 AS builder

WORKDIR /go/src/github.com/team-monolith-product/image-locality-filter
COPY . .
ARG ARCH
RUN make build.$ARCH

FROM --platform=${ARCH} ${ARCH}/alpine:3.21 AS runtime

COPY --from=builder /go/src/github.com/team-monolith-product/image-locality-filter/bin/kube-scheduler /usr/local/bin/kube-scheduler

WORKDIR /usr/local/bin
CMD ["kube-scheduler"]
