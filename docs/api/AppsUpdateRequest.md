# AppsUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** |  | [optional] 
**Tagline** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**HomepageUrl** | Pointer to **string** | https, on a public host. | [optional] 
**WidgetUrl** | Pointer to **string** | Framed on pages that connect the app. Omit for an API-only app. | [optional] 
**RedirectUris** | Pointer to **[]string** | Matched exactly. Public clients may also use http://127.0.0.1:&lt;port&gt; or com.example.app:/callback. | [optional] 
**Category** | Pointer to **string** |  | [optional] 
**Scopes** | Pointer to **[]string** | Catalogue scopes the app will ask creators for. | [optional] 

## Methods

### NewAppsUpdateRequest

`func NewAppsUpdateRequest() *AppsUpdateRequest`

NewAppsUpdateRequest instantiates a new AppsUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAppsUpdateRequestWithDefaults

`func NewAppsUpdateRequestWithDefaults() *AppsUpdateRequest`

NewAppsUpdateRequestWithDefaults instantiates a new AppsUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *AppsUpdateRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AppsUpdateRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AppsUpdateRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *AppsUpdateRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetTagline

`func (o *AppsUpdateRequest) GetTagline() string`

GetTagline returns the Tagline field if non-nil, zero value otherwise.

### GetTaglineOk

`func (o *AppsUpdateRequest) GetTaglineOk() (*string, bool)`

GetTaglineOk returns a tuple with the Tagline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagline

`func (o *AppsUpdateRequest) SetTagline(v string)`

SetTagline sets Tagline field to given value.

### HasTagline

`func (o *AppsUpdateRequest) HasTagline() bool`

HasTagline returns a boolean if a field has been set.

### GetDescription

`func (o *AppsUpdateRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *AppsUpdateRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *AppsUpdateRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *AppsUpdateRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetHomepageUrl

`func (o *AppsUpdateRequest) GetHomepageUrl() string`

GetHomepageUrl returns the HomepageUrl field if non-nil, zero value otherwise.

### GetHomepageUrlOk

`func (o *AppsUpdateRequest) GetHomepageUrlOk() (*string, bool)`

GetHomepageUrlOk returns a tuple with the HomepageUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHomepageUrl

`func (o *AppsUpdateRequest) SetHomepageUrl(v string)`

SetHomepageUrl sets HomepageUrl field to given value.

### HasHomepageUrl

`func (o *AppsUpdateRequest) HasHomepageUrl() bool`

HasHomepageUrl returns a boolean if a field has been set.

### GetWidgetUrl

`func (o *AppsUpdateRequest) GetWidgetUrl() string`

GetWidgetUrl returns the WidgetUrl field if non-nil, zero value otherwise.

### GetWidgetUrlOk

`func (o *AppsUpdateRequest) GetWidgetUrlOk() (*string, bool)`

GetWidgetUrlOk returns a tuple with the WidgetUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidgetUrl

`func (o *AppsUpdateRequest) SetWidgetUrl(v string)`

SetWidgetUrl sets WidgetUrl field to given value.

### HasWidgetUrl

`func (o *AppsUpdateRequest) HasWidgetUrl() bool`

HasWidgetUrl returns a boolean if a field has been set.

### GetRedirectUris

`func (o *AppsUpdateRequest) GetRedirectUris() []string`

GetRedirectUris returns the RedirectUris field if non-nil, zero value otherwise.

### GetRedirectUrisOk

`func (o *AppsUpdateRequest) GetRedirectUrisOk() (*[]string, bool)`

GetRedirectUrisOk returns a tuple with the RedirectUris field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedirectUris

`func (o *AppsUpdateRequest) SetRedirectUris(v []string)`

SetRedirectUris sets RedirectUris field to given value.

### HasRedirectUris

`func (o *AppsUpdateRequest) HasRedirectUris() bool`

HasRedirectUris returns a boolean if a field has been set.

### GetCategory

`func (o *AppsUpdateRequest) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *AppsUpdateRequest) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *AppsUpdateRequest) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *AppsUpdateRequest) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetScopes

`func (o *AppsUpdateRequest) GetScopes() []string`

GetScopes returns the Scopes field if non-nil, zero value otherwise.

### GetScopesOk

`func (o *AppsUpdateRequest) GetScopesOk() (*[]string, bool)`

GetScopesOk returns a tuple with the Scopes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopes

`func (o *AppsUpdateRequest) SetScopes(v []string)`

SetScopes sets Scopes field to given value.

### HasScopes

`func (o *AppsUpdateRequest) HasScopes() bool`

HasScopes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


