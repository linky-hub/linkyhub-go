# \RegistrationsAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**RegistrationsAttendance**](RegistrationsAPI.md#RegistrationsAttendance) | **Put** /registrations/{registrationId}/attendance | Check someone in at the door, or undo it.



## RegistrationsAttendance

> map[string]interface{} RegistrationsAttendance(ctx, registrationId).RegistrationsAttendanceRequest(registrationsAttendanceRequest).IdempotencyKey(idempotencyKey).Execute()

Check someone in at the door, or undo it.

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
	registrationId := "registrationId_example" // string | 
	registrationsAttendanceRequest := *openapiclient.NewRegistrationsAttendanceRequest(false) // RegistrationsAttendanceRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RegistrationsAPI.RegistrationsAttendance(context.Background(), registrationId).RegistrationsAttendanceRequest(registrationsAttendanceRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RegistrationsAPI.RegistrationsAttendance``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RegistrationsAttendance`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `RegistrationsAPI.RegistrationsAttendance`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**registrationId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiRegistrationsAttendanceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **registrationsAttendanceRequest** | [**RegistrationsAttendanceRequest**](RegistrationsAttendanceRequest.md) |  | 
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

