#!/usr/bin/env bash
set -e

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"

echo "=== 1. Building Docker Images ==="
docker build -t cinelog-api:local "$DIR/api"
docker build -t cinelog-app:local "$DIR/app"

echo "=== 2. Loading Images into Minikube ==="
minikube image load cinelog-api:local
minikube image load cinelog-app:local

echo "=== 3. Applying Kubernetes Manifests ==="
kubectl apply -f "$DIR/k8s/"

echo "=== 4. Restarting Deployments ==="
kubectl rollout restart deployment/cinelog-api -n cinelog
kubectl rollout restart deployment/cinelog-app -n cinelog

echo "=== 5. Deployment Status ==="
kubectl get pods,svc,ingress -n cinelog
