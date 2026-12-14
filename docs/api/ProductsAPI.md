# \ProductsAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ProductsCreate**](ProductsAPI.md#ProductsCreate) | **Post** /products | Create a product, and the block that sells it, with optional images and variants. Live immediately. An optional Idempotency-Key header makes a retry return the first product (kept 24 hours).
[**ProductsDelete**](ProductsAPI.md#ProductsDelete) | **Delete** /products/{productId} | Delete a product that has never sold, and its block. Sold products can only be deactivated.
[**ProductsFilesAdd**](ProductsAPI.md#ProductsFilesAdd) | **Post** /products/{productId}/files | Attach a file buyers receive after paying (multipart, part \&quot;file\&quot;; ≤500 MB).
[**ProductsFilesDelete**](ProductsAPI.md#ProductsFilesDelete) | **Delete** /products/{productId}/files/{assetId} | Remove a delivered file. Buyers who already downloaded it keep their copy.
[**ProductsGet**](ProductsAPI.md#ProductsGet) | **Get** /products/{productId} | One product in full, with its images and variants.
[**ProductsList**](ProductsAPI.md#ProductsList) | **Get** /products | Products, newest first, with prices, images, variants, stock and sales. Paginated.
[**ProductsMakeCourse**](ProductsAPI.md#ProductsMakeCourse) | **Post** /products/{productId}/course | Turn a product into a course, so buyers get its lessons.
[**ProductsUpdate**](ProductsAPI.md#ProductsUpdate) | **Patch** /products/{productId} | Change a product. Only the fields sent change; images replace the whole gallery.



## ProductsCreate

> ProductsList200ResponseDataInner ProductsCreate(ctx).ProductsCreateRequest(productsCreateRequest).IdempotencyKey(idempotencyKey).Execute()

Create a product, and the block that sells it, with optional images and variants. Live immediately. An optional Idempotency-Key header makes a retry return the first product (kept 24 hours).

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
	productsCreateRequest := *openapiclient.NewProductsCreateRequest("Name_example", int32(123)) // ProductsCreateRequest | 
	idempotencyKey := "idempotencyKey_example" // string | Repeating it within 24 hours returns the first product; with a different body, a 409. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProductsAPI.ProductsCreate(context.Background()).ProductsCreateRequest(productsCreateRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProductsAPI.ProductsCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ProductsCreate`: ProductsList200ResponseDataInner
	fmt.Fprintf(os.Stdout, "Response from `ProductsAPI.ProductsCreate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiProductsCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **productsCreateRequest** | [**ProductsCreateRequest**](ProductsCreateRequest.md) |  | 
 **idempotencyKey** | **string** | Repeating it within 24 hours returns the first product; with a different body, a 409. | 

### Return type

[**ProductsList200ResponseDataInner**](ProductsList200ResponseDataInner.md)

### Authorization

[personalKey](../README.md#personalKey), [atlas](../README.md#atlas)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ProductsDelete

> map[string]interface{} ProductsDelete(ctx, productId).IdempotencyKey(idempotencyKey).Execute()

Delete a product that has never sold, and its block. Sold products can only be deactivated.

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
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProductsAPI.ProductsDelete(context.Background(), productId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProductsAPI.ProductsDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ProductsDelete`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `ProductsAPI.ProductsDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**productId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiProductsDeleteRequest struct via the builder pattern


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


## ProductsFilesAdd

> map[string]interface{} ProductsFilesAdd(ctx, productId).File(file).IdempotencyKey(idempotencyKey).Execute()

Attach a file buyers receive after paying (multipart, part \"file\"; ≤500 MB).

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
	file := "file_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProductsAPI.ProductsFilesAdd(context.Background(), productId).File(file).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProductsAPI.ProductsFilesAdd``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ProductsFilesAdd`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `ProductsAPI.ProductsFilesAdd`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**productId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiProductsFilesAddRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **file** | **string** |  | 
 **idempotencyKey** | **string** | A unique key per action (a UUID). A retry with the same key returns the first response (header &#x60;idempotent-replayed: true&#x60;) instead of running again; with a different request, a 409. Kept 24 hours. | 

### Return type

**map[string]interface{}**

### Authorization

[personalKey](../README.md#personalKey), [atlas](../README.md#atlas)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ProductsFilesDelete

> map[string]interface{} ProductsFilesDelete(ctx, productId, assetId).IdempotencyKey(idempotencyKey).Execute()

Remove a delivered file. Buyers who already downloaded it keep their copy.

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
	assetId := "assetId_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProductsAPI.ProductsFilesDelete(context.Background(), productId, assetId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProductsAPI.ProductsFilesDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ProductsFilesDelete`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `ProductsAPI.ProductsFilesDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**productId** | **string** |  | 
**assetId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiProductsFilesDeleteRequest struct via the builder pattern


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


## ProductsGet

> ProductsList200ResponseDataInner ProductsGet(ctx, productId).Execute()

One product in full, with its images and variants.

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProductsAPI.ProductsGet(context.Background(), productId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProductsAPI.ProductsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ProductsGet`: ProductsList200ResponseDataInner
	fmt.Fprintf(os.Stdout, "Response from `ProductsAPI.ProductsGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**productId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiProductsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ProductsList200ResponseDataInner**](ProductsList200ResponseDataInner.md)

### Authorization

[personalKey](../README.md#personalKey), [atlas](../README.md#atlas)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ProductsList

> ProductsList200Response ProductsList(ctx).Limit(limit).Cursor(cursor).UpdatedSince(updatedSince).ExternalId(externalId).Execute()

Products, newest first, with prices, images, variants, stock and sales. Paginated.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID/api"
)

func main() {
	limit := int32(56) // int32 |  (optional)
	cursor := "cursor_example" // string |  (optional)
	updatedSince := time.Now() // time.Time |  (optional)
	externalId := "externalId_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProductsAPI.ProductsList(context.Background()).Limit(limit).Cursor(cursor).UpdatedSince(updatedSince).ExternalId(externalId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProductsAPI.ProductsList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ProductsList`: ProductsList200Response
	fmt.Fprintf(os.Stdout, "Response from `ProductsAPI.ProductsList`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiProductsListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** |  | 
 **cursor** | **string** |  | 
 **updatedSince** | **time.Time** |  | 
 **externalId** | **string** |  | 

### Return type

[**ProductsList200Response**](ProductsList200Response.md)

### Authorization

[personalKey](../README.md#personalKey), [atlas](../README.md#atlas)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ProductsMakeCourse

> map[string]interface{} ProductsMakeCourse(ctx, productId).IdempotencyKey(idempotencyKey).Execute()

Turn a product into a course, so buyers get its lessons.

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
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProductsAPI.ProductsMakeCourse(context.Background(), productId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProductsAPI.ProductsMakeCourse``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ProductsMakeCourse`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `ProductsAPI.ProductsMakeCourse`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**productId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiProductsMakeCourseRequest struct via the builder pattern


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


## ProductsUpdate

> ProductsList200ResponseDataInner ProductsUpdate(ctx, productId).ProductsUpdateRequest(productsUpdateRequest).IdempotencyKey(idempotencyKey).Execute()

Change a product. Only the fields sent change; images replace the whole gallery.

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
	productsUpdateRequest := *openapiclient.NewProductsUpdateRequest() // ProductsUpdateRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProductsAPI.ProductsUpdate(context.Background(), productId).ProductsUpdateRequest(productsUpdateRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProductsAPI.ProductsUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ProductsUpdate`: ProductsList200ResponseDataInner
	fmt.Fprintf(os.Stdout, "Response from `ProductsAPI.ProductsUpdate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**productId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiProductsUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **productsUpdateRequest** | [**ProductsUpdateRequest**](ProductsUpdateRequest.md) |  | 
 **idempotencyKey** | **string** | A unique key per action (a UUID). A retry with the same key returns the first response (header &#x60;idempotent-replayed: true&#x60;) instead of running again; with a different request, a 409. Kept 24 hours. | 

### Return type

[**ProductsList200ResponseDataInner**](ProductsList200ResponseDataInner.md)

### Authorization

[personalKey](../README.md#personalKey), [atlas](../README.md#atlas)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

