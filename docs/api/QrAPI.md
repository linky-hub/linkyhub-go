# \QrAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**QrGet**](QrAPI.md#QrGet) | **Get** /qr | An SVG QR code pointing at the creator’s page, in their colours and optionally with their avatar.



## QrGet

> map[string]interface{} QrGet(ctx).Foreground(foreground).Background(background).Size(size).Logo(logo).Margin(margin).Track(track).UtmMedium(utmMedium).ShortLinkId(shortLinkId).Execute()

An SVG QR code pointing at the creator’s page, in their colours and optionally with their avatar.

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
	foreground := "foreground_example" // string |  (optional)
	background := "background_example" // string |  (optional)
	size := int32(56) // int32 |  (optional)
	logo := true // bool |  (optional)
	margin := int32(56) // int32 |  (optional)
	track := true // bool |  (optional)
	utmMedium := "utmMedium_example" // string |  (optional)
	shortLinkId := "shortLinkId_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.QrAPI.QrGet(context.Background()).Foreground(foreground).Background(background).Size(size).Logo(logo).Margin(margin).Track(track).UtmMedium(utmMedium).ShortLinkId(shortLinkId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QrAPI.QrGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `QrGet`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `QrAPI.QrGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiQrGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **foreground** | **string** |  | 
 **background** | **string** |  | 
 **size** | **int32** |  | 
 **logo** | **bool** |  | 
 **margin** | **int32** |  | 
 **track** | **bool** |  | 
 **utmMedium** | **string** |  | 
 **shortLinkId** | **string** |  | 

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

