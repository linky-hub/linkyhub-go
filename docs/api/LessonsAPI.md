# \LessonsAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**LessonsCreate**](LessonsAPI.md#LessonsCreate) | **Post** /products/{productId}/lessons | Add a lesson at the end. A digital download becomes a course.
[**LessonsDelete**](LessonsAPI.md#LessonsDelete) | **Delete** /lessons/{lessonId} | Delete a lesson.
[**LessonsList**](LessonsAPI.md#LessonsList) | **Get** /products/{productId}/lessons | A course’s lessons, in order.
[**LessonsMove**](LessonsAPI.md#LessonsMove) | **Post** /lessons/{lessonId}/move | Move a lesson between two others of the same course (null for either end).
[**LessonsUpdate**](LessonsAPI.md#LessonsUpdate) | **Patch** /lessons/{lessonId} | Change a lesson. Only the fields sent change; null clears body or video.



## LessonsCreate

> map[string]interface{} LessonsCreate(ctx, productId).LessonsCreateRequest(lessonsCreateRequest).Execute()

Add a lesson at the end. A digital download becomes a course.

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
	lessonsCreateRequest := *openapiclient.NewLessonsCreateRequest("Title_example") // LessonsCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LessonsAPI.LessonsCreate(context.Background(), productId).LessonsCreateRequest(lessonsCreateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LessonsAPI.LessonsCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `LessonsCreate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `LessonsAPI.LessonsCreate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**productId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiLessonsCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **lessonsCreateRequest** | [**LessonsCreateRequest**](LessonsCreateRequest.md) |  | 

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


## LessonsDelete

> map[string]interface{} LessonsDelete(ctx, lessonId).Execute()

Delete a lesson.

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
	lessonId := "lessonId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LessonsAPI.LessonsDelete(context.Background(), lessonId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LessonsAPI.LessonsDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `LessonsDelete`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `LessonsAPI.LessonsDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**lessonId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiLessonsDeleteRequest struct via the builder pattern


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


## LessonsList

> PagesList200Response LessonsList(ctx, productId).Execute()

A course’s lessons, in order.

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
	resp, r, err := apiClient.LessonsAPI.LessonsList(context.Background(), productId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LessonsAPI.LessonsList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `LessonsList`: PagesList200Response
	fmt.Fprintf(os.Stdout, "Response from `LessonsAPI.LessonsList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**productId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiLessonsListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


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


## LessonsMove

> map[string]interface{} LessonsMove(ctx, lessonId).LessonsMoveRequest(lessonsMoveRequest).Execute()

Move a lesson between two others of the same course (null for either end).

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
	lessonId := "lessonId_example" // string | 
	lessonsMoveRequest := *openapiclient.NewLessonsMoveRequest("BeforeId_example", "AfterId_example") // LessonsMoveRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LessonsAPI.LessonsMove(context.Background(), lessonId).LessonsMoveRequest(lessonsMoveRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LessonsAPI.LessonsMove``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `LessonsMove`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `LessonsAPI.LessonsMove`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**lessonId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiLessonsMoveRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **lessonsMoveRequest** | [**LessonsMoveRequest**](LessonsMoveRequest.md) |  | 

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


## LessonsUpdate

> map[string]interface{} LessonsUpdate(ctx, lessonId).LessonsUpdateRequest(lessonsUpdateRequest).Execute()

Change a lesson. Only the fields sent change; null clears body or video.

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
	lessonId := "lessonId_example" // string | 
	lessonsUpdateRequest := *openapiclient.NewLessonsUpdateRequest() // LessonsUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LessonsAPI.LessonsUpdate(context.Background(), lessonId).LessonsUpdateRequest(lessonsUpdateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LessonsAPI.LessonsUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `LessonsUpdate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `LessonsAPI.LessonsUpdate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**lessonId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiLessonsUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **lessonsUpdateRequest** | [**LessonsUpdateRequest**](LessonsUpdateRequest.md) |  | 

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

