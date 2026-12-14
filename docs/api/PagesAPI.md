# \PagesAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PagesApply**](PagesAPI.md#PagesApply) | **Post** /pages/{pageId}/apply | Make the page match a spec in one transaction, keeping the old page as a revision (draft: true writes blocks, theme, profile and SEO to the draft and returns previewUrl and draftUpdatedAt; site and settings are live-only and come back in warnings). Applying the same spec twice changes nothing.
[**PagesApplyTemplate**](PagesAPI.md#PagesApplyTemplate) | **Post** /pages/{pageId}/template | Replace a page’s theme and blocks with a template’s (mode full, the default), or only its design (mode themeOnly). The old page is kept as a revision.
[**PagesClickWebhookGet**](PagesAPI.md#PagesClickWebhookGet) | **Get** /pages/{pageId}/click-webhook | The page’s outgoing click webhook: its URL, and the secret masked (null when none).
[**PagesClickWebhookRotate**](PagesAPI.md#PagesClickWebhookRotate) | **Post** /pages/{pageId}/click-webhook/rotate | Replace the click webhook’s secret; the new one is returned once and the old one stops working.
[**PagesClickWebhookSet**](PagesAPI.md#PagesClickWebhookSet) | **Put** /pages/{pageId}/click-webhook | Send link clicks on this page to your URL, batched (POST JSON {event:\&quot;link.clicked\&quot;, events:[{pageId, blockId, blockKey, url, referrer, country, device, ts}]}), signed Standard Webhooks style (webhook-id, webhook-timestamp, webhook-signature: v1,&lt;base64 HMAC-SHA256 of id.timestamp.body&gt;; reject timestamps over 5 minutes off). The body-only x-linkyhub-signature: sha256&#x3D;&lt;hex&gt; is deprecated. A new secret is returned in full once; null url removes the webhook.
[**PagesClickWebhookTest**](PagesAPI.md#PagesClickWebhookTest) | **Post** /pages/{pageId}/click-webhook/test | Send one sample signed link.clicked batch to the webhook now and report the HTTP status it got.
[**PagesExport**](PagesAPI.md#PagesExport) | **Get** /pages/{pageId}/export | The live page as a spec. Blocks without a key are given one (&#x60;link-1&#x60;, …) and it is saved, so applying the export changes nothing.
[**PagesList**](PagesAPI.md#PagesList) | **Get** /pages | The creator’s pages and the blocks on each, in display order.
[**PagesLock**](PagesAPI.md#PagesLock) | **Put** /pages/{pageId}/lock | Password-protect a page. Omit password to change only the hint; null removes the lock.
[**PagesMain**](PagesAPI.md#PagesMain) | **Get** /page | The main page in editing order, with its blocks and links.
[**PagesMotion**](PagesAPI.md#PagesMotion) | **Put** /pages/{pageId}/motion | Page motion: level (none, subtle, full; reduced-motion visitors always get none), reveal blocks on scroll, scroll progress bar, a skippable intro, a desktop cursor (dot, ring, glow, emoji), a cursor trail and a light/dark switch. Replaces the whole set; omitted keys are off.
[**PagesPlan**](PagesAPI.md#PagesPlan) | **Post** /pages/{pageId}/plan | What applying a spec would change, block by block (matched by key), without changing anything. 422 lists every invalid path.
[**PagesPublish**](PagesAPI.md#PagesPublish) | **Post** /pages/{pageId}/publish | Put a page on the public internet.
[**PagesRender**](PagesAPI.md#PagesRender) | **Get** /pages/{pageId}/render | The page as an image (PNG or WebP bytes; over MCP, image content): draft or live, at a viewport width, full height or cropped, light or dark. A still frame: no motion, animated backgrounds as a representative frame, embeds as their poster. Rendered server-side without a browser; cached for a day per page version and parameters. Rate-limited on cache misses.
[**PagesResponsive**](PagesAPI.md#PagesResponsive) | **Put** /pages/{pageId}/responsive | Theme per device (mobile &lt; 768px ≤ desktop): a different background (type, colour, image, video, config), type scale (nameSize, bodySize, buttonSize, headingSize, bioSize, captionSize, headingWeight, headingLetterSpacing, lineHeight, letterSpacing) and content maxWidth. Replaces the whole overlay; {} clears it. Applied with CSS, so cached pages are right on first paint.
[**PagesSettings**](PagesAPI.md#PagesSettings) | **Get** /pages/{pageId}/settings | A page’s search title and description, custom CSS, branding, password lock and per-block audiences.
[**PagesTheme**](PagesAPI.md#PagesTheme) | **Put** /pages/{pageId}/theme | Replace a page’s theme: layout, colours, background and font, as pages.main returns it.
[**PagesUnpublish**](PagesAPI.md#PagesUnpublish) | **Post** /pages/{pageId}/unpublish | Take a page offline.
[**PagesUpdate**](PagesAPI.md#PagesUpdate) | **Patch** /pages/{pageId} | Change a page’s search title, description and share image (ogImageUrl), link defaults (rel/SEO, direct vs tracked routing, UTM template), custom CSS (Pro), or hide Linky Hub branding (Pro).



## PagesApply

> map[string]interface{} PagesApply(ctx, pageId).PagesApplyRequest(pagesApplyRequest).IdempotencyKey(idempotencyKey).Execute()

Make the page match a spec in one transaction, keeping the old page as a revision (draft: true writes blocks, theme, profile and SEO to the draft and returns previewUrl and draftUpdatedAt; site and settings are live-only and come back in warnings). Applying the same spec twice changes nothing.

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
	pagesApplyRequest := *openapiclient.NewPagesApplyRequest(*openapiclient.NewPagesApplyRequestSpec([]openapiclient.PagesPlanRequestBlocksInner{*openapiclient.NewPagesPlanRequestBlocksInner("Key_example", "Type_example")})) // PagesApplyRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesApply(context.Background(), pageId).PagesApplyRequest(pagesApplyRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesApply``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesApply`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesApply`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesApplyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pagesApplyRequest** | [**PagesApplyRequest**](PagesApplyRequest.md) |  | 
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


## PagesApplyTemplate

> map[string]interface{} PagesApplyTemplate(ctx, pageId).PagesApplyTemplateRequest(pagesApplyTemplateRequest).IdempotencyKey(idempotencyKey).Execute()

Replace a page’s theme and blocks with a template’s (mode full, the default), or only its design (mode themeOnly). The old page is kept as a revision.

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
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesApplyTemplate(context.Background(), pageId).PagesApplyTemplateRequest(pagesApplyTemplateRequest).IdempotencyKey(idempotencyKey).Execute()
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


## PagesClickWebhookGet

> map[string]interface{} PagesClickWebhookGet(ctx, pageId).Execute()

The page’s outgoing click webhook: its URL, and the secret masked (null when none).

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
	resp, r, err := apiClient.PagesAPI.PagesClickWebhookGet(context.Background(), pageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesClickWebhookGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesClickWebhookGet`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesClickWebhookGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesClickWebhookGetRequest struct via the builder pattern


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


## PagesClickWebhookRotate

> map[string]interface{} PagesClickWebhookRotate(ctx, pageId).IdempotencyKey(idempotencyKey).Execute()

Replace the click webhook’s secret; the new one is returned once and the old one stops working.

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
	resp, r, err := apiClient.PagesAPI.PagesClickWebhookRotate(context.Background(), pageId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesClickWebhookRotate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesClickWebhookRotate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesClickWebhookRotate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesClickWebhookRotateRequest struct via the builder pattern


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


## PagesClickWebhookSet

> map[string]interface{} PagesClickWebhookSet(ctx, pageId).PagesClickWebhookSetRequest(pagesClickWebhookSetRequest).IdempotencyKey(idempotencyKey).Execute()

Send link clicks on this page to your URL, batched (POST JSON {event:\"link.clicked\", events:[{pageId, blockId, blockKey, url, referrer, country, device, ts}]}), signed Standard Webhooks style (webhook-id, webhook-timestamp, webhook-signature: v1,<base64 HMAC-SHA256 of id.timestamp.body>; reject timestamps over 5 minutes off). The body-only x-linkyhub-signature: sha256=<hex> is deprecated. A new secret is returned in full once; null url removes the webhook.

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
	pagesClickWebhookSetRequest := *openapiclient.NewPagesClickWebhookSetRequest("Url_example") // PagesClickWebhookSetRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesClickWebhookSet(context.Background(), pageId).PagesClickWebhookSetRequest(pagesClickWebhookSetRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesClickWebhookSet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesClickWebhookSet`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesClickWebhookSet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesClickWebhookSetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pagesClickWebhookSetRequest** | [**PagesClickWebhookSetRequest**](PagesClickWebhookSetRequest.md) |  | 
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


## PagesClickWebhookTest

> map[string]interface{} PagesClickWebhookTest(ctx, pageId).IdempotencyKey(idempotencyKey).Execute()

Send one sample signed link.clicked batch to the webhook now and report the HTTP status it got.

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
	resp, r, err := apiClient.PagesAPI.PagesClickWebhookTest(context.Background(), pageId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesClickWebhookTest``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesClickWebhookTest`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesClickWebhookTest`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesClickWebhookTestRequest struct via the builder pattern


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


## PagesExport

> map[string]interface{} PagesExport(ctx, pageId).Execute()

The live page as a spec. Blocks without a key are given one (`link-1`, …) and it is saved, so applying the export changes nothing.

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
	resp, r, err := apiClient.PagesAPI.PagesExport(context.Background(), pageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesExport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesExport`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesExport`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesExportRequest struct via the builder pattern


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

> map[string]interface{} PagesLock(ctx, pageId).PagesLockRequest(pagesLockRequest).IdempotencyKey(idempotencyKey).Execute()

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
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesLock(context.Background(), pageId).PagesLockRequest(pagesLockRequest).IdempotencyKey(idempotencyKey).Execute()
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


## PagesMotion

> map[string]interface{} PagesMotion(ctx, pageId).PagesMotionRequest(pagesMotionRequest).IdempotencyKey(idempotencyKey).Execute()

Page motion: level (none, subtle, full; reduced-motion visitors always get none), reveal blocks on scroll, scroll progress bar, a skippable intro, a desktop cursor (dot, ring, glow, emoji), a cursor trail and a light/dark switch. Replaces the whole set; omitted keys are off.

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
	pagesMotionRequest := *openapiclient.NewPagesMotionRequest(*openapiclient.NewPagesThemeRequestThemeMotion()) // PagesMotionRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesMotion(context.Background(), pageId).PagesMotionRequest(pagesMotionRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesMotion``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesMotion`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesMotion`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesMotionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pagesMotionRequest** | [**PagesMotionRequest**](PagesMotionRequest.md) |  | 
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


## PagesPlan

> map[string]interface{} PagesPlan(ctx, pageId).PagesPlanRequest(pagesPlanRequest).IdempotencyKey(idempotencyKey).Execute()

What applying a spec would change, block by block (matched by key), without changing anything. 422 lists every invalid path.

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
	pagesPlanRequest := *openapiclient.NewPagesPlanRequest([]openapiclient.PagesPlanRequestBlocksInner{*openapiclient.NewPagesPlanRequestBlocksInner("Key_example", "Type_example")}) // PagesPlanRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesPlan(context.Background(), pageId).PagesPlanRequest(pagesPlanRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesPlan``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesPlan`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesPlan`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesPlanRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pagesPlanRequest** | [**PagesPlanRequest**](PagesPlanRequest.md) |  | 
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


## PagesPublish

> map[string]interface{} PagesPublish(ctx, pageId).IdempotencyKey(idempotencyKey).Execute()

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
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesPublish(context.Background(), pageId).IdempotencyKey(idempotencyKey).Execute()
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


## PagesRender

> map[string]interface{} PagesRender(ctx, pageId).Draft(draft).Width(width).Height(height).Scheme(scheme).Format(format).Freeze(freeze).Execute()

The page as an image (PNG or WebP bytes; over MCP, image content): draft or live, at a viewport width, full height or cropped, light or dark. A still frame: no motion, animated backgrounds as a representative frame, embeds as their poster. Rendered server-side without a browser; cached for a day per page version and parameters. Rate-limited on cache misses.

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
	draft := true // bool |  (optional)
	width := int32(56) // int32 |  (optional)
	height := int32(56) // int32 |  (optional)
	scheme := "scheme_example" // string |  (optional)
	format := "format_example" // string |  (optional)
	freeze := true // bool |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesRender(context.Background(), pageId).Draft(draft).Width(width).Height(height).Scheme(scheme).Format(format).Freeze(freeze).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesRender``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesRender`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesRender`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesRenderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **draft** | **bool** |  | 
 **width** | **int32** |  | 
 **height** | **int32** |  | 
 **scheme** | **string** |  | 
 **format** | **string** |  | 
 **freeze** | **bool** |  | 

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


## PagesResponsive

> map[string]interface{} PagesResponsive(ctx, pageId).PagesResponsiveRequest(pagesResponsiveRequest).IdempotencyKey(idempotencyKey).Execute()

Theme per device (mobile < 768px ≤ desktop): a different background (type, colour, image, video, config), type scale (nameSize, bodySize, buttonSize, headingSize, bioSize, captionSize, headingWeight, headingLetterSpacing, lineHeight, letterSpacing) and content maxWidth. Replaces the whole overlay; {} clears it. Applied with CSS, so cached pages are right on first paint.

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
	pagesResponsiveRequest := *openapiclient.NewPagesResponsiveRequest(*openapiclient.NewPagesThemeRequestThemeResponsive()) // PagesResponsiveRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesResponsive(context.Background(), pageId).PagesResponsiveRequest(pagesResponsiveRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PagesResponsive``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagesResponsive`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PagesResponsive`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiPagesResponsiveRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pagesResponsiveRequest** | [**PagesResponsiveRequest**](PagesResponsiveRequest.md) |  | 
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

> map[string]interface{} PagesTheme(ctx, pageId).PagesThemeRequest(pagesThemeRequest).IdempotencyKey(idempotencyKey).Execute()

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
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesTheme(context.Background(), pageId).PagesThemeRequest(pagesThemeRequest).IdempotencyKey(idempotencyKey).Execute()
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


## PagesUnpublish

> map[string]interface{} PagesUnpublish(ctx, pageId).IdempotencyKey(idempotencyKey).Execute()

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
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesUnpublish(context.Background(), pageId).IdempotencyKey(idempotencyKey).Execute()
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


## PagesUpdate

> map[string]interface{} PagesUpdate(ctx, pageId).PagesUpdateRequest(pagesUpdateRequest).IdempotencyKey(idempotencyKey).Execute()

Change a page’s search title, description and share image (ogImageUrl), link defaults (rel/SEO, direct vs tracked routing, UTM template), custom CSS (Pro), or hide Linky Hub branding (Pro).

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
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PagesUpdate(context.Background(), pageId).PagesUpdateRequest(pagesUpdateRequest).IdempotencyKey(idempotencyKey).Execute()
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

