# \DealsAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DealsCreate**](DealsAPI.md#DealsCreate) | **Post** /deals | Start tracking a brand deal.
[**DealsDelete**](DealsAPI.md#DealsDelete) | **Delete** /deals/{dealId} | Delete a deal. An invoice raised from it stays.
[**DealsGet**](DealsAPI.md#DealsGet) | **Get** /deals/{dealId} | One brand deal with its contact, deliverables and every note.
[**DealsInvoice**](DealsAPI.md#DealsInvoice) | **Post** /deals/{dealId}/invoice | Raise a draft invoice from a deal’s brand, contact, value and deliverables. Once per deal.
[**DealsList**](DealsAPI.md#DealsList) | **Get** /deals | Brand deals, their stage and value.
[**DealsNotesCreate**](DealsAPI.md#DealsNotesCreate) | **Post** /deals/{dealId}/notes | Add a note to a deal.
[**DealsReplace**](DealsAPI.md#DealsReplace) | **Put** /deals/{dealId} | Rewrite a deal’s details. Omitted optional fields are cleared; stage is kept unless sent.
[**DealsUpdate**](DealsAPI.md#DealsUpdate) | **Patch** /deals/{dealId} | Move a deal to another stage.



## DealsCreate

> map[string]interface{} DealsCreate(ctx).DealsCreateRequest(dealsCreateRequest).Execute()

Start tracking a brand deal.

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
	dealsCreateRequest := *openapiclient.NewDealsCreateRequest("BrandName_example") // DealsCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DealsAPI.DealsCreate(context.Background()).DealsCreateRequest(dealsCreateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DealsAPI.DealsCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DealsCreate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `DealsAPI.DealsCreate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDealsCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **dealsCreateRequest** | [**DealsCreateRequest**](DealsCreateRequest.md) |  | 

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


## DealsDelete

> map[string]interface{} DealsDelete(ctx, dealId).Execute()

Delete a deal. An invoice raised from it stays.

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
	dealId := "dealId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DealsAPI.DealsDelete(context.Background(), dealId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DealsAPI.DealsDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DealsDelete`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `DealsAPI.DealsDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**dealId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDealsDeleteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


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


## DealsGet

> map[string]interface{} DealsGet(ctx, dealId).Execute()

One brand deal with its contact, deliverables and every note.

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
	dealId := "dealId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DealsAPI.DealsGet(context.Background(), dealId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DealsAPI.DealsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DealsGet`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `DealsAPI.DealsGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**dealId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDealsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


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


## DealsInvoice

> map[string]interface{} DealsInvoice(ctx, dealId).Execute()

Raise a draft invoice from a deal’s brand, contact, value and deliverables. Once per deal.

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
	dealId := "dealId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DealsAPI.DealsInvoice(context.Background(), dealId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DealsAPI.DealsInvoice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DealsInvoice`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `DealsAPI.DealsInvoice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**dealId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDealsInvoiceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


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


## DealsList

> PagesList200Response DealsList(ctx).Execute()

Brand deals, their stage and value.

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
	resp, r, err := apiClient.DealsAPI.DealsList(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DealsAPI.DealsList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DealsList`: PagesList200Response
	fmt.Fprintf(os.Stdout, "Response from `DealsAPI.DealsList`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiDealsListRequest struct via the builder pattern


### Return type

[**PagesList200Response**](PagesList200Response.md)

### Authorization

[personalKey](../README.md#personalKey), [atlas](../README.md#atlas)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DealsNotesCreate

> map[string]interface{} DealsNotesCreate(ctx, dealId).DealsNotesCreateRequest(dealsNotesCreateRequest).Execute()

Add a note to a deal.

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
	dealId := "dealId_example" // string | 
	dealsNotesCreateRequest := *openapiclient.NewDealsNotesCreateRequest("Note_example") // DealsNotesCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DealsAPI.DealsNotesCreate(context.Background(), dealId).DealsNotesCreateRequest(dealsNotesCreateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DealsAPI.DealsNotesCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DealsNotesCreate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `DealsAPI.DealsNotesCreate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**dealId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDealsNotesCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **dealsNotesCreateRequest** | [**DealsNotesCreateRequest**](DealsNotesCreateRequest.md) |  | 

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


## DealsReplace

> map[string]interface{} DealsReplace(ctx, dealId).DealsReplaceRequest(dealsReplaceRequest).Execute()

Rewrite a deal’s details. Omitted optional fields are cleared; stage is kept unless sent.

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
	dealId := "dealId_example" // string | 
	dealsReplaceRequest := *openapiclient.NewDealsReplaceRequest("BrandName_example") // DealsReplaceRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DealsAPI.DealsReplace(context.Background(), dealId).DealsReplaceRequest(dealsReplaceRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DealsAPI.DealsReplace``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DealsReplace`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `DealsAPI.DealsReplace`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**dealId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDealsReplaceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **dealsReplaceRequest** | [**DealsReplaceRequest**](DealsReplaceRequest.md) |  | 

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


## DealsUpdate

> map[string]interface{} DealsUpdate(ctx, dealId).DealsUpdateRequest(dealsUpdateRequest).Execute()

Move a deal to another stage.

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
	dealId := "dealId_example" // string | 
	dealsUpdateRequest := *openapiclient.NewDealsUpdateRequest("Stage_example") // DealsUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DealsAPI.DealsUpdate(context.Background(), dealId).DealsUpdateRequest(dealsUpdateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DealsAPI.DealsUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DealsUpdate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `DealsAPI.DealsUpdate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**dealId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDealsUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **dealsUpdateRequest** | [**DealsUpdateRequest**](DealsUpdateRequest.md) |  | 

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

