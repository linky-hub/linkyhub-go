# \FormsAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**FormsList**](FormsAPI.md#FormsList) | **Get** /forms | FORM blocks on the creator’s pages, each with its number of saved answers.
[**FormsSubmissionsAnswer**](FormsAPI.md#FormsSubmissionsAnswer) | **Post** /form-submissions/{submissionId}/answer | Answer a question sent through an ASK block. Emails the asker the first time when the block has emailAnswers on; public shows it under the block when publishAnswers is on. Answering a paid question (paid.enabled) stops its auto-refund clock.
[**FormsSubmissionsDelete**](FormsAPI.md#FormsSubmissionsDelete) | **Delete** /form-submissions/{submissionId} | Delete one saved form answer.
[**FormsSubmissionsList**](FormsAPI.md#FormsSubmissionsList) | **Get** /forms/{blockId}/submissions | Answers saved by a FORM block, newest first. data holds each answer keyed by field label.



## FormsList

> PagesList200Response FormsList(ctx).Execute()

FORM blocks on the creator’s pages, each with its number of saved answers.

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
	resp, r, err := apiClient.FormsAPI.FormsList(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FormsAPI.FormsList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `FormsList`: PagesList200Response
	fmt.Fprintf(os.Stdout, "Response from `FormsAPI.FormsList`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiFormsListRequest struct via the builder pattern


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


## FormsSubmissionsAnswer

> map[string]interface{} FormsSubmissionsAnswer(ctx, submissionId).FormsSubmissionsAnswerRequest(formsSubmissionsAnswerRequest).IdempotencyKey(idempotencyKey).Execute()

Answer a question sent through an ASK block. Emails the asker the first time when the block has emailAnswers on; public shows it under the block when publishAnswers is on. Answering a paid question (paid.enabled) stops its auto-refund clock.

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
	submissionId := "submissionId_example" // string | 
	formsSubmissionsAnswerRequest := *openapiclient.NewFormsSubmissionsAnswerRequest("Answer_example") // FormsSubmissionsAnswerRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FormsAPI.FormsSubmissionsAnswer(context.Background(), submissionId).FormsSubmissionsAnswerRequest(formsSubmissionsAnswerRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FormsAPI.FormsSubmissionsAnswer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `FormsSubmissionsAnswer`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `FormsAPI.FormsSubmissionsAnswer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**submissionId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiFormsSubmissionsAnswerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **formsSubmissionsAnswerRequest** | [**FormsSubmissionsAnswerRequest**](FormsSubmissionsAnswerRequest.md) |  | 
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


## FormsSubmissionsDelete

> map[string]interface{} FormsSubmissionsDelete(ctx, submissionId).IdempotencyKey(idempotencyKey).Execute()

Delete one saved form answer.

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
	submissionId := "submissionId_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FormsAPI.FormsSubmissionsDelete(context.Background(), submissionId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FormsAPI.FormsSubmissionsDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `FormsSubmissionsDelete`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `FormsAPI.FormsSubmissionsDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**submissionId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiFormsSubmissionsDeleteRequest struct via the builder pattern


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


## FormsSubmissionsList

> PagesList200Response FormsSubmissionsList(ctx, blockId).Limit(limit).Cursor(cursor).Execute()

Answers saved by a FORM block, newest first. data holds each answer keyed by field label.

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
	blockId := "blockId_example" // string | 
	limit := int32(56) // int32 |  (optional)
	cursor := "cursor_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FormsAPI.FormsSubmissionsList(context.Background(), blockId).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FormsAPI.FormsSubmissionsList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `FormsSubmissionsList`: PagesList200Response
	fmt.Fprintf(os.Stdout, "Response from `FormsAPI.FormsSubmissionsList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**blockId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiFormsSubmissionsListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **limit** | **int32** |  | 
 **cursor** | **string** |  | 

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

