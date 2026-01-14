# Multi-stage Dockerfile for go-server
# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /src

# Install git for fetching modules
RUN apk add --no-cache git

# Cache modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags='-s -w' -o /go-server ./

# Final runtime image
FROM alpine:3.18
RUN apk add --no-cache ca-certificates
WORKDIR /
COPY --from=builder /go-server /usr/local/bin/go-server
RUN mkdir -p /opt/data/

# # Use non-root user
# RUN addgroup -S app && \
#     adduser -S app -G app  &&\
#     chgrp -R 0 /opt/data && \
#     chgrp -R app /opt/data && \
#     chmod -R g=u /opt/data

# Use non-root user in root group
# RUN adduser -S app -G   &&\
# RUN adduser -S app -G 0 &&\
#     chgrp -R 0 /opt/data  && \
#     chmod -R g+rwX /opt/data && \
#     chmod -R g=u /opt/data

RUN mkdir -p /opt/data

# 2. Change group ownership to 0 (root group) 
# OpenShift's random UID is always a member of GID 0
RUN chgrp -R 0 /opt/data && \
    chmod -R g=u /opt/data

USER 1001

EXPOSE 3000
ENV PORT=3000
ENTRYPOINT ["/usr/local/bin/go-server"]
