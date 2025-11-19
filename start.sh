#!/bin/bash

# Development startup script for Omeagle VITAP Backend

echo "🚀 Starting Omeagle VITAP Backend..."

# Check if .env exists
if [ ! -f .env ]; then
    echo "⚠️  .env file not found!"
    echo "📝 Creating .env from .env.example..."
    cp .env.example .env
    echo "⚠️  Please update .env with your Agora credentials before running again."
    exit 1
fi

# Check if AGORA_APP_ID is set
source .env
if [ "$AGORA_APP_ID" = "your_agora_app_id" ]; then
    echo "⚠️  Please update AGORA_APP_ID in .env file"
    exit 1
fi

if [ "$AGORA_APP_CERTIFICATE" = "your_agora_app_certificate" ]; then
    echo "⚠️  Please update AGORA_APP_CERTIFICATE in .env file"
    exit 1
fi

echo "✅ Configuration validated"
echo "📦 Installing dependencies..."
go mod download

echo "🔨 Building server..."
go build -o server

echo "✨ Starting server..."
./server
