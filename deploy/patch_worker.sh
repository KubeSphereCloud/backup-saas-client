#!/bin/bash

kubectl get tenantworkers.ys.jibudata.com -A -o go-template='{{range $tw := .items}}{{$tw.spec.backendControllerImage}}{{printf "\n"}}{{$tw.spec.backendOperatorImage}}{{printf "\n"}}{{$tw.spec.discoveryControllerImage}}{{printf "\n"}}{{$tw.spec.cronImage}}{{printf "\n"}}{{$tw.spec.tenantProcessorImage}}{{printf "\n"}}{{$tw.spec.dataMoverImage}}{{printf "\n"}}{{$tw.spec.veleroInstallerImage}}{{printf "\n"}}{{$tw.spec.veleroImage}}{{printf "\n"}}{{printf "\n"}}{{end}}'

WORKERS=12
TAG="20220819140205-release-271-13b5c47"
PATCH_DATA="{\"spec\":{\"image\":{\"registry\":\"registry.cn-shanghai.aliyuncs.com/jibudata\",\"pullPolicy\":\"Always\",\"tag\":\"${TAG}\"}, \"webServer\":{\"image\":{\"repository\":\"webserver\"}}, \"backendControllerImage\":\"mig-controller:${TAG}\", \"backendOperatorImage\":\"qiming-operator:${TAG}\", \"discoveryControllerImage\":\"mig-discovery:${TAG}\", \"cronImage\":\"cron:${TAG}\", \"tenantProcessorImage\":\"tenant-processor:${TAG}\", \"veleroInstallerImage\":\"velero-installer:${TAG}\", \"veleroImage\":\"velero:v1.7.0-jibu-39a9e6f-202207011049\", \"dataMoverImage\":\"data-mover:${TAG}\"}}"
PATCH_VELERO_PLUGINS="{\"spec\":{\"veleroPlugins\":\"registry.cn-shanghai.aliyuncs.com/jibudata/velero-plugin-for-aws:v1.3.0,registry.cn-shanghai.aliyuncs.com/jibudata/velero-plugin-for-csi:v0.2.0-jibu-2801dcd,registry.cn-shanghai.aliyuncs.com/jibudata/velero-plugin-ys1000:v0.4.0\"}}"

for ((i=1;i<=WORKERS;i++)); do
  kubectl -n backup-worker-${i} patch tenantworkers.ys.jibudata.com backup-worker-${i} --type=merge -p "${PATCH_DATA}"
done

for ((i=1;i<=WORKERS;i++)); do
  kubectl -n backup-worker-${i} patch tenantworkers.ys.jibudata.com backup-worker-${i} --type=merge -p "${PATCH_VELERO_PLUGINS}"
done

kubectl get tenantworkers.ys.jibudata.com -A -o go-template='{{range $tw := .items}}{{$tw.spec.backendControllerImage}}{{printf "\n"}}{{$tw.spec.backendOperatorImage}}{{printf "\n"}}{{$tw.spec.discoveryControllerImage}}{{printf "\n"}}{{$tw.spec.cronImage}}{{printf "\n"}}{{$tw.spec.tenantProcessorImage}}{{printf "\n"}}{{$tw.spec.dataMoverImage}}{{printf "\n"}}{{$tw.spec.veleroInstallerImage}}{{printf "\n"}}{{$tw.spec.veleroImage}}{{printf "\n"}}{{printf "\n"}}{{end}}'
