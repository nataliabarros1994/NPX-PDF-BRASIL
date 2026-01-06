# ===========================================
# PDF Brasil API - Multi-stage Dockerfile
# ===========================================

# Build stage
FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files
COPY apps/api/go.mod apps/api/go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY apps/api/ .

# Build the binaries
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /server cmd/server/main.go
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /worker cmd/worker/main.go

# ===========================================
# Production stage - Server
# ===========================================
FROM alpine:3.19 AS server

# Install runtime dependencies for PDF processing
RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    ghostscript \
    poppler-utils \
    libreoffice \
    tesseract-ocr \
    tesseract-ocr-data-por \
    tesseract-ocr-data-eng \
    tesseract-ocr-data-spa \
    py3-pip \
    ttf-dejavu \
    ttf-liberation \
    font-noto \
    libstdc++ \
    libx11 \
    libxrender \
    libxext \
    libssl3 \
    libcrypto3 \
    fontconfig \
    freetype \
    curl \
    binutils \
    xz

# Install ocrmypdf (Python wrapper for tesseract)
RUN pip3 install --break-system-packages ocrmypdf

# Install wkhtmltopdf from Debian package (extract binary)
RUN curl -L -o /tmp/wkhtmltox.deb \
    "https://github.com/wkhtmltopdf/packaging/releases/download/0.12.6.1-3/wkhtmltox_0.12.6.1-3.bookworm_amd64.deb" && \
    cd /tmp && \
    ar x wkhtmltox.deb && \
    tar -xf data.tar.xz && \
    cp /tmp/usr/local/bin/wkhtmltopdf /usr/local/bin/ && \
    chmod +x /usr/local/bin/wkhtmltopdf && \
    rm -rf /tmp/wkhtmltox.deb /tmp/data.tar.xz /tmp/control.tar.* /tmp/debian-binary /tmp/usr

# Create non-root user
RUN addgroup -g 1000 -S pdfbrasil && \
    adduser -u 1000 -S pdfbrasil -G pdfbrasil

# Create directories
RUN mkdir -p /app/uploads && chown -R pdfbrasil:pdfbrasil /app

WORKDIR /app

# Copy binary from builder
COPY --from=builder /server /app/server

# Switch to non-root user
USER pdfbrasil

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run server
CMD ["/app/server"]

# ===========================================
# Production stage - Worker
# ===========================================
FROM alpine:3.19 AS worker

# Install runtime dependencies for PDF processing
RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    ghostscript \
    poppler-utils \
    libreoffice \
    tesseract-ocr \
    tesseract-ocr-data-por \
    tesseract-ocr-data-eng \
    tesseract-ocr-data-spa \
    py3-pip \
    ttf-dejavu \
    ttf-liberation \
    font-noto \
    libstdc++ \
    libx11 \
    libxrender \
    libxext \
    libssl3 \
    libcrypto3 \
    fontconfig \
    freetype \
    curl \
    binutils \
    xz

# Install ocrmypdf (Python wrapper for tesseract)
RUN pip3 install --break-system-packages ocrmypdf

# Install wkhtmltopdf from Debian package (extract binary)
RUN curl -L -o /tmp/wkhtmltox.deb \
    "https://github.com/wkhtmltopdf/packaging/releases/download/0.12.6.1-3/wkhtmltox_0.12.6.1-3.bookworm_amd64.deb" && \
    cd /tmp && \
    ar x wkhtmltox.deb && \
    tar -xf data.tar.xz && \
    cp /tmp/usr/local/bin/wkhtmltopdf /usr/local/bin/ && \
    chmod +x /usr/local/bin/wkhtmltopdf && \
    rm -rf /tmp/wkhtmltox.deb /tmp/data.tar.xz /tmp/control.tar.* /tmp/debian-binary /tmp/usr

# Create non-root user
RUN addgroup -g 1000 -S pdfbrasil && \
    adduser -u 1000 -S pdfbrasil -G pdfbrasil

# Create directories
RUN mkdir -p /app/uploads && chown -R pdfbrasil:pdfbrasil /app

WORKDIR /app

# Copy binary from builder
COPY --from=builder /worker /app/worker

# Switch to non-root user
USER pdfbrasil

# Run worker
CMD ["/app/worker"]
