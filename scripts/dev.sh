#!/bin/bash
# Development environment startup script

echo "🚀 Starting Gin application in DEVELOPMENT mode..."
echo "📁 Loading configuration from .env.development"

export APP_ENV=development
go run main.go
