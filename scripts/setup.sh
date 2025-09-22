#!/bin/bash
# Environment setup script

echo "🔧 Setting up Gin application environment..."

# Create bin directory for builds
mkdir -p bin

# Check if environment files exist, if not create them from example
for env in development testing production; do
    env_file=".env.$env"
    if [ ! -f "$env_file" ]; then
        echo "📋 Creating $env_file from .env.example..."
        cp .env.example "$env_file"
        echo "✏️  Please edit $env_file with your $env configuration"
    else
        echo "✅ $env_file already exists"
    fi
done

# Make scripts executable
chmod +x scripts/*.sh

echo ""
echo "🎉 Setup completed!"
echo ""
echo "Next steps:"
echo "1. Edit your environment files (.env.development, .env.testing, .env.production)"
echo "2. Set up your databases for each environment"
echo "3. Run the application:"
echo "   • Development: ./scripts/dev.sh"
echo "   • Testing: ./scripts/test.sh"
echo "   • Production: ./scripts/prod.sh"
echo "4. Build for production: ./scripts/build.sh production"
