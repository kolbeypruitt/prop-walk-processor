#!/bin/bash
# Run this once on the Oracle Cloud instance to set up the service.
# Usage: ssh user@host < deploy/setup.sh

set -euo pipefail

echo "Creating service user..."
sudo useradd --system --no-create-home --shell /usr/sbin/nologin propwalk 2>/dev/null || true

echo "Creating config directory..."
sudo mkdir -p /etc/prop-walk-processor
sudo chmod 700 /etc/prop-walk-processor

# Create env file template if it doesn't exist
if [ ! -f /etc/prop-walk-processor/env ]; then
  sudo tee /etc/prop-walk-processor/env > /dev/null << 'EOF'
SUPABASE_URL=
SUPABASE_SERVICE_KEY=
SUPABASE_DB_URL=
WORKER_COUNT=4
POLL_INTERVAL=5s
WEBP_QUALITY=80
THUMBNAIL_WIDTH=400
THUMBNAIL_QUALITY=75
PORT=8080
WEBHOOK_SECRET=
LOG_LEVEL=info
EOF
  echo "Edit /etc/prop-walk-processor/env with your Supabase credentials"
fi

sudo chown -R root:propwalk /etc/prop-walk-processor
sudo chmod 640 /etc/prop-walk-processor/env

echo "Installing systemd service..."
sudo cp /tmp/prop-walk-processor.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable prop-walk-processor

echo "Setup complete. Fill in /etc/prop-walk-processor/env, then run:"
echo "  sudo systemctl start prop-walk-processor"
echo "  journalctl -u prop-walk-processor -f"
