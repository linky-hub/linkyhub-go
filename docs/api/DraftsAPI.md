# \DraftsAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DraftsDiscard**](DraftsAPI.md#DraftsDiscard) | **Delete** /pages/{pageId}/draft | Throw the draft away. The live page is unchanged.
[**DraftsGet**](DraftsAPI.md#DraftsGet) | **Get** /pages/{pageId}/draft | The page’s unpublished draft (theme and blocks). With no draft, the live page, as the starting point for one; exists says which.
[**DraftsPreview**](DraftsAPI.md#DraftsPreview) | **Get** /pages/{pageId}/draft/preview | A signed link that renders the draft (or the live page if there is none) for 24 hours. Anyone with the link can view it; it is never indexed.
[**DraftsPublish**](DraftsAPI.md#DraftsPublish) | **Post** /pages/{pageId}/draft/publish | Copy the draft onto the live page in one step and clear it. The previous live page is saved as a revision (returned), so this can be undone. If the live page changed after the draft was started, answers 409 conflict with details { since, diff } (what changed live) and publishes nothing; send force: true to publish anyway. Does not change whether the page is online: see pages.publish.
[**DraftsRevokePreviews**](DraftsAPI.md#DraftsRevokePreviews) | **Post** /pages/{pageId}/draft/preview/revoke | Revokes every preview link issued so far for this page; links made afterwards work as usual.
[**DraftsSave**](DraftsAPI.md#DraftsSave) | **Put** /pages/{pageId}/draft | Write the draft without touching the live page. Send theme, blocks, profile, seo or any mix; what you omit is kept from the current draft (or the live page). Blocks are the whole ordered list: keep an existing block by sending its id. Profile and seo are merged field by field and set on the live page when the draft is published (same shapes as page-as-code).



## DraftsDiscard

> map[string]interface{} DraftsDiscard(ctx, pageId).IdempotencyKey(idempotencyKey).Execute()

Throw the draft away. The live page is unchanged.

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
	pageId := "pageId_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DraftsAPI.DraftsDiscard(context.Background(), pageId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DraftsAPI.DraftsDiscard``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DraftsDiscard`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `DraftsAPI.DraftsDiscard`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDraftsDiscardRequest struct via the builder pattern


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


## DraftsGet

> map[string]interface{} DraftsGet(ctx, pageId).Execute()

The page’s unpublished draft (theme and blocks). With no draft, the live page, as the starting point for one; exists says which.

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
	pageId := "pageId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DraftsAPI.DraftsGet(context.Background(), pageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DraftsAPI.DraftsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DraftsGet`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `DraftsAPI.DraftsGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDraftsGetRequest struct via the builder pattern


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


## DraftsPreview

> map[string]interface{} DraftsPreview(ctx, pageId).Execute()

A signed link that renders the draft (or the live page if there is none) for 24 hours. Anyone with the link can view it; it is never indexed.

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
	pageId := "pageId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DraftsAPI.DraftsPreview(context.Background(), pageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DraftsAPI.DraftsPreview``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DraftsPreview`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `DraftsAPI.DraftsPreview`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDraftsPreviewRequest struct via the builder pattern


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


## DraftsPublish

> map[string]interface{} DraftsPublish(ctx, pageId).DraftsPublishRequest(draftsPublishRequest).IdempotencyKey(idempotencyKey).Execute()

Copy the draft onto the live page in one step and clear it. The previous live page is saved as a revision (returned), so this can be undone. If the live page changed after the draft was started, answers 409 conflict with details { since, diff } (what changed live) and publishes nothing; send force: true to publish anyway. Does not change whether the page is online: see pages.publish.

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
	pageId := "pageId_example" // string | 
	draftsPublishRequest := *openapiclient.NewDraftsPublishRequest() // DraftsPublishRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DraftsAPI.DraftsPublish(context.Background(), pageId).DraftsPublishRequest(draftsPublishRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DraftsAPI.DraftsPublish``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DraftsPublish`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `DraftsAPI.DraftsPublish`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDraftsPublishRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **draftsPublishRequest** | [**DraftsPublishRequest**](DraftsPublishRequest.md) |  | 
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


## DraftsRevokePreviews

> map[string]interface{} DraftsRevokePreviews(ctx, pageId).IdempotencyKey(idempotencyKey).Execute()

Revokes every preview link issued so far for this page; links made afterwards work as usual.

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
	pageId := "pageId_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DraftsAPI.DraftsRevokePreviews(context.Background(), pageId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DraftsAPI.DraftsRevokePreviews``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DraftsRevokePreviews`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `DraftsAPI.DraftsRevokePreviews`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDraftsRevokePreviewsRequest struct via the builder pattern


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


## DraftsSave

> map[string]interface{} DraftsSave(ctx, pageId).DraftsSaveRequest(draftsSaveRequest).IdempotencyKey(idempotencyKey).Execute()

Write the draft without touching the live page. Send theme, blocks, profile, seo or any mix; what you omit is kept from the current draft (or the live page). Blocks are the whole ordered list: keep an existing block by sending its id. Profile and seo are merged field by field and set on the live page when the draft is published (same shapes as page-as-code).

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
	pageId := "pageId_example" // string | 
	draftsSaveRequest := *openapiclient.NewDraftsSaveRequest() // DraftsSaveRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DraftsAPI.DraftsSave(context.Background(), pageId).DraftsSaveRequest(draftsSaveRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DraftsAPI.DraftsSave``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DraftsSave`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `DraftsAPI.DraftsSave`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDraftsSaveRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **draftsSaveRequest** | [**DraftsSaveRequest**](DraftsSaveRequest.md) |  | 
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

