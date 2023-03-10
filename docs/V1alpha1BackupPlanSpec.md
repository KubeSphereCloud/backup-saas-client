# V1alpha1BackupPlanSpec

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Amberapp** | [***V1alpha1AmberappConfig**](v1alpha1.AmberappConfig.md) |  | [optional] [default to null]
**Application** | **string** |  | [optional] [default to null]
**ClusterName** | **string** |  | [default to null]
**CopyMethod** | **string** |  | [optional] [default to null]
**Desc** | **string** |  | [optional] [default to null]
**DisplayName** | **string** |  | [optional] [default to null]
**ExcludePV** | **bool** |  | [optional] [default to null]
**Filters** | [***V1beta1ResourceFilters**](v1beta1.ResourceFilters.md) |  | [optional] [default to null]
**Hooks** | [**[]V1alpha1HookRef**](v1alpha1.HookRef.md) |  | [optional] [default to null]
**Namespaces** | **[]string** |  | [optional] [default to null]
**Policy** | [***V1alpha1Policy**](v1alpha1.Policy.md) |  | [optional] [default to null]
**StorageName** | **string** |  | [default to null]
**StorageRef** | [***V1alpha1StorageSpec**](v1alpha1.StorageSpec.md) |  | [optional] [default to null]
**Templates** | [**[]V1beta1ResourceFilterRulesTemplates**](v1beta1.ResourceFilterRules.templates.md) |  | [optional] [default to null]
**Tenant** | **string** |  | [default to null]
**Volume** | [***V1beta1VolumeBackupOption**](v1beta1.VolumeBackupOption.md) |  | [optional] [default to null]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


