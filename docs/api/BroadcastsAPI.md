# \BroadcastsAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**BroadcastsCancel**](BroadcastsAPI.md#BroadcastsCancel) | **Post** /broadcasts/{broadcastId}/cancel | Stop a broadcast that has not started going out.
[**BroadcastsCreate**](BroadcastsAPI.md#BroadcastsCreate) | **Post** /broadcasts | Draft an email to the creator’s subscribers. Nothing is sent until it is scheduled.
[**BroadcastsGet**](BroadcastsAPI.md#BroadcastsGet) | **Get** /broadcasts/{broadcastId} | One email broadcast with its message and delivery counts.
[**BroadcastsList**](BroadcastsAPI.md#BroadcastsList) | **Get** /broadcasts | Email broadcasts, newest first, with delivery counts.
[**BroadcastsSchedule**](BroadcastsAPI.md#BroadcastsSchedule) | **Post** /broadcasts/{broadcastId}/schedule | Send a broadcast now, or at a time. It goes to every subscribed address.
[**BroadcastsTest**](BroadcastsAPI.md#BroadcastsTest) | **Post** /broadcasts/{broadcastId}/test | Email a broadcast to the creator’s own address only, marked as a test.
[**BroadcastsUpdate**](BroadcastsAPI.md#BroadcastsUpdate) | **Patch** /broadcasts/{broadcastId} | Rewrite a draft broadcast. Cancel a scheduled one first, as the dashboard does.



## BroadcastsCancel

> map[string]interface{} BroadcastsCancel(ctx, broadcastId).IdempotencyKey(idempotencyKey).Execute()

Stop a broadcast that has not started going out.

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
	broadcastId := "broadcastId_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BroadcastsAPI.BroadcastsCancel(context.Background(), broadcastId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BroadcastsAPI.BroadcastsCancel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BroadcastsCancel`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `BroadcastsAPI.BroadcastsCancel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**broadcastId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiBroadcastsCancelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** | A unique key per action (a UUID). A retry with the same key returns the first response (header &#x60;idempotent-replayed: true&#x60;) instead of running again; with a different request, a 409. Kept 24 hours. | 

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


## BroadcastsCreate

> map[string]interface{} BroadcastsCreate(ctx).BroadcastsCreateRequest(broadcastsCreateRequest).IdempotencyKey(idempotencyKey).Execute()

Draft an email to the creator’s subscribers. Nothing is sent until it is scheduled.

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
	broadcastsCreateRequest := *openapiclient.NewBroadcastsCreateRequest("Subject_example", "BodyText_example") // BroadcastsCreateRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BroadcastsAPI.BroadcastsCreate(context.Background()).BroadcastsCreateRequest(broadcastsCreateRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BroadcastsAPI.BroadcastsCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BroadcastsCreate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `BroadcastsAPI.BroadcastsCreate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiBroadcastsCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **broadcastsCreateRequest** | [**BroadcastsCreateRequest**](BroadcastsCreateRequest.md) |  | 
 **idempotencyKey** | **string** | A unique key per action (a UUID). A retry with the same key returns the first response (header &#x60;idempotent-replayed: true&#x60;) instead of running again; with a different request, a 409. Kept 24 hours. | 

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


## BroadcastsGet

> map[string]interface{} BroadcastsGet(ctx, broadcastId).Execute()

One email broadcast with its message and delivery counts.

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
	broadcastId := "broadcastId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BroadcastsAPI.BroadcastsGet(context.Background(), broadcastId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BroadcastsAPI.BroadcastsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BroadcastsGet`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `BroadcastsAPI.BroadcastsGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**broadcastId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiBroadcastsGetRequest struct via the builder pattern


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


## BroadcastsList

> PagesList200Response BroadcastsList(ctx).Execute()

Email broadcasts, newest first, with delivery counts.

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
	resp, r, err := apiClient.BroadcastsAPI.BroadcastsList(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BroadcastsAPI.BroadcastsList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BroadcastsList`: PagesList200Response
	fmt.Fprintf(os.Stdout, "Response from `BroadcastsAPI.BroadcastsList`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiBroadcastsListRequest struct via the builder pattern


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


## BroadcastsSchedule

> map[string]interface{} BroadcastsSchedule(ctx, broadcastId).BroadcastsScheduleRequest(broadcastsScheduleRequest).IdempotencyKey(idempotencyKey).Execute()

Send a broadcast now, or at a time. It goes to every subscribed address.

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
	broadcastId := "broadcastId_example" // string | 
	broadcastsScheduleRequest := *openapiclient.NewBroadcastsScheduleRequest() // BroadcastsScheduleRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BroadcastsAPI.BroadcastsSchedule(context.Background(), broadcastId).BroadcastsScheduleRequest(broadcastsScheduleRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BroadcastsAPI.BroadcastsSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BroadcastsSchedule`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `BroadcastsAPI.BroadcastsSchedule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**broadcastId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiBroadcastsScheduleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **broadcastsScheduleRequest** | [**BroadcastsScheduleRequest**](BroadcastsScheduleRequest.md) |  | 
 **idempotencyKey** | **string** | A unique key per action (a UUID). A retry with the same key returns the first response (header &#x60;idempotent-replayed: true&#x60;) instead of running again; with a different request, a 409. Kept 24 hours. | 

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


## BroadcastsTest

> map[string]interface{} BroadcastsTest(ctx, broadcastId).IdempotencyKey(idempotencyKey).Execute()

Email a broadcast to the creator’s own address only, marked as a test.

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
	broadcastId := "broadcastId_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BroadcastsAPI.BroadcastsTest(context.Background(), broadcastId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BroadcastsAPI.BroadcastsTest``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BroadcastsTest`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `BroadcastsAPI.BroadcastsTest`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**broadcastId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiBroadcastsTestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** | A unique key per action (a UUID). A retry with the same key returns the first response (header &#x60;idempotent-replayed: true&#x60;) instead of running again; with a different request, a 409. Kept 24 hours. | 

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


## BroadcastsUpdate

> map[string]interface{} BroadcastsUpdate(ctx, broadcastId).BroadcastsUpdateRequest(broadcastsUpdateRequest).IdempotencyKey(idempotencyKey).Execute()

Rewrite a draft broadcast. Cancel a scheduled one first, as the dashboard does.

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
	broadcastId := "broadcastId_example" // string | 
	broadcastsUpdateRequest := *openapiclient.NewBroadcastsUpdateRequest() // BroadcastsUpdateRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BroadcastsAPI.BroadcastsUpdate(context.Background(), broadcastId).BroadcastsUpdateRequest(broadcastsUpdateRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BroadcastsAPI.BroadcastsUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BroadcastsUpdate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `BroadcastsAPI.BroadcastsUpdate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**broadcastId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiBroadcastsUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **broadcastsUpdateRequest** | [**BroadcastsUpdateRequest**](BroadcastsUpdateRequest.md) |  | 
 **idempotencyKey** | **string** | A unique key per action (a UUID). A retry with the same key returns the first response (header &#x60;idempotent-replayed: true&#x60;) instead of running again; with a different request, a 409. Kept 24 hours. | 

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

