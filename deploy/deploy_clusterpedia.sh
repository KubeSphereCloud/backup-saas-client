#!/bin/bash

set -x

STORAGECLASS="csi-standard"
VOLUME_SIZE="50Gi"
CUSTOM_VALUES="./charts/clusterpedia-values.yaml"

kubectl apply -f ./charts/_crds

helm upgrade clusterpedia ./charts/clusterpedia-1.1.0.tgz --install --namespace clusterpedia-system --create-namespace -f ${CUSTOM_VALUES} \
    --set mysql.primary.persistence.storageClass="${STORAGECLASS}" \
    --set mysql.primary.persistence.size="${VOLUME_SIZE}"
