package swagger

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

/*
TemplateApiService Watch backupTemplates of a tenant
 * @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
 * @param tenant tenant id

@return V1beta1BackupTemplateList
*/

func (a *TemplateApiService) WatchBackupTemplates(ctx context.Context, tenant string, opts *WatchOpts) (WatchInterface, error) {
	var (
		localVarHttpMethod = strings.ToUpper("Get")
		localVarPostBody   interface{}
		localVarFileName   string
		localVarFileBytes  []byte
	)

	// create path and map variables
	var localVarPath string
	if len(tenant) > 0 {
		localVarPath = a.client.cfg.BasePath + "/jibuapis/ys.jibudata.com/v1beta1/tenants/{tenant}/templates"
		localVarPath = strings.Replace(localVarPath, "{"+"tenant"+"}", fmt.Sprintf("%v", tenant), -1)
	} else {
		localVarPath = a.client.cfg.BasePath + "/jibuapis/ys.jibudata.com/v1beta1/templates"
	}

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	localVarQueryParams.Add("watch", "true")
	if opts != nil && opts.TimeoutSeconds.IsSet() {
		localVarQueryParams.Add("timeoutSeconds", parameterToString(opts.TimeoutSeconds.Value(), ""))
	}
	if opts != nil && opts.ResourceVersion.IsSet() {
		localVarQueryParams.Add("resourceVersion", parameterToString(opts.ResourceVersion.Value(), ""))
	}
	if opts != nil && opts.AllowWatchBookmarks.IsSet() {
		localVarQueryParams.Add("allowWatchBookmarks", parameterToString(opts.AllowWatchBookmarks.Value(), ""))
	}

	// set Accept header
	localVarHeaderParams["Accept"] = "application/json"
	r, err := a.client.prepareRequest(ctx, localVarPath, localVarHttpMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, localVarFileName, localVarFileBytes)
	if err != nil {
		return nil, err
	}

	localVarHttpResponse, err := a.client.callAPI(r)
	if err != nil {
		return nil, err
	}
	if localVarHttpResponse == nil {
		return nil, fmt.Errorf("response is nil")
	}
	if localVarHttpResponse.StatusCode >= 400 {
		return nil, fmt.Errorf("error response from server: %v", localVarHttpResponse.Status)
	}

	return NewStreamWatcher(localVarHttpResponse.Body, WatchDecoder(BackupTemplateWatchDecoder)), nil
}

func BackupTemplateWatchDecoder(b []byte) (interface{}, error) {
	bt := &V1beta1BackupTemplate{}
	if err := json.Unmarshal(b, bt); err != nil {
		return nil, err
	}
	return *bt, nil
}
