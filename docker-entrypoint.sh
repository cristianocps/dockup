#!/bin/sh
set -e

echo "Dockup - Docker Auto-Update System"
echo "===================================="

# Configuration
CONFIG_PATH="${DOCKUP_CONFIG_PATH:-/etc/dockup/config.yaml}"
ENABLE_DAEMON="${DOCKUP_ENABLE_DAEMON:-true}"
ENABLE_API="${DOCKUP_ENABLE_API:-true}"
ENABLE_DASHBOARD="${DOCKUP_ENABLE_DASHBOARD:-true}"

echo "Configuration:"
echo "  - Daemon: $ENABLE_DAEMON"
echo "  - API: $ENABLE_API"
echo "  - Dashboard: $ENABLE_DASHBOARD"
echo ""

# Track PIDs for cleanup
DAEMON_PID=""
API_PID=""

# Cleanup function
cleanup() {
    echo ""
    echo "Shutting down..."
    
    if [ -n "$DAEMON_PID" ] && kill -0 "$DAEMON_PID" 2>/dev/null; then
        echo "Stopping daemon..."
        kill -TERM "$DAEMON_PID" 2>/dev/null || true
        wait "$DAEMON_PID" 2>/dev/null || true
    fi
    
    if [ -n "$API_PID" ] && kill -0 "$API_PID" 2>/dev/null; then
        echo "Stopping API..."
        kill -TERM "$API_PID" 2>/dev/null || true
        wait "$API_PID" 2>/dev/null || true
    fi
    
    echo "Shutdown complete"
    exit 0
}

# Set up signal handlers
trap cleanup SIGTERM SIGINT SIGQUIT

# Start daemon if enabled
if [ "$ENABLE_DAEMON" = "true" ]; then
    echo "Starting daemon..."
    /usr/local/bin/dockup-daemon --config "$CONFIG_PATH" &
    DAEMON_PID=$!
    echo "Daemon started (PID: $DAEMON_PID)"
fi

# Start API server if enabled
if [ "$ENABLE_API" = "true" ]; then
    # Set dashboard path if dashboard is enabled
    if [ "$ENABLE_DASHBOARD" = "true" ]; then
        export DOCKUP_DASHBOARD_PATH="/var/www/dashboard"
        echo "Dashboard enabled at /var/www/dashboard"
    fi
    
    echo "Starting API server..."
    /usr/local/bin/dockup-api --config "$CONFIG_PATH" &
    API_PID=$!
    echo "API server started (PID: $API_PID)"
fi

# If nothing is enabled, show help
if [ "$ENABLE_DAEMON" != "true" ] && [ "$ENABLE_API" != "true" ]; then
    echo "No components enabled. Set DOCKUP_ENABLE_DAEMON=true or DOCKUP_ENABLE_API=true"
    exit 1
fi

echo ""
echo "Dockup is running!"
if [ "$ENABLE_API" = "true" ]; then
    echo "  API: http://localhost:${DOCKUP_API_PORT:-8080}/api/v1"
    if [ "$ENABLE_DASHBOARD" = "true" ]; then
        echo "  Dashboard: http://localhost:${DOCKUP_API_PORT:-8080}/"
    fi
fi
echo ""

# Wait for any process to exit
wait -n 2>/dev/null || wait

# If we get here, a process exited - clean up
cleanup
