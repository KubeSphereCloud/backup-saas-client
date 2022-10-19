#!/bin/bash

WORKERS=12

#TAG="release-2.9.0-latest"
#PATCH_DATA="{\"spec\":{\"image\":{\"tag\":\"${TAG}\"}}}"
#
#for ((i=1;i<=WORKERS;i++)); do
#  kubectl -n backup-worker-${i} patch tenantworkers.ys.jibudata.com backup-worker-${i} --type=merge -p "${PATCH_DATA}"
#done

for ((i=1;i<=WORKERS;i++)); do
  kubectl -n backup-worker-${i} patch tenantworkers.ys.jibudata.com backup-worker-${i} --type=merge --patch-file=worker.yaml
done

for ((i=1;i<=WORKERS;i++)); do
  kubectl delete deploy ui-discovery-rest -n backup-worker-${i} --ignore-not-found
done

