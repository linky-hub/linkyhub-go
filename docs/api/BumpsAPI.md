# \BumpsAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**BumpsCreate**](BumpsAPI.md#BumpsCreate) | **Post** /bumps | Offer one of the creator’s products as a checkout add-on.
[**BumpsDelete**](BumpsAPI.md#BumpsDelete) | **Delete** /bumps/{bumpId} | Delete an order bump.
[**BumpsList**](BumpsAPI.md#BumpsList) | **Get** /bumps | Order bumps: discounted add-ons offered at checkout.
[**BumpsUpdate**](BumpsAPI.md#BumpsUpdate) | **Patch** /bumps/{bumpId} | Switch an order bump on or off.



## BumpsCreate

> map[string]interface{} BumpsCreate(ctx).BumpsCreateRequest(bumpsCreateRequest).Execute()

Offer one of the creator’s products as a checkout add-on.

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
	bumpsCreateRequest := *openapiclient.NewBumpsCreateRequest("ProductId_example", "Headline_example", int32(123)) // BumpsCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BumpsAPI.BumpsCreate(context.Background()).BumpsCreateRequest(bumpsCreateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BumpsAPI.BumpsCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BumpsCreate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `BumpsAPI.BumpsCreate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiBumpsCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **bumpsCreateRequest** | [**BumpsCreateRequest**](BumpsCreateRequest.md) |  | 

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


## BumpsDelete

> map[string]interface{} BumpsDelete(ctx, bumpId).Execute()

Delete an order bump.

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
	bumpId := "bumpId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BumpsAPI.BumpsDelete(context.Background(), bumpId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BumpsAPI.BumpsDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BumpsDelete`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `BumpsAPI.BumpsDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**bumpId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiBumpsDeleteRequest struct via the builder pattern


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


## BumpsList

> PagesList200Response BumpsList(ctx).Execute()

Order bumps: discounted add-ons offered at checkout.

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
	resp, r, err := apiClient.BumpsAPI.BumpsList(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BumpsAPI.BumpsList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BumpsList`: PagesList200Response
	fmt.Fprintf(os.Stdout, "Response from `BumpsAPI.BumpsList`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiBumpsListRequest struct via the builder pattern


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


## BumpsUpdate

> map[string]interface{} BumpsUpdate(ctx, bumpId).DiscountsUpdateRequest(discountsUpdateRequest).Execute()

Switch an order bump on or off.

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
	bumpId := "bumpId_example" // string | 
	discountsUpdateRequest := *openapiclient.NewDiscountsUpdateRequest(false) // DiscountsUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BumpsAPI.BumpsUpdate(context.Background(), bumpId).DiscountsUpdateRequest(discountsUpdateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BumpsAPI.BumpsUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BumpsUpdate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `BumpsAPI.BumpsUpdate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**bumpId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiBumpsUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **discountsUpdateRequest** | [**DiscountsUpdateRequest**](DiscountsUpdateRequest.md) |  | 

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

