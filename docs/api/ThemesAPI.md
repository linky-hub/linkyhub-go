# \ThemesAPI

All URIs are relative to *https://linkyhub.net/api/v3*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ThemesExport**](ThemesAPI.md#ThemesExport) | **Get** /pages/{pageId}/theme/export | The page’s theme as a versioned, portable JSON file (format linkyhub.theme), optionally with its blocks.
[**ThemesImport**](ThemesAPI.md#ThemesImport) | **Post** /pages/{pageId}/theme/import | Apply a theme file from themes.export. Validated like any theme and block write (including Pro checks). Blocks replace the page’s only with includeBlocks. Live by default, with a revision to undo it; toDraft writes the draft instead.
[**ThemesSchema**](ThemesAPI.md#ThemesSchema) | **Get** /theme-schema | Everything a theme can be: the theme fields as JSON Schema, layouts, button styles, fonts, background types with the backgroundConfig each takes, common layers/seasonal/dark-mode keys, the animated preset catalogue with params and defaults, ready-made theme presets, component look settings (inputs, controls, block buttons, surfaces, scrollbars, focus, spacing) with presets, and which values need Pro. Colour fields (format: color) take hex (#rgb, #rgba, #rrggbb, #rrggbbaa), rgb()/rgba(), hsl()/hsla(), hwb(), oklch(), oklab(), lab(), lch(), CSS colour names, transparent and currentColor.



## ThemesExport

> map[string]interface{} ThemesExport(ctx, pageId).IncludeBlocks(includeBlocks).Source(source).Execute()

The page’s theme as a versioned, portable JSON file (format linkyhub.theme), optionally with its blocks.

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
	includeBlocks := true // bool |  (optional)
	source := "source_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ThemesAPI.ThemesExport(context.Background(), pageId).IncludeBlocks(includeBlocks).Source(source).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ThemesAPI.ThemesExport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ThemesExport`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `ThemesAPI.ThemesExport`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiThemesExportRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **includeBlocks** | **bool** |  | 
 **source** | **string** |  | 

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


## ThemesImport

> map[string]interface{} ThemesImport(ctx, pageId).ThemesImportRequest(themesImportRequest).IdempotencyKey(idempotencyKey).Execute()

Apply a theme file from themes.export. Validated like any theme and block write (including Pro checks). Blocks replace the page’s only with includeBlocks. Live by default, with a revision to undo it; toDraft writes the draft instead.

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
	themesImportRequest := *openapiclient.NewThemesImportRequest(*openapiclient.NewThemesImportRequestDocument(interface{}(123), interface{}(123), *openapiclient.NewPagesThemeRequestTheme("BackgroundColor_example", "TextColor_example", "ButtonColor_example", "AccentColor_example", "SecondaryColor_example", "FontFamily_example", "FontSource_example", "Layout_example", "ButtonStyle_example", int32(123), "BackgroundType_example"))) // ThemesImportRequest | 
	idempotencyKey := "idempotencyKey_example" // string | A unique key per action (a UUID). A retry with the same key returns the first response (header `idempotent-replayed: true`) instead of running again; with a different request, a 409. Kept 24 hours. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ThemesAPI.ThemesImport(context.Background(), pageId).ThemesImportRequest(themesImportRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ThemesAPI.ThemesImport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ThemesImport`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `ThemesAPI.ThemesImport`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiThemesImportRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **themesImportRequest** | [**ThemesImportRequest**](ThemesImportRequest.md) |  | 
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


## ThemesSchema

> map[string]interface{} ThemesSchema(ctx).Execute()

Everything a theme can be: the theme fields as JSON Schema, layouts, button styles, fonts, background types with the backgroundConfig each takes, common layers/seasonal/dark-mode keys, the animated preset catalogue with params and defaults, ready-made theme presets, component look settings (inputs, controls, block buttons, surfaces, scrollbars, focus, spacing) with presets, and which values need Pro. Colour fields (format: color) take hex (#rgb, #rgba, #rrggbb, #rrggbbaa), rgb()/rgba(), hsl()/hsla(), hwb(), oklch(), oklab(), lab(), lch(), CSS colour names, transparent and currentColor.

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
	resp, r, err := apiClient.ThemesAPI.ThemesSchema(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ThemesAPI.ThemesSchema``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ThemesSchema`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `ThemesAPI.ThemesSchema`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiThemesSchemaRequest struct via the builder pattern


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

