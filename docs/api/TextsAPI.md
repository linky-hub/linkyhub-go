# \TextsAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**TextsCreate**](TextsAPI.md#TextsCreate) | **Post** /texts | Draft a text broadcast to the text list.
[**TextsDelete**](TextsAPI.md#TextsDelete) | **Delete** /texts/{textId} | Delete a text broadcast that has not been sent. Sent ones stay as a record.
[**TextsList**](TextsAPI.md#TextsList) | **Get** /texts | Text broadcasts, newest first (up to 50), with segments and delivery counts.
[**TextsMeasure**](TextsAPI.md#TextsMeasure) | **Post** /texts/measure | How many SMS segments a message takes, before anything is saved.
[**TextsSend**](TextsAPI.md#TextsSend) | **Post** /texts/{textId}/send | Send a drafted text broadcast through Hermetica.
[**TextsSubscribersCreate**](TextsAPI.md#TextsSubscribersCreate) | **Post** /texts/subscribers | Add a phone number to the text list, recording the consent wording the person agreed to.
[**TextsSubscribersList**](TextsAPI.md#TextsSubscribersList) | **Get** /texts/subscribers | The text list, newest first (up to 500), with when and how each person consented.
[**TextsSubscribersOptOut**](TextsAPI.md#TextsSubscribersOptOut) | **Post** /texts/subscribers/opt-out | Stop texting a number. Idempotent; the consent record is kept.



## TextsCreate

> map[string]interface{} TextsCreate(ctx).TextsCreateRequest(textsCreateRequest).IdempotencyKey(idempotencyKey).Execute()

Draft a text broadcast to the text list.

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
	textsCreateRequest := *openapiclient.NewTextsCreateRequest("Body_example") // TextsCreateRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TextsAPI.TextsCreate(context.Background()).TextsCreateRequest(textsCreateRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TextsAPI.TextsCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TextsCreate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `TextsAPI.TextsCreate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTextsCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **textsCreateRequest** | [**TextsCreateRequest**](TextsCreateRequest.md) |  | 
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


## TextsDelete

> map[string]interface{} TextsDelete(ctx, textId).IdempotencyKey(idempotencyKey).Execute()

Delete a text broadcast that has not been sent. Sent ones stay as a record.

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
	textId := "textId_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TextsAPI.TextsDelete(context.Background(), textId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TextsAPI.TextsDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TextsDelete`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `TextsAPI.TextsDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**textId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiTextsDeleteRequest struct via the builder pattern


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


## TextsList

> PagesList200Response TextsList(ctx).Execute()

Text broadcasts, newest first (up to 50), with segments and delivery counts.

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
	resp, r, err := apiClient.TextsAPI.TextsList(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TextsAPI.TextsList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TextsList`: PagesList200Response
	fmt.Fprintf(os.Stdout, "Response from `TextsAPI.TextsList`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiTextsListRequest struct via the builder pattern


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


## TextsMeasure

> map[string]interface{} TextsMeasure(ctx).TextsMeasureRequest(textsMeasureRequest).IdempotencyKey(idempotencyKey).Execute()

How many SMS segments a message takes, before anything is saved.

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
	textsMeasureRequest := *openapiclient.NewTextsMeasureRequest("Body_example") // TextsMeasureRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TextsAPI.TextsMeasure(context.Background()).TextsMeasureRequest(textsMeasureRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TextsAPI.TextsMeasure``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TextsMeasure`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `TextsAPI.TextsMeasure`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTextsMeasureRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **textsMeasureRequest** | [**TextsMeasureRequest**](TextsMeasureRequest.md) |  | 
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


## TextsSend

> map[string]interface{} TextsSend(ctx, textId).IdempotencyKey(idempotencyKey).Execute()

Send a drafted text broadcast through Hermetica.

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
	textId := "textId_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TextsAPI.TextsSend(context.Background(), textId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TextsAPI.TextsSend``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TextsSend`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `TextsAPI.TextsSend`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**textId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiTextsSendRequest struct via the builder pattern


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


## TextsSubscribersCreate

> map[string]interface{} TextsSubscribersCreate(ctx).TextsSubscribersCreateRequest(textsSubscribersCreateRequest).IdempotencyKey(idempotencyKey).Execute()

Add a phone number to the text list, recording the consent wording the person agreed to.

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
	textsSubscribersCreateRequest := *openapiclient.NewTextsSubscribersCreateRequest("Phone_example", "ConsentText_example") // TextsSubscribersCreateRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TextsAPI.TextsSubscribersCreate(context.Background()).TextsSubscribersCreateRequest(textsSubscribersCreateRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TextsAPI.TextsSubscribersCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TextsSubscribersCreate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `TextsAPI.TextsSubscribersCreate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTextsSubscribersCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **textsSubscribersCreateRequest** | [**TextsSubscribersCreateRequest**](TextsSubscribersCreateRequest.md) |  | 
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


## TextsSubscribersList

> PagesList200Response TextsSubscribersList(ctx).Execute()

The text list, newest first (up to 500), with when and how each person consented.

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
	resp, r, err := apiClient.TextsAPI.TextsSubscribersList(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TextsAPI.TextsSubscribersList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TextsSubscribersList`: PagesList200Response
	fmt.Fprintf(os.Stdout, "Response from `TextsAPI.TextsSubscribersList`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiTextsSubscribersListRequest struct via the builder pattern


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


## TextsSubscribersOptOut

> map[string]interface{} TextsSubscribersOptOut(ctx).TextsSubscribersOptOutRequest(textsSubscribersOptOutRequest).IdempotencyKey(idempotencyKey).Execute()

Stop texting a number. Idempotent; the consent record is kept.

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
	textsSubscribersOptOutRequest := *openapiclient.NewTextsSubscribersOptOutRequest("Phone_example") // TextsSubscribersOptOutRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TextsAPI.TextsSubscribersOptOut(context.Background()).TextsSubscribersOptOutRequest(textsSubscribersOptOutRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TextsAPI.TextsSubscribersOptOut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TextsSubscribersOptOut`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `TextsAPI.TextsSubscribersOptOut`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTextsSubscribersOptOutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **textsSubscribersOptOutRequest** | [**TextsSubscribersOptOutRequest**](TextsSubscribersOptOutRequest.md) |  | 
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

