# V1beta1BackupTemplateSpec

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Application** | [***V1beta1ApplicationSource**](v1beta1.ApplicationSource.md) |  | [optional] [default to null]
**Clusters** | **[]string** |  | [optional] [default to null]
**ExcludeClusterResources** | [**[]V1beta1NameGroupVersionResource**](v1beta1.NameGroupVersionResource.md) |  | [optional] [default to null]
**ExcludeResources** | [**[]V1beta1NameGroupVersionResource**](v1beta1.NameGroupVersionResource.md) |  | [optional] [default to null]
**IncludeClusterResources** | [**[]V1beta1NameGroupVersionResource**](v1beta1.NameGroupVersionResource.md) |  | [optional] [default to null]
**IncludeResources** | [**[]V1beta1NameGroupVersionResource**](v1beta1.NameGroupVersionResource.md) |  | [optional] [default to null]
**NamespaceSelector** | [***V1beta1NamespaceLabelSelector**](v1beta1.NamespaceLabelSelector.md) |  | [optional] [default to null]
**Selector** | [***V1LabelSelector**](v1.LabelSelector.md) |  | [optional] [default to null]
**Volume** | [***V1beta1VolumeBackupOption**](v1beta1.VolumeBackupOption.md) |  | [optional] [default to null]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


