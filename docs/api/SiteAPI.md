# \SiteAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SiteCheck**](SiteAPI.md#SiteCheck) | **Get** /site/check | Fetches your saved site address like a visitor and reports what would break the proxied page: status, redirects leaving the path, Set-Cookie, canonical mismatch, a CSP that blocks Linky Hub assets, and whether two assets from the HTML load.
[**SiteGet**](SiteAPI.md#SiteGet) | **Get** /site | Serving the page on your own site: its address there (the canonical) and ready-made setups. A proxy must send the &#x60;x-linkhub-proxy: 1&#x60; header.
[**SiteProxySnippet**](SiteAPI.md#SiteProxySnippet) | **Get** /site/proxy-snippet | One ready-made proxy setup for serving the page at a path on your site: nginx, cloudflare-worker, vercel, next, caddy (or iframe). Serves /path and /path/ without a redirect, rewrites redirects, strips Cookie/Authorization and Set-Cookie, answers only on your host.
[**SiteUpdate**](SiteAPI.md#SiteUpdate) | **Put** /site | Set where the page lives on your own site (Pro); search engines are pointed there. An empty siteUrl clears it.



## SiteCheck

> map[string]interface{} SiteCheck(ctx).Url(url).Execute()

Fetches your saved site address like a visitor and reports what would break the proxied page: status, redirects leaving the path, Set-Cookie, canonical mismatch, a CSP that blocks Linky Hub assets, and whether two assets from the HTML load.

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
	url := "url_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SiteAPI.SiteCheck(context.Background()).Url(url).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SiteAPI.SiteCheck``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SiteCheck`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `SiteAPI.SiteCheck`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSiteCheckRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **url** | **string** |  | 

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


## SiteGet

> map[string]interface{} SiteGet(ctx).Path(path).Subpages(subpages).Execute()

Serving the page on your own site: its address there (the canonical) and ready-made setups. A proxy must send the `x-linkhub-proxy: 1` header.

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
	path := "path_example" // string |  (optional)
	subpages := true // bool |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SiteAPI.SiteGet(context.Background()).Path(path).Subpages(subpages).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SiteAPI.SiteGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SiteGet`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `SiteAPI.SiteGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSiteGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **path** | **string** |  | 
 **subpages** | **bool** |  | 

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


## SiteProxySnippet

> map[string]interface{} SiteProxySnippet(ctx).Platform(platform).Path(path).Host(host).Subpages(subpages).Execute()

One ready-made proxy setup for serving the page at a path on your site: nginx, cloudflare-worker, vercel, next, caddy (or iframe). Serves /path and /path/ without a redirect, rewrites redirects, strips Cookie/Authorization and Set-Cookie, answers only on your host.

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
	platform := "platform_example" // string | 
	path := "path_example" // string |  (optional)
	host := "host_example" // string |  (optional)
	subpages := true // bool |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SiteAPI.SiteProxySnippet(context.Background()).Platform(platform).Path(path).Host(host).Subpages(subpages).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SiteAPI.SiteProxySnippet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SiteProxySnippet`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `SiteAPI.SiteProxySnippet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSiteProxySnippetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **platform** | **string** |  | 
 **path** | **string** |  | 
 **host** | **string** |  | 
 **subpages** | **bool** |  | 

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


## SiteUpdate

> map[string]interface{} SiteUpdate(ctx).SiteUpdateRequest(siteUpdateRequest).IdempotencyKey(idempotencyKey).Execute()

Set where the page lives on your own site (Pro); search engines are pointed there. An empty siteUrl clears it.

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
	siteUpdateRequest := *openapiclient.NewSiteUpdateRequest("SiteUrl_example") // SiteUpdateRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SiteAPI.SiteUpdate(context.Background()).SiteUpdateRequest(siteUpdateRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SiteAPI.SiteUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SiteUpdate`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `SiteAPI.SiteUpdate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSiteUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **siteUpdateRequest** | [**SiteUpdateRequest**](SiteUpdateRequest.md) |  | 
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

