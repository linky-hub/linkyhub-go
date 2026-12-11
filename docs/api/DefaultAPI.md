# \DefaultAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**WebhookEventRegistration**](DefaultAPI.md#WebhookEventRegistration) | **Post** /event.registration | Delivered by Atlas as &#x60;event.registration&#x60; to apps granted events:read.
[**WebhookInventoryLow**](DefaultAPI.md#WebhookInventoryLow) | **Post** /inventory.low | Delivered by Atlas as &#x60;inventory.low&#x60; to apps granted products:read.
[**WebhookLinkClicked**](DefaultAPI.md#WebhookLinkClicked) | **Post** /link.clicked | Delivered by Atlas as &#x60;link.clicked&#x60; to apps granted analytics:read.
[**WebhookOrderFulfilled**](DefaultAPI.md#WebhookOrderFulfilled) | **Post** /order.fulfilled | Delivered by Atlas as &#x60;order.fulfilled&#x60; to apps granted orders:read.
[**WebhookOrderPaid**](DefaultAPI.md#WebhookOrderPaid) | **Post** /order.paid | Delivered by Atlas as &#x60;order.paid&#x60; to apps granted orders:read.
[**WebhookOrderRefunded**](DefaultAPI.md#WebhookOrderRefunded) | **Post** /order.refunded | Delivered by Atlas as &#x60;order.refunded&#x60; to apps granted orders:read.
[**WebhookProductUpdated**](DefaultAPI.md#WebhookProductUpdated) | **Post** /product.updated | Delivered by Atlas as &#x60;product.updated&#x60; to apps granted products:read.
[**WebhookSubscriberCreated**](DefaultAPI.md#WebhookSubscriberCreated) | **Post** /subscriber.created | Delivered by Atlas as &#x60;subscriber.created&#x60; to apps granted audience:read.



## WebhookEventRegistration

> WebhookEventRegistration(ctx).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()

Delivered by Atlas as `event.registration` to apps granted events:read.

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
	webhookOrderPaidRequest :=  // WebhookOrderPaidRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.DefaultAPI.WebhookEventRegistration(context.Background()).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DefaultAPI.WebhookEventRegistration``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiWebhookEventRegistrationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **webhookOrderPaidRequest** | [**WebhookOrderPaidRequest**](WebhookOrderPaidRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WebhookInventoryLow

> WebhookInventoryLow(ctx).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()

Delivered by Atlas as `inventory.low` to apps granted products:read.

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
	webhookOrderPaidRequest :=  // WebhookOrderPaidRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.DefaultAPI.WebhookInventoryLow(context.Background()).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DefaultAPI.WebhookInventoryLow``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiWebhookInventoryLowRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **webhookOrderPaidRequest** | [**WebhookOrderPaidRequest**](WebhookOrderPaidRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WebhookLinkClicked

> WebhookLinkClicked(ctx).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()

Delivered by Atlas as `link.clicked` to apps granted analytics:read.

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
	webhookOrderPaidRequest :=  // WebhookOrderPaidRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.DefaultAPI.WebhookLinkClicked(context.Background()).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DefaultAPI.WebhookLinkClicked``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiWebhookLinkClickedRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **webhookOrderPaidRequest** | [**WebhookOrderPaidRequest**](WebhookOrderPaidRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WebhookOrderFulfilled

> WebhookOrderFulfilled(ctx).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()

Delivered by Atlas as `order.fulfilled` to apps granted orders:read.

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
	webhookOrderPaidRequest :=  // WebhookOrderPaidRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.DefaultAPI.WebhookOrderFulfilled(context.Background()).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DefaultAPI.WebhookOrderFulfilled``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiWebhookOrderFulfilledRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **webhookOrderPaidRequest** | [**WebhookOrderPaidRequest**](WebhookOrderPaidRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WebhookOrderPaid

> WebhookOrderPaid(ctx).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()

Delivered by Atlas as `order.paid` to apps granted orders:read.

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
	webhookOrderPaidRequest :=  // WebhookOrderPaidRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.DefaultAPI.WebhookOrderPaid(context.Background()).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DefaultAPI.WebhookOrderPaid``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiWebhookOrderPaidRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **webhookOrderPaidRequest** | [**WebhookOrderPaidRequest**](WebhookOrderPaidRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WebhookOrderRefunded

> WebhookOrderRefunded(ctx).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()

Delivered by Atlas as `order.refunded` to apps granted orders:read.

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
	webhookOrderPaidRequest :=  // WebhookOrderPaidRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.DefaultAPI.WebhookOrderRefunded(context.Background()).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DefaultAPI.WebhookOrderRefunded``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiWebhookOrderRefundedRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **webhookOrderPaidRequest** | [**WebhookOrderPaidRequest**](WebhookOrderPaidRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WebhookProductUpdated

> WebhookProductUpdated(ctx).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()

Delivered by Atlas as `product.updated` to apps granted products:read.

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
	webhookOrderPaidRequest :=  // WebhookOrderPaidRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.DefaultAPI.WebhookProductUpdated(context.Background()).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DefaultAPI.WebhookProductUpdated``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiWebhookProductUpdatedRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **webhookOrderPaidRequest** | [**WebhookOrderPaidRequest**](WebhookOrderPaidRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WebhookSubscriberCreated

> WebhookSubscriberCreated(ctx).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()

Delivered by Atlas as `subscriber.created` to apps granted audience:read.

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
	webhookOrderPaidRequest :=  // WebhookOrderPaidRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.DefaultAPI.WebhookSubscriberCreated(context.Background()).WebhookOrderPaidRequest(webhookOrderPaidRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DefaultAPI.WebhookSubscriberCreated``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiWebhookSubscriberCreatedRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **webhookOrderPaidRequest** | [**WebhookOrderPaidRequest**](WebhookOrderPaidRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

