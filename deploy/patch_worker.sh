#!/bin/bash

WORKERS=12

for ((i=1;i<=WORKERS;i++)); do
  kubectl -n backup-worker-${i} patch tenantworkers.ys.jibudata.com backup-worker-${i} --type=merge --patch-file=worker.yaml
done

for ((i=1;i<=WORKERS;i++)); do
  kubectl delete deploy ui-discovery-rest -n backup-worker-${i} --ignore-not-found
done

# delete all rs of backup-worker-x-xxxx after patch