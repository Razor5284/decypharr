#!/bin/sh
set -e

# Default values
PUID=${PUID:-1000}
PGID=${PGID:-1000}
UMASK=${UMASK:-022}

# Set umask
umask "$UMASK"

# Function to create directories and files
setup_directories() {
    # Ensure directories exist
    mkdir -p /app/logs /app/cache 2>/dev/null || true

    # Create log file if it doesn't exist
    touch /app/logs/decypharr.log 2>/dev/null || true

    # Try to set permissions if possible
    chmod 755 /app 2>/dev/null || true
    chmod 666 /app/logs/decypharr.log 2>/dev/null || true
}

# Check if we're running as root
if [ "$(id -u)" != "0" ]; then
    echo "Running as non-root user $(id -u):$(id -g) with umask $UMASK"

    # Try to create directories as the current user
    setup_directories

    export USER="$(id -un)"
    export HOME="/app"

    exec "$@"
fi

echo "Running as root, setting up user $PUID:$PGID with umask $UMASK"

# Create group if it doesn't exist
if ! getent group "$PGID" > /dev/null 2>&1; then
    addgroup -g "$PGID" appgroup
fi

# Create user if it doesn't exist
if ! getent passwd "$PUID" > /dev/null 2>&1; then
    adduser -D -u "$PUID" -G "$(getent group "$PGID" | cut -d: -f1)" -s /bin/sh appuser
fi

# Get the actual username and groupname
USERNAME=$(getent passwd "$PUID" | cut -d: -f1)
GROUPNAME=$(getent group "$PGID" | cut -d: -f1)

# Create directories and set proper ownership
mkdir -p /app/logs /app/cache
chown -R "$PUID:$PGID" /app
chmod 755 /app
touch /app/logs/decypharr.log
chmod 666 /app/logs/decypharr.log

# Download-folder parents (TV/movies) are often reset to root:root 2775 by DSM.
# Decypharr then runs as $PUID and cannot mkdir. Fix only directory inodes —
# never chown -R, which follows symlinks into the FUSE mount.
fix_download_folder_parents() {
    dl=""
    if [ -f /app/config.json ]; then
        dl=$(sed -n 's/.*"download_folder"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' /app/config.json | head -n 1)
    fi
    [ -n "$dl" ] || dl=/volume1/Media/downloads
    [ -d "$dl" ] || return 0
    chown -h "$PUID:$PGID" "$dl" 2>/dev/null || true
    chmod 2775 "$dl" 2>/dev/null || true
    find "$dl" -xdev -mindepth 1 -maxdepth 1 -type d -exec chown -h "$PUID:$PGID" {} + 2>/dev/null || true
    find "$dl" -xdev -mindepth 1 -maxdepth 1 -type d -exec chmod 2775 {} + 2>/dev/null || true
}
fix_download_folder_parents

# Numeric su-exec "$PUID:$PGID" drops supplementary groups. Named su-exec
# calls initgroups. Adding gid 0 means mkdir still works if DSM resets the
# parents to root:root 2775 between watchdog runs.
if getent group root >/dev/null 2>&1; then
    addgroup "$USERNAME" root 2>/dev/null || true
fi

# Export for rclone/fuse
export USER="$USERNAME"
export HOME="/app"

# Execute the command as the specified user
exec su-exec "$USERNAME" "$@"
