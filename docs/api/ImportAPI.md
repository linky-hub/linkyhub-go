# \ImportAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ImportApply**](ImportAPI.md#ImportApply) | **Post** /import | Add reviewed links to the page as link blocks; replaceExisting first deletes every link block.
[**ImportPreview**](ImportAPI.md#ImportPreview) | **Post** /import/preview | Read the links off a public Linktree, Beacons or bio.link page. Writes nothing.



## ImportApply

> map[string]interface{} ImportApply(ctx).ImportApplyRequest(importApplyRequest).Execute()

Add reviewed links to the page as link blocks; replaceExisting first deletes every link block.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID/api"
)

func main() {
	importApplyRequest := *openapiclient.NewImportApplyRequest([]openapiclient.ImportApplyRequestLinksInner{*openapiclient.NewImportApplyRequestLinksInner("Title_example", "Url_example")}, false) // ImportApplyRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ImportAPI.ImportApply(context.Background()).ImportApplyRequest(importApplyRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ImportAPI.ImportApply``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ImportApply`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `ImportAPI.ImportApply`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiImportApplyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **importApplyRequest** | [**ImportApplyRequest**](ImportApplyRequest.md) |  | 

### Return type

**map[string]interface{}**

### Authorization

[personalKey](../README.md#personalKey), [atlas](../README.md#atlas)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ImportPreview

> map[string]interface{} ImportPreview(ctx).ImportPreviewRequest(importPreviewRequest).Execute()

Read the links off a public Linktree, Beacons or bio.link page. Writes nothing.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID/api"
)

func main() {
	importPreviewRequest := *openapiclient.NewImportPreviewRequest("Url_example") // ImportPreviewRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ImportAPI.ImportPreview(context.Background()).ImportPreviewRequest(importPreviewRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ImportAPI.ImportPreview``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ImportPreview`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `ImportAPI.ImportPreview`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiImportPreviewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **importPreviewRequest** | [**ImportPreviewRequest**](ImportPreviewRequest.md) |  | 

### Return type

**map[string]interface{}**

### Authorization

[personalKey](../README.md#personalKey), [atlas](../README.md#atlas)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

