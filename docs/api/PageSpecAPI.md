# \PageSpecAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PageSpecSchema**](PageSpecAPI.md#PageSpecSchema) | **Get** /page-spec/schema | The page spec format (page-as-code) as JSON Schema: what pages.plan and pages.apply take and pages.export returns.



## PageSpecSchema

> map[string]interface{} PageSpecSchema(ctx).Execute()

The page spec format (page-as-code) as JSON Schema: what pages.plan and pages.apply take and pages.export returns.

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
	resp, r, err := apiClient.PageSpecAPI.PageSpecSchema(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PageSpecAPI.PageSpecSchema``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageSpecSchema`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PageSpecAPI.PageSpecSchema`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiPageSpecSchemaRequest struct via the builder pattern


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

