# \AffiliatesAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AffiliatesList**](AffiliatesAPI.md#AffiliatesList) | **Get** /affiliates | People promoting the creator, their sales and what they are owed.
[**AffiliatesMarkPaid**](AffiliatesAPI.md#AffiliatesMarkPaid) | **Post** /affiliates/{affiliateId}/mark-paid | Record that what an affiliate is owed has been paid. A bookkeeping mark; no money moves.
[**AffiliatesProgramGet**](AffiliatesAPI.md#AffiliatesProgramGet) | **Get** /affiliates/program | The creator’s affiliate programme terms, or null if they have never run one.
[**AffiliatesProgramSet**](AffiliatesAPI.md#AffiliatesProgramSet) | **Put** /affiliates/program | Start, change or pause the affiliate programme. Past sales keep the rate they earned at.
[**AffiliatesUpdate**](AffiliatesAPI.md#AffiliatesUpdate) | **Patch** /affiliates/{affiliateId} | Approve, reject or suspend an affiliate.



## AffiliatesList

> PagesList200Response AffiliatesList(ctx).Execute()

People promoting the creator, their sales and what they are owed.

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
	resp, r, err := apiClient.AffiliatesAPI.AffiliatesList(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AffiliatesAPI.AffiliatesList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AffiliatesList`: PagesList200Response
	fmt.Fprintf(os.Stdout, "Response from `AffiliatesAPI.AffiliatesList`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiAffiliatesListRequest struct via the builder pattern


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


## AffiliatesMarkPaid

> map[string]interface{} AffiliatesMarkPaid(ctx, affiliateId).IdempotencyKey(idempotencyKey).Execute()

Record that what an affiliate is owed has been paid. A bookkeeping mark; no money moves.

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
	affiliateId := "affiliateId_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AffiliatesAPI.AffiliatesMarkPaid(context.Background(), affiliateId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AffiliatesAPI.AffiliatesMarkPaid``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AffiliatesMarkPaid`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AffiliatesAPI.AffiliatesMarkPaid`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**affiliateId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiAffiliatesMarkPaidRequest struct via the builder pattern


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


## AffiliatesProgramGet

> map[string]interface{} AffiliatesProgramGet(ctx).Execute()

The creator’s affiliate programme terms, or null if they have never run one.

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
	resp, r, err := apiClient.AffiliatesAPI.AffiliatesProgramGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AffiliatesAPI.AffiliatesProgramGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AffiliatesProgramGet`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AffiliatesAPI.AffiliatesProgramGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiAffiliatesProgramGetRequest struct via the builder pattern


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


## AffiliatesProgramSet

> map[string]interface{} AffiliatesProgramSet(ctx).AffiliatesProgramSetRequest(affiliatesProgramSetRequest).IdempotencyKey(idempotencyKey).Execute()

Start, change or pause the affiliate programme. Past sales keep the rate they earned at.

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
	affiliatesProgramSetRequest := *openapiclient.NewAffiliatesProgramSetRequest(int32(123), int32(123), false, false) // AffiliatesProgramSetRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AffiliatesAPI.AffiliatesProgramSet(context.Background()).AffiliatesProgramSetRequest(affiliatesProgramSetRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AffiliatesAPI.AffiliatesProgramSet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AffiliatesProgramSet`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AffiliatesAPI.AffiliatesProgramSet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAffiliatesProgramSetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **affiliatesProgramSetRequest** | [**AffiliatesProgramSetRequest**](AffiliatesProgramSetRequest.md) |  | 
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


## AffiliatesUpdate

> map[string]interface{} AffiliatesUpdate(ctx, affiliateId).AffiliatesUpdateRequest(affiliatesUpdateRequest).IdempotencyKey(idempotencyKey).Execute()

Approve, reject or suspend an affiliate.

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
	affiliateId := "affiliateId_example" // string | 
	affiliatesUpdateRequest := *openapiclient.NewAffiliatesUpdateRequest("Status_example") // AffiliatesUpdateRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AffiliatesAPI.AffiliatesUpdate(context.Background(), affiliateId).AffiliatesUpdateRequest(affiliatesUpdateRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AffiliatesAPI.AffiliatesUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AffiliatesUpdate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AffiliatesAPI.AffiliatesUpdate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**affiliateId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiAffiliatesUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **affiliatesUpdateRequest** | [**AffiliatesUpdateRequest**](AffiliatesUpdateRequest.md) |  | 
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

