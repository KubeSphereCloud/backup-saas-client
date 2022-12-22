# V1alpha1RestorePlanSpec

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Actions** | [***V1alpha1RestoreActions**](v1alpha1.RestoreActions.md) |  | [optional] [default to null]
**Application** | **string** |  | [optional] [default to null]
**BackupName** | **string** |  | [default to null]
**BackupPlanRef** | [***V1alpha1BackupPlanSpec**](v1alpha1.BackupPlanSpec.md) |  | [optional] [default to null]
**DataOnly** | **bool** |  | [optional] [default to null]
**Desc** | **string** |  | [optional] [default to null]
**DestClusterName** | **string** |  | [default to null]
**DisplayName** | **string** |  | [optional] [default to null]
**Filters** | [***V1beta1ResourceFilters**](v1beta1.ResourceFilters.md) |  | [optional] [default to null]
**Hooks** | [**[]V1alpha1HookRef**](v1alpha1.HookRef.md) |  | [optional] [default to null]
**NamespaceMapping** | **map[string]string** |  | [optional] [default to null]
**NamespaceMappings** | **[]string** |  | [optional] [default to null]
**Namespaces** | **[]string** |  | [optional] [default to null]
**ResourceSelector** | [***V1alpha1ResourceSelector**](v1alpha1.ResourceSelector.md) |  | [optional] [default to null]
**Templates** | [**[]V1beta1ResourceFilterRulesTemplates**](v1beta1.ResourceFilterRules.templates.md) |  | [optional] [default to null]
**Tenant** | **string** |  | [default to null]
**Volume** | [***V1beta1VolumeBackupOption**](v1beta1.VolumeBackupOption.md) |  | [optional] [default to null]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


