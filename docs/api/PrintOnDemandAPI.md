# \PrintOnDemandAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PrintOnDemandConnect**](PrintOnDemandAPI.md#PrintOnDemandConnect) | **Put** /print-on-demand | Connect Printful or Printify with the provider’s API key, then call printOnDemand.sync.
[**PrintOnDemandDisconnect**](PrintOnDemandAPI.md#PrintOnDemandDisconnect) | **Delete** /print-on-demand | Disconnect the print provider and delete the products it created.
[**PrintOnDemandGet**](PrintOnDemandAPI.md#PrintOnDemandGet) | **Get** /print-on-demand | The connected print provider, if any, and how its last sync went. Never the API key.
[**PrintOnDemandSync**](PrintOnDemandAPI.md#PrintOnDemandSync) | **Post** /print-on-demand/sync | Pull the print provider’s catalogue into products, updating ones already synced.



## PrintOnDemandConnect

> map[string]interface{} PrintOnDemandConnect(ctx).PrintOnDemandConnectRequest(printOnDemandConnectRequest).IdempotencyKey(idempotencyKey).Execute()

Connect Printful or Printify with the provider’s API key, then call printOnDemand.sync.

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
	printOnDemandConnectRequest := *openapiclient.NewPrintOnDemandConnectRequest("Provider_example", "ApiKey_example") // PrintOnDemandConnectRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PrintOnDemandAPI.PrintOnDemandConnect(context.Background()).PrintOnDemandConnectRequest(printOnDemandConnectRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrintOnDemandAPI.PrintOnDemandConnect``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrintOnDemandConnect`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PrintOnDemandAPI.PrintOnDemandConnect`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPrintOnDemandConnectRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **printOnDemandConnectRequest** | [**PrintOnDemandConnectRequest**](PrintOnDemandConnectRequest.md) |  | 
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


## PrintOnDemandDisconnect

> map[string]interface{} PrintOnDemandDisconnect(ctx).IdempotencyKey(idempotencyKey).Execute()

Disconnect the print provider and delete the products it created.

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
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PrintOnDemandAPI.PrintOnDemandDisconnect(context.Background()).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrintOnDemandAPI.PrintOnDemandDisconnect``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrintOnDemandDisconnect`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PrintOnDemandAPI.PrintOnDemandDisconnect`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPrintOnDemandDisconnectRequest struct via the builder pattern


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


## PrintOnDemandGet

> map[string]interface{} PrintOnDemandGet(ctx).Execute()

The connected print provider, if any, and how its last sync went. Never the API key.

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
	resp, r, err := apiClient.PrintOnDemandAPI.PrintOnDemandGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrintOnDemandAPI.PrintOnDemandGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrintOnDemandGet`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PrintOnDemandAPI.PrintOnDemandGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiPrintOnDemandGetRequest struct via the builder pattern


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


## PrintOnDemandSync

> map[string]interface{} PrintOnDemandSync(ctx).IdempotencyKey(idempotencyKey).Execute()

Pull the print provider’s catalogue into products, updating ones already synced.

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
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PrintOnDemandAPI.PrintOnDemandSync(context.Background()).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrintOnDemandAPI.PrintOnDemandSync``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrintOnDemandSync`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PrintOnDemandAPI.PrintOnDemandSync`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPrintOnDemandSyncRequest struct via the builder pattern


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

