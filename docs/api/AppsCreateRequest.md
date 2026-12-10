# AppsCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Slug** | **string** | Lowercase letters, numbers and single hyphens. Fixed once registered. | 
**Name** | **string** |  | 
**Tagline** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**HomepageUrl** | **string** | https, on a public host. | 
**WidgetUrl** | Pointer to **string** | Framed on pages that connect the app. Omit for an API-only app. | [optional] 
**RedirectUris** | **[]string** | Matched exactly. Public clients may also use http://127.0.0.1:&lt;port&gt; or com.example.app:/callback. | 
**Category** | Pointer to **string** |  | [optional] 
**Scopes** | **[]string** | Catalogue scopes the app will ask creators for. | 
**IsPublic** | Pointer to **bool** | No secret: mobile, desktop and CLI apps (PKCE and the device flow). Fixed once registered. | [optional] 
**AcceptTerms** | **interface{}** |  | 

## Methods

### NewAppsCreateRequest

`func NewAppsCreateRequest(slug string, name string, homepageUrl string, redirectUris []string, scopes []string, acceptTerms interface{}, ) *AppsCreateRequest`

NewAppsCreateRequest instantiates a new AppsCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAppsCreateRequestWithDefaults

`func NewAppsCreateRequestWithDefaults() *AppsCreateRequest`

NewAppsCreateRequestWithDefaults instantiates a new AppsCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSlug

`func (o *AppsCreateRequest) GetSlug() string`

GetSlug returns the Slug field if non-nil, zero value otherwise.

### GetSlugOk

`func (o *AppsCreateRequest) GetSlugOk() (*string, bool)`

GetSlugOk returns a tuple with the Slug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlug

`func (o *AppsCreateRequest) SetSlug(v string)`

SetSlug sets Slug field to given value.


### GetName

`func (o *AppsCreateRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AppsCreateRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AppsCreateRequest) SetName(v string)`

SetName sets Name field to given value.


### GetTagline

`func (o *AppsCreateRequest) GetTagline() string`

GetTagline returns the Tagline field if non-nil, zero value otherwise.

### GetTaglineOk

`func (o *AppsCreateRequest) GetTaglineOk() (*string, bool)`

GetTaglineOk returns a tuple with the Tagline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagline

`func (o *AppsCreateRequest) SetTagline(v string)`

SetTagline sets Tagline field to given value.

### HasTagline

`func (o *AppsCreateRequest) HasTagline() bool`

HasTagline returns a boolean if a field has been set.

### GetDescription

`func (o *AppsCreateRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *AppsCreateRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *AppsCreateRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *AppsCreateRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetHomepageUrl

`func (o *AppsCreateRequest) GetHomepageUrl() string`

GetHomepageUrl returns the HomepageUrl field if non-nil, zero value otherwise.

### GetHomepageUrlOk

`func (o *AppsCreateRequest) GetHomepageUrlOk() (*string, bool)`

GetHomepageUrlOk returns a tuple with the HomepageUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHomepageUrl

`func (o *AppsCreateRequest) SetHomepageUrl(v string)`

SetHomepageUrl sets HomepageUrl field to given value.


### GetWidgetUrl

`func (o *AppsCreateRequest) GetWidgetUrl() string`

GetWidgetUrl returns the WidgetUrl field if non-nil, zero value otherwise.

### GetWidgetUrlOk

`func (o *AppsCreateRequest) GetWidgetUrlOk() (*string, bool)`

GetWidgetUrlOk returns a tuple with the WidgetUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidgetUrl

`func (o *AppsCreateRequest) SetWidgetUrl(v string)`

SetWidgetUrl sets WidgetUrl field to given value.

### HasWidgetUrl

`func (o *AppsCreateRequest) HasWidgetUrl() bool`

HasWidgetUrl returns a boolean if a field has been set.

### GetRedirectUris

`func (o *AppsCreateRequest) GetRedirectUris() []string`

GetRedirectUris returns the RedirectUris field if non-nil, zero value otherwise.

### GetRedirectUrisOk

`func (o *AppsCreateRequest) GetRedirectUrisOk() (*[]string, bool)`

GetRedirectUrisOk returns a tuple with the RedirectUris field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedirectUris

`func (o *AppsCreateRequest) SetRedirectUris(v []string)`

SetRedirectUris sets RedirectUris field to given value.


### GetCategory

`func (o *AppsCreateRequest) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *AppsCreateRequest) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *AppsCreateRequest) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *AppsCreateRequest) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetScopes

`func (o *AppsCreateRequest) GetScopes() []string`

GetScopes returns the Scopes field if non-nil, zero value otherwise.

### GetScopesOk

`func (o *AppsCreateRequest) GetScopesOk() (*[]string, bool)`

GetScopesOk returns a tuple with the Scopes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopes

`func (o *AppsCreateRequest) SetScopes(v []string)`

SetScopes sets Scopes field to given value.


### GetIsPublic

`func (o *AppsCreateRequest) GetIsPublic() bool`

GetIsPublic returns the IsPublic field if non-nil, zero value otherwise.

### GetIsPublicOk

`func (o *AppsCreateRequest) GetIsPublicOk() (*bool, bool)`

GetIsPublicOk returns a tuple with the IsPublic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPublic

`func (o *AppsCreateRequest) SetIsPublic(v bool)`

SetIsPublic sets IsPublic field to given value.

### HasIsPublic

`func (o *AppsCreateRequest) HasIsPublic() bool`

HasIsPublic returns a boolean if a field has been set.

### GetAcceptTerms

`func (o *AppsCreateRequest) GetAcceptTerms() interface{}`

GetAcceptTerms returns the AcceptTerms field if non-nil, zero value otherwise.

### GetAcceptTermsOk

`func (o *AppsCreateRequest) GetAcceptTermsOk() (*interface{}, bool)`

GetAcceptTermsOk returns a tuple with the AcceptTerms field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptTerms

`func (o *AppsCreateRequest) SetAcceptTerms(v interface{})`

SetAcceptTerms sets AcceptTerms field to given value.


### SetAcceptTermsNil

`func (o *AppsCreateRequest) SetAcceptTermsNil(b bool)`

 SetAcceptTermsNil sets the value for AcceptTerms to be an explicit nil

### UnsetAcceptTerms
`func (o *AppsCreateRequest) UnsetAcceptTerms()`

UnsetAcceptTerms ensures that no value is present for AcceptTerms, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


