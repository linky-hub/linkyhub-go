# \PagesAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PagesApplyTemplate**](PagesAPI.md#PagesApplyTemplate) | **Post** /pages/{pageId}/template | Replace a page’s theme and blocks with a template’s. The old page is kept as a revision.
[**PagesList**](PagesAPI.md#PagesList) | **Get** /pages | The creator’s pages and the blocks on each, in display order.
[**PagesLock**](PagesAPI.md#PagesLock) | **Put** /pages/{pageId}/lock | Password-protect a page. Omit password to change only the hint; null removes the lock.
[**PagesMain**](PagesAPI.md#PagesMain) | **Get** /page | The main page in editing order, with its blocks and links.
[**PagesPublish**](PagesAPI.md#PagesPublish) | **Post** /pages/{pageId}/publish | Put a page on the public internet.
[**PagesSettings**](PagesAPI.md#PagesSettings) | **Get** /pages/{pageId}/settings | A page’s search title and description, custom CSS, branding, password lock and per-block audiences.
[**PagesTheme**](PagesAPI.md#PagesTheme) | **Put** /pages/{pageId}/theme | Replace a page’s theme: layout, colours, background and font, as pages.main returns it.
[**PagesUnpublish**](PagesAPI.md#PagesUnpublish) | **Post** /pages/{pageId}/unpublish | Take a page offline.
[**PagesUpdate**](PagesAPI.md#PagesUpdate) | **Patch** /pages/{pageId} | Change a page’s search title and description, custom CSS (Pro), or hide Linky Hub branding (Pro).



## PagesApplyTemplate

> map[string]interface{} PagesApplyTemplate(ctx, pageId).PagesApplyTemplateRequest(pagesApplyTemplateRequest).Execute()

Replace a page’s theme and blocks with a template’s. The old page is kept as a revision.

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
	pagesApplyTemplateRequest := *openapiclient.NewPagesApplyTemplateRequest("TemplateId_example") // PagesApplyTemplateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesApplyTemplate(context.Background(), pageId).PagesApplyTemplateRequest(pagesApplyTemplateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesApplyTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesApplyTemplate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesApplyTemplate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesApplyTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pagesApplyTemplateRequest** | [**PagesApplyTemplateRequest**](PagesApplyTemplateRequest.md) |  | 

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


## PagesList

> PagesList200Response PagesList(ctx).Execute()

The creator’s pages and the blocks on each, in display order.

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
	resp, r, err := apiClient.PagesAPI.PagesList(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesList`: PagesList200Response
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesList`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiPagesListRequest struct via the builder pattern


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


## PagesLock

> map[string]interface{} PagesLock(ctx, pageId).PagesLockRequest(pagesLockRequest).Execute()

Password-protect a page. Omit password to change only the hint; null removes the lock.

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
	pagesLockRequest := *openapiclient.NewPagesLockRequest() // PagesLockRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesLock(context.Background(), pageId).PagesLockRequest(pagesLockRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesLock``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesLock`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesLock`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesLockRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pagesLockRequest** | [**PagesLockRequest**](PagesLockRequest.md) |  | 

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


## PagesMain

> map[string]interface{} PagesMain(ctx).Execute()

The main page in editing order, with its blocks and links.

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
	resp, r, err := apiClient.PagesAPI.PagesMain(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesMain``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesMain`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesMain`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiPagesMainRequest struct via the builder pattern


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


## PagesPublish

> map[string]interface{} PagesPublish(ctx, pageId).Execute()

Put a page on the public internet.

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
	resp, r, err := apiClient.PagesAPI.PagesPublish(context.Background(), pageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesPublish``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesPublish`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesPublish`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesPublishRequest struct via the builder pattern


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


## PagesSettings

> map[string]interface{} PagesSettings(ctx, pageId).Execute()

A page’s search title and description, custom CSS, branding, password lock and per-block audiences.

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
	resp, r, err := apiClient.PagesAPI.PagesSettings(context.Background(), pageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesSettings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesSettings`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesSettings`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesSettingsRequest struct via the builder pattern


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


## PagesTheme

> map[string]interface{} PagesTheme(ctx, pageId).PagesThemeRequest(pagesThemeRequest).Execute()

Replace a page’s theme: layout, colours, background and font, as pages.main returns it.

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
	pagesThemeRequest := *openapiclient.NewPagesThemeRequest(*openapiclient.NewPagesThemeRequestTheme("BackgroundColor_example", "TextColor_example", "ButtonColor_example", "AccentColor_example", "SecondaryColor_example", "FontFamily_example", "FontSource_example", "Layout_example", "ButtonStyle_example", int32(123), "BackgroundType_example")) // PagesThemeRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesTheme(context.Background(), pageId).PagesThemeRequest(pagesThemeRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesTheme``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesTheme`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesTheme`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesThemeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pagesThemeRequest** | [**PagesThemeRequest**](PagesThemeRequest.md) |  | 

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


## PagesUnpublish

> map[string]interface{} PagesUnpublish(ctx, pageId).Execute()

Take a page offline.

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
	resp, r, err := apiClient.PagesAPI.PagesUnpublish(context.Background(), pageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesUnpublish``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesUnpublish`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesUnpublish`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesUnpublishRequest struct via the builder pattern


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


## PagesUpdate

> map[string]interface{} PagesUpdate(ctx, pageId).PagesUpdateRequest(pagesUpdateRequest).Execute()

Change a page’s search title and description, custom CSS (Pro), or hide Linky Hub branding (Pro).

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
	pagesUpdateRequest := *openapiclient.NewPagesUpdateRequest() // PagesUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesUpdate(context.Background(), pageId).PagesUpdateRequest(pagesUpdateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesUpdate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesUpdate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pagesUpdateRequest** | [**PagesUpdateRequest**](PagesUpdateRequest.md) |  | 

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

