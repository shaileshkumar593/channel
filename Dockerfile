# Stage 1: build
FROM golang:1.25 AS builder

ENV PATH="/usr/local/go/bin:${PATH}"
#SHELL ["/bin/bash", "-o", "pipefail", "-c"]

#ARG GOMEM_PERCENT=90

ENV GOMODCACHE=/go/pkg/mod
ENV GOCACHE=/go-build-cache
ENV GOFLAGS="-mod=vendor"
ENV GODEBUG="madvdontneed=1"

WORKDIR /app

RUN apt-get update \
 && apt-get install -y --no-install-recommends time \
 && rm -rf /var/lib/apt/lists/*

RUN which go && go version

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go mod tidy && go mod vendor

# updated script
#COPY scripts/dyn_build.sh /usr/local/bin/dyn_build.sh
#RUN sed -i 's/\r$//' /usr/local/bin/dyn_build.sh && chmod +x /usr/local/bin/dyn_build.sh

# no MEM_PER_JOB_MIB passed → auto mode (≈ CPUs/2)
#RUN GOMEM_PERCENT="${GOMEM_PERCENT}" /usr/local/bin/dyn_build.sh
# Build the Go app with static linking
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o main .

# --- runtime stage ---
FROM alpine:latest
WORKDIR /app

COPY --from=builder /app/main ./main
RUN chmod +x ./main
EXPOSE 8080
ENTRYPOINT ["./main"]

