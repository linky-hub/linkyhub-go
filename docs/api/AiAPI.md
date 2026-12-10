# \AiAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AiBio**](AiAPI.md#AiBio) | **Post** /ai/bio | Draft bios, calls to action and improvements. Nothing is saved; apply a bio with profile.update.
[**AiOptimize**](AiAPI.md#AiOptimize) | **Post** /ai/optimize | Review the creator’s page and suggest improvements. Nothing is changed.



## AiBio

> map[string]interface{} AiBio(ctx).AiBioRequest(aiBioRequest).Execute()

Draft bios, calls to action and improvements. Nothing is saved; apply a bio with profile.update.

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
	aiBioRequest := *openapiclient.NewAiBioRequest("Name_example", "Industry_example", "Audience_example", "Tone_example") // AiBioRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AiAPI.AiBio(context.Background()).AiBioRequest(aiBioRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AiAPI.AiBio``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AiBio`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AiAPI.AiBio`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAiBioRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aiBioRequest** | [**AiBioRequest**](AiBioRequest.md) |  | 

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


## AiOptimize

> map[string]interface{} AiOptimize(ctx).Execute()

Review the creator’s page and suggest improvements. Nothing is changed.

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AiAPI.AiOptimize(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AiAPI.AiOptimize``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AiOptimize`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AiAPI.AiOptimize`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiAiOptimizeRequest struct via the builder pattern


### Return type

**map[string]interface{}**

### Authorization

[personalKey](../README.md#personalKey), [atlas](../README.md#atlas)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

