#!/bin/bash

set -x

STORAGECLASS="csi-standard"
VOLUME_SIZE="20Gi"
CUSTOM_VALUES="./charts/clusterpedia/myvalues.yaml"

kubectl apply -f ./charts/clusterpedia/_crds

helm upgrade clusterpedia ./charts/clusterpedia --install --namespace clusterpedia-system --create-namespace -f ${CUSTOM_VALUES} \
    --set mysql.primary.persistence.storageClass="${STORAGECLASS}" \
    --set mysql.primary.persistence.size="${VOLUME_SIZE}"
