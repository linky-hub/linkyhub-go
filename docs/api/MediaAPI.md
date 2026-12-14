# \MediaAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**MediaFonts**](MediaAPI.md#MediaFonts) | **Post** /media/fonts | Upload a custom font (Pro; multipart part \&quot;file\&quot;; WOFF2, WOFF, TTF or OTF, ≤2 MB; 10 font uploads an hour; rebuilt and stored as WOFF2). Use the url in theme.typography.customFonts.
[**MediaUpload**](MediaAPI.md#MediaUpload) | **Post** /media | Upload an image or SVG icon (multipart, part \&quot;file\&quot;; images ≤8 MB, SVG ≤100 KB, sanitised) and get a URL for product images or block settings.
[**MediaVideos**](MediaAPI.md#MediaVideos) | **Post** /media/videos | Upload a video (Pro) for a video background or block: multipart part \&quot;file\&quot;, or the raw bytes with Content-Type: video/mp4|video/webm|video/quicktime and options in the query (≤200 MB either way, streamed to disk; 10 video uploads an hour). MP4, MOV or WebM in; out comes a web-ready H.264 MP4 (faststart, longest side &#x60;width&#x60;, default 720) and a WebP poster. Optional start, duration (≤120 s), mute.



## MediaFonts

> map[string]interface{} MediaFonts(ctx).File(file).IdempotencyKey(idempotencyKey).Family(family).Execute()

Upload a custom font (Pro; multipart part \"file\"; WOFF2, WOFF, TTF or OTF, ≤2 MB; 10 font uploads an hour; rebuilt and stored as WOFF2). Use the url in theme.typography.customFonts.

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
	file := "file_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)
	family := "family_example" // string | Echoed back, for customFonts. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MediaAPI.MediaFonts(context.Background()).File(file).IdempotencyKey(idempotencyKey).Family(family).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MediaAPI.MediaFonts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MediaFonts`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `MediaAPI.MediaFonts`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiMediaFontsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **file** | **string** |  | 
 **idempotencyKey** | **string** | A unique key per action (a UUID). A retry with the same key returns the first response (header &#x60;idempotent-replayed: true&#x60;) instead of running again; with a different request, a 409. Kept 24 hours. | 
 **family** | **string** | Echoed back, for customFonts. | 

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


## MediaUpload

> map[string]interface{} MediaUpload(ctx).File(file).IdempotencyKey(idempotencyKey).Execute()

Upload an image or SVG icon (multipart, part \"file\"; images ≤8 MB, SVG ≤100 KB, sanitised) and get a URL for product images or block settings.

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
	file := "file_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MediaAPI.MediaUpload(context.Background()).File(file).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MediaAPI.MediaUpload``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MediaUpload`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `MediaAPI.MediaUpload`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiMediaUploadRequest struct via the builder pattern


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


## MediaVideos

> map[string]interface{} MediaVideos(ctx).File(file).IdempotencyKey(idempotencyKey).Width(width).Start(start).Duration(duration).Mute(mute).Execute()

Upload a video (Pro) for a video background or block: multipart part \"file\", or the raw bytes with Content-Type: video/mp4|video/webm|video/quicktime and options in the query (≤200 MB either way, streamed to disk; 10 video uploads an hour). MP4, MOV or WebM in; out comes a web-ready H.264 MP4 (faststart, longest side `width`, default 720) and a WebP poster. Optional start, duration (≤120 s), mute.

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
	file := "file_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)
	width := int32(56) // int32 | Longest side of the output in px (default 720). (optional)
	start := float32(8.14) // float32 | Seconds to skip from the start. (optional)
	duration := float32(8.14) // float32 | Seconds to keep (max 120). (optional)
	mute := true // bool | Drop the audio track. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MediaAPI.MediaVideos(context.Background()).File(file).IdempotencyKey(idempotencyKey).Width(width).Start(start).Duration(duration).Mute(mute).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MediaAPI.MediaVideos``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MediaVideos`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `MediaAPI.MediaVideos`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiMediaVideosRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **file** | **string** |  | 
 **idempotencyKey** | **string** | A unique key per action (a UUID). A retry with the same key returns the first response (header &#x60;idempotent-replayed: true&#x60;) instead of running again; with a different request, a 409. Kept 24 hours. | 
 **width** | **int32** | Longest side of the output in px (default 720). | 
 **start** | **float32** | Seconds to skip from the start. | 
 **duration** | **float32** | Seconds to keep (max 120). | 
 **mute** | **bool** | Drop the audio track. | 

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

