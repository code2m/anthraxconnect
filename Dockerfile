# Local and development image: expects a Linux binary built with `make build-linux`
# at the repository root. Release images use Dockerfile.release, where GoReleaser
# provides the binary under <os>/<arch>/.
FROM alpine:3.24

LABEL org.opencontainers.image.title="AnthraxConnect" \
      org.opencontainers.image.vendor="AnthraxConnect" \
      org.opencontainers.image.licenses="AGPL-3.0"

# Install necessary packages
RUN apk --no-cache add ca-certificates tzdata

# Set the working directory to /anthraxconnect
WORKDIR /anthraxconnect

# Copy necessary files
COPY anthraxconnect .
COPY config.sample.toml config.toml

# Expose port 9000 for the application
EXPOSE 9000

# Set the default command to run the anthraxconnect binary
CMD ["./anthraxconnect"]
