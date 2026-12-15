set -euo pipefail

APP_DIR="$HOME/app"
API_URL="${VITE_API_URL:-http://77.216.195.90:8111}"
NODE_IMAGE="${NODE_IMAGE:-node:24-slim}"

# Same lock as deploy.sh so backend and frontend deploys never overlap.
exec 9>"$HOME/.deploy.lock"
flock 9

cd "$APP_DIR"
git fetch origin
git merge --ff-only origin/main

docker run --rm \
  --user "$(id -u):$(id -g)" \
  -e HOME=/tmp \
  -e VITE_API_URL="$API_URL" \
  -v "$APP_DIR/frontend:/app" \
  -w /app \
  "$NODE_IMAGE" \
  sh -c "npm ci && npm run build"

docker compose --profile frontend up -d frontend
echo "Frontend: http://77.216.195.90:${FE_PORT:-3111}"