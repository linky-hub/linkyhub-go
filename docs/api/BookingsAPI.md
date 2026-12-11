# \BookingsAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**BookingsAvailabilityGet**](BookingsAPI.md#BookingsAvailabilityGet) | **Get** /bookings/availability | The weekly windows booking blocks draw their slots from.
[**BookingsAvailabilitySet**](BookingsAPI.md#BookingsAvailabilitySet) | **Put** /bookings/availability | Replace the weekly availability. Minutes count from midnight in each rule’s time zone.
[**BookingsList**](BookingsAPI.md#BookingsList) | **Get** /bookings | Upcoming and past bookings. Attendee details only with orders:read_customer.



## BookingsAvailabilityGet

> map[string]interface{} BookingsAvailabilityGet(ctx).Execute()

The weekly windows booking blocks draw their slots from.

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
	resp, r, err := apiClient.BookingsAPI.BookingsAvailabilityGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BookingsAPI.BookingsAvailabilityGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BookingsAvailabilityGet`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `BookingsAPI.BookingsAvailabilityGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiBookingsAvailabilityGetRequest struct via the builder pattern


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


## BookingsAvailabilitySet

> map[string]interface{} BookingsAvailabilitySet(ctx).BookingsAvailabilitySetRequest(bookingsAvailabilitySetRequest).IdempotencyKey(idempotencyKey).Execute()

Replace the weekly availability. Minutes count from midnight in each rule’s time zone.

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
	bookingsAvailabilitySetRequest := *openapiclient.NewBookingsAvailabilitySetRequest([]openapiclient.BookingsAvailabilitySetRequestRulesInner{*openapiclient.NewBookingsAvailabilitySetRequestRulesInner(int32(123), int32(123), int32(123), int32(123), int32(123), "Timezone_example")}) // BookingsAvailabilitySetRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BookingsAPI.BookingsAvailabilitySet(context.Background()).BookingsAvailabilitySetRequest(bookingsAvailabilitySetRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BookingsAPI.BookingsAvailabilitySet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BookingsAvailabilitySet`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `BookingsAPI.BookingsAvailabilitySet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiBookingsAvailabilitySetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **bookingsAvailabilitySetRequest** | [**BookingsAvailabilitySetRequest**](BookingsAvailabilitySetRequest.md) |  | 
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


## BookingsList

> PagesList200Response BookingsList(ctx).Since(since).Execute()

Upcoming and past bookings. Attendee details only with orders:read_customer.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID/api"
)

func main() {
	since := time.Now() // time.Time |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BookingsAPI.BookingsList(context.Background()).Since(since).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BookingsAPI.BookingsList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BookingsList`: PagesList200Response
	fmt.Fprintf(os.Stdout, "Response from `BookingsAPI.BookingsList`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiBookingsListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **since** | **time.Time** |  | 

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

