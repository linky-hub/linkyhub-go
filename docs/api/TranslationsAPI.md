# \TranslationsAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**TranslationsDelete**](TranslationsAPI.md#TranslationsDelete) | **Delete** /page/translations/{locale} | Delete a translation.
[**TranslationsList**](TranslationsAPI.md#TranslationsList) | **Get** /page/translations | The main page’s language, its translations, which settings of each block are translatable, and the supported languages.
[**TranslationsSave**](TranslationsAPI.md#TranslationsSave) | **Put** /page/translations/{locale} | Create or change a translation. Only fields sent are changed; isPublished adds it to the language switcher.
[**TranslationsSetDefault**](TranslationsAPI.md#TranslationsSetDefault) | **Put** /page/locale | Set the language the main page is written in.



## TranslationsDelete

> map[string]interface{} TranslationsDelete(ctx, locale).Execute()

Delete a translation.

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
	locale := "locale_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TranslationsAPI.TranslationsDelete(context.Background(), locale).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TranslationsAPI.TranslationsDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TranslationsDelete`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `TranslationsAPI.TranslationsDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**locale** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiTranslationsDeleteRequest struct via the builder pattern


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


## TranslationsList

> PagesList200Response TranslationsList(ctx).Execute()

The main page’s language, its translations, which settings of each block are translatable, and the supported languages.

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
	resp, r, err := apiClient.TranslationsAPI.TranslationsList(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TranslationsAPI.TranslationsList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TranslationsList`: PagesList200Response
	fmt.Fprintf(os.Stdout, "Response from `TranslationsAPI.TranslationsList`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiTranslationsListRequest struct via the builder pattern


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


## TranslationsSave

> map[string]interface{} TranslationsSave(ctx, locale).TranslationsSaveRequest(translationsSaveRequest).Execute()

Create or change a translation. Only fields sent are changed; isPublished adds it to the language switcher.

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
	locale := "locale_example" // string | 
	translationsSaveRequest := *openapiclient.NewTranslationsSaveRequest() // TranslationsSaveRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TranslationsAPI.TranslationsSave(context.Background(), locale).TranslationsSaveRequest(translationsSaveRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TranslationsAPI.TranslationsSave``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TranslationsSave`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `TranslationsAPI.TranslationsSave`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**locale** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiTranslationsSaveRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **translationsSaveRequest** | [**TranslationsSaveRequest**](TranslationsSaveRequest.md) |  | 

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


## TranslationsSetDefault

> map[string]interface{} TranslationsSetDefault(ctx).TranslationsSetDefaultRequest(translationsSetDefaultRequest).Execute()

Set the language the main page is written in.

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
	translationsSetDefaultRequest := *openapiclient.NewTranslationsSetDefaultRequest("Locale_example") // TranslationsSetDefaultRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TranslationsAPI.TranslationsSetDefault(context.Background()).TranslationsSetDefaultRequest(translationsSetDefaultRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TranslationsAPI.TranslationsSetDefault``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TranslationsSetDefault`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `TranslationsAPI.TranslationsSetDefault`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTranslationsSetDefaultRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **translationsSetDefaultRequest** | [**TranslationsSetDefaultRequest**](TranslationsSetDefaultRequest.md) |  | 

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

