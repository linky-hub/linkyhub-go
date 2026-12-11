# \VariantsAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**VariantsCreate**](VariantsAPI.md#VariantsCreate) | **Post** /products/{productId}/variants | Add a size, colour or other option. Buyers must then pick one at checkout.
[**VariantsDelete**](VariantsAPI.md#VariantsDelete) | **Delete** /variants/{variantId} | Delete a variant. Past orders keep their amounts.
[**VariantsInventory**](VariantsAPI.md#VariantsInventory) | **Put** /variants/{variantId}/inventory | Set one variant’s stock; null means untracked.
[**VariantsUpdate**](VariantsAPI.md#VariantsUpdate) | **Patch** /variants/{variantId} | Change a variant’s name, SKU, price, stock, order or availability.



## VariantsCreate

> map[string]interface{} VariantsCreate(ctx, productId).ProductsCreateRequestVariantsInner(productsCreateRequestVariantsInner).IdempotencyKey(idempotencyKey).Execute()

Add a size, colour or other option. Buyers must then pick one at checkout.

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
	productId := "productId_example" // string | 
	productsCreateRequestVariantsInner := *openapiclient.NewProductsCreateRequestVariantsInner("Name_example") // ProductsCreateRequestVariantsInner | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VariantsAPI.VariantsCreate(context.Background(), productId).ProductsCreateRequestVariantsInner(productsCreateRequestVariantsInner).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VariantsAPI.VariantsCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VariantsCreate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `VariantsAPI.VariantsCreate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**productId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVariantsCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **productsCreateRequestVariantsInner** | [**ProductsCreateRequestVariantsInner**](ProductsCreateRequestVariantsInner.md) |  | 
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


## VariantsDelete

> map[string]interface{} VariantsDelete(ctx, variantId).IdempotencyKey(idempotencyKey).Execute()

Delete a variant. Past orders keep their amounts.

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
	variantId := "variantId_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VariantsAPI.VariantsDelete(context.Background(), variantId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VariantsAPI.VariantsDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VariantsDelete`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `VariantsAPI.VariantsDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**variantId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVariantsDeleteRequest struct via the builder pattern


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


## VariantsInventory

> map[string]interface{} VariantsInventory(ctx, variantId).InventorySetRequest(inventorySetRequest).IdempotencyKey(idempotencyKey).Execute()

Set one variant’s stock; null means untracked.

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
	variantId := "variantId_example" // string | 
	inventorySetRequest := *openapiclient.NewInventorySetRequest(NullableInt32(123)) // InventorySetRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VariantsAPI.VariantsInventory(context.Background(), variantId).InventorySetRequest(inventorySetRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VariantsAPI.VariantsInventory``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VariantsInventory`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `VariantsAPI.VariantsInventory`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**variantId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVariantsInventoryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **inventorySetRequest** | [**InventorySetRequest**](InventorySetRequest.md) |  | 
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


## VariantsUpdate

> map[string]interface{} VariantsUpdate(ctx, variantId).VariantsUpdateRequest(variantsUpdateRequest).IdempotencyKey(idempotencyKey).Execute()

Change a variant’s name, SKU, price, stock, order or availability.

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
	variantId := "variantId_example" // string | 
	variantsUpdateRequest := *openapiclient.NewVariantsUpdateRequest() // VariantsUpdateRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VariantsAPI.VariantsUpdate(context.Background(), variantId).VariantsUpdateRequest(variantsUpdateRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VariantsAPI.VariantsUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VariantsUpdate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `VariantsAPI.VariantsUpdate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**variantId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVariantsUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **variantsUpdateRequest** | [**VariantsUpdateRequest**](VariantsUpdateRequest.md) |  | 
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

