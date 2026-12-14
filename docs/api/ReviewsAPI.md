# \ReviewsAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ReviewsList**](ReviewsAPI.md#ReviewsList) | **Get** /reviews | Buyer reviews, newest first (100 at most). approved&#x3D;false lists those waiting for moderation.
[**ReviewsModerate**](ReviewsAPI.md#ReviewsModerate) | **Post** /reviews/{reviewId} | Approve (shown on the product) or hide a review; delete removes it.



## ReviewsList

> PagesList200Response ReviewsList(ctx).Approved(approved).ProductId(productId).Execute()

Buyer reviews, newest first (100 at most). approved=false lists those waiting for moderation.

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
	approved := "approved_example" // string |  (optional)
	productId := "productId_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReviewsAPI.ReviewsList(context.Background()).Approved(approved).ProductId(productId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReviewsAPI.ReviewsList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReviewsList`: PagesList200Response
	fmt.Fprintf(os.Stdout, "Response from `ReviewsAPI.ReviewsList`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiReviewsListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **approved** | **string** |  | 
 **productId** | **string** |  | 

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


## ReviewsModerate

> map[string]interface{} ReviewsModerate(ctx, reviewId).ReviewsModerateRequest(reviewsModerateRequest).IdempotencyKey(idempotencyKey).Execute()

Approve (shown on the product) or hide a review; delete removes it.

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
	reviewId := "reviewId_example" // string | 
	reviewsModerateRequest := *openapiclient.NewReviewsModerateRequest("Action_example") // ReviewsModerateRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReviewsAPI.ReviewsModerate(context.Background(), reviewId).ReviewsModerateRequest(reviewsModerateRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReviewsAPI.ReviewsModerate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReviewsModerate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `ReviewsAPI.ReviewsModerate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**reviewId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiReviewsModerateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **reviewsModerateRequest** | [**ReviewsModerateRequest**](ReviewsModerateRequest.md) |  | 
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

