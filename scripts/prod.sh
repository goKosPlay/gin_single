#!/bin/bash
# Production environment startup script

echo "🏭 Starting Gin application in PRODUCTION mode..."
echo "📁 Loading configuration from .env.production"
echo "⚠️  Make sure all production configurations are properly set!"

export APP_ENV=production
go run main.go
