#!/bin/bash
# Build script for different environments

ENV=${1:-production}

echo "🔨 Building Gin application for $ENV environment..."

# Set build variables
BUILD_TIME=$(date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
VERSION=$(git describe --tags --always 2>/dev/null || echo "dev")

# Build flags
LDFLAGS="-X main.BuildTime=$BUILD_TIME -X main.GitCommit=$GIT_COMMIT -X main.Version=$VERSION"

# Create bin directory if it doesn't exist
mkdir -p bin

# Build the application
go build -ldflags "$LDFLAGS" -o bin/gin_me_$ENV ./cmd/gin_me

echo "✅ Build completed: bin/gin_me_$ENV"
echo "📊 Build info:"
echo "   Version: $VERSION"
echo "   Commit: $GIT_COMMIT"
echo "   Build Time: $BUILD_TIME"
