#!/bin/bash
# Retry OCI instance provisioning until it succeeds.
# Scheduled to run hourly via cron. Removes itself from cron on success.

LOGFILE="/Users/kolbeypruitt/Workspace/prop-walk-processor/terraform/provision.log"
TF_DIR="/Users/kolbeypruitt/Workspace/prop-walk-processor/terraform"
EXPIRY_FILE="$TF_DIR/.provision_started"

# Record start time on first run
if [ ! -f "$EXPIRY_FILE" ]; then
  date +%s > "$EXPIRY_FILE"
fi

# Stop after 24 hours
START_TIME=$(cat "$EXPIRY_FILE")
NOW=$(date +%s)
ELAPSED=$(( NOW - START_TIME ))
if [ "$ELAPSED" -ge 86400 ]; then
  echo "=== 24h limit reached at $(date). Removing cron job. ===" >> "$LOGFILE"
  crontab -l | grep -v 'provision.sh' | crontab -
  rm -f "$EXPIRY_FILE"
  osascript -e 'display notification "OCI provisioning gave up after 24 hours." with title "Terraform"'
  exit 0
fi

echo "=== Attempt at $(date) (${ELAPSED}s elapsed) ===" >> "$LOGFILE"

cd "$TF_DIR" || exit 1

# Try each availability domain
for AD in "pwEY:US-CHICAGO-1-AD-1" "pwEY:US-CHICAGO-1-AD-2" "pwEY:US-CHICAGO-1-AD-3"; do
  echo "Trying AD: $AD" >> "$LOGFILE"

  # Update the AD in main.tf
  sed -i '' "s|availability_domain = \"pwEY:US-CHICAGO-1-AD-[0-9]\"|availability_domain = \"$AD\"|" "$TF_DIR/main.tf"

  /opt/homebrew/bin/terraform apply -auto-approve >> "$LOGFILE" 2>&1

  if [ $? -eq 0 ]; then
    echo "SUCCESS on $AD at $(date)" >> "$LOGFILE"
    # Remove cron job and expiry file
    crontab -l | grep -v 'provision.sh' | crontab -
    rm -f "$EXPIRY_FILE"
    # Send notification
    osascript -e 'display notification "OCI instance provisioned successfully!" with title "Terraform"'
    exit 0
  fi

  echo "Failed on $AD, trying next..." >> "$LOGFILE"
  # Destroy any partial resources before trying next AD
  /opt/homebrew/bin/terraform destroy -auto-approve >> "$LOGFILE" 2>&1
done

echo "All ADs failed. Will retry next hour." >> "$LOGFILE"
