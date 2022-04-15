#!/bin/bash

kubectl apply -f ./charts/clusterpedia/_crds

helm upgrade clusterpedia ./charts/clusterpedia --install --namespace clusterpedia-system --create-namespace -f ./charts/clusterpedia/myvalues.yaml --set mysql.primary.persistence.storageClass="csi-standard"
