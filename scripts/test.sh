#!/bin/bash
# Testing environment startup script

echo "🧪 Starting Gin application in TESTING mode..."
echo "📁 Loading configuration from .env.testing"

export APP_ENV=testing
go run main.go
