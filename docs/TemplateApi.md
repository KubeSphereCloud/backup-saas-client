# \TemplateApi

All URIs are relative to *https://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateTemplate**](TemplateApi.md#CreateTemplate) | **Post** /jibuapis/ys.jibudata.com/v1beta1/tenants/{tenant}/templates | Create a template.
[**DeleteTemplate**](TemplateApi.md#DeleteTemplate) | **Delete** /jibuapis/ys.jibudata.com/v1beta1/tenants/{tenant}/templates/{template} | Delete a template.
[**GetTemplate**](TemplateApi.md#GetTemplate) | **Get** /jibuapis/ys.jibudata.com/v1beta1/tenants/{tenant}/templates/{template} | Retrieve template details.
[**ListAllTemplates**](TemplateApi.md#ListAllTemplates) | **Get** /jibuapis/ys.jibudata.com/v1beta1/templates | List all templates.
[**ListTemplates**](TemplateApi.md#ListTemplates) | **Get** /jibuapis/ys.jibudata.com/v1beta1/tenants/{tenant}/templates | List all templates of a tenant.
[**UpdateTemplate**](TemplateApi.md#UpdateTemplate) | **Put** /jibuapis/ys.jibudata.com/v1beta1/tenants/{tenant}/templates/{template} | Update a template


# **CreateTemplate**
> V1beta1BackupTemplate CreateTemplate(ctx, tenant, body)
Create a template.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **tenant** | **string**| tenant id | 
  **body** | [**V1beta1BackupTemplate**](V1beta1BackupTemplate.md)|  | 

### Return type

[**V1beta1BackupTemplate**](v1beta1.BackupTemplate.md)

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **DeleteTemplate**
> YsapiError DeleteTemplate(ctx, tenant, template)
Delete a template.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **tenant** | **string**| tenant id | 
  **template** | **string**| template name | 

### Return type

[**YsapiError**](ysapi.Error.md)

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **GetTemplate**
> V1beta1BackupTemplate GetTemplate(ctx, tenant, template)
Retrieve template details.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **tenant** | **string**| tenant id | 
  **template** | **string**| template name | 

### Return type

[**V1beta1BackupTemplate**](v1beta1.BackupTemplate.md)

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **ListAllTemplates**
> V1beta1BackupTemplateList ListAllTemplates(ctx, optional)
List all templates.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
 **optional** | ***TemplateApiListAllTemplatesOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a TemplateApiListAllTemplatesOpts struct

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **watch** | **optional.String**| watch | 
 **page** | **optional.String**| page | [default to page&#x3D;1]
 **limit** | **optional.String**| limit | 
 **ascending** | **optional.String**| sort parameters, e.g. reverse&#x3D;true | [default to ascending&#x3D;false]
 **sortBy** | **optional.String**| sort parameters, e.g. orderBy&#x3D;createTime | 

### Return type

[**V1beta1BackupTemplateList**](v1beta1.BackupTemplateList.md)

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **ListTemplates**
> V1beta1BackupTemplateList ListTemplates(ctx, tenant, optional)
List all templates of a tenant.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **tenant** | **string**| tenant id | 
 **optional** | ***TemplateApiListTemplatesOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a TemplateApiListTemplatesOpts struct

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **watch** | **optional.String**| watch | 
 **page** | **optional.String**| page | [default to page&#x3D;1]
 **limit** | **optional.String**| limit | 
 **ascending** | **optional.String**| sort parameters, e.g. reverse&#x3D;true | [default to ascending&#x3D;false]
 **sortBy** | **optional.String**| sort parameters, e.g. orderBy&#x3D;createTime | 

### Return type

[**V1beta1BackupTemplateList**](v1beta1.BackupTemplateList.md)

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **UpdateTemplate**
> V1beta1BackupTemplate UpdateTemplate(ctx, tenant, template, body)
Update a template

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **tenant** | **string**| tenant id | 
  **template** | **string**| template name | 
  **body** | [**V1beta1BackupTemplate**](V1beta1BackupTemplate.md)|  | 

### Return type

[**V1beta1BackupTemplate**](v1beta1.BackupTemplate.md)

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

