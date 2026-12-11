# DraftsSaveRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Theme** | Pointer to [**PagesThemeRequestTheme**](PagesThemeRequestTheme.md) |  | [optional] 
**Blocks** | Pointer to [**[]DraftsSaveRequestBlocksInner**](DraftsSaveRequestBlocksInner.md) |  | [optional] 
**Translations** | Pointer to [**[]DraftsSaveRequestTranslationsInner**](DraftsSaveRequestTranslationsInner.md) | Per-language name, bio and SEO; block text goes in each block’s locales. | [optional] 
**Profile** | Pointer to [**DraftsSaveRequestProfile**](DraftsSaveRequestProfile.md) |  | [optional] 
**Seo** | Pointer to [**DraftsSaveRequestSeo**](DraftsSaveRequestSeo.md) |  | [optional] 

## Methods

### NewDraftsSaveRequest

`func NewDraftsSaveRequest() *DraftsSaveRequest`

NewDraftsSaveRequest instantiates a new DraftsSaveRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDraftsSaveRequestWithDefaults

`func NewDraftsSaveRequestWithDefaults() *DraftsSaveRequest`

NewDraftsSaveRequestWithDefaults instantiates a new DraftsSaveRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTheme

`func (o *DraftsSaveRequest) GetTheme() PagesThemeRequestTheme`

GetTheme returns the Theme field if non-nil, zero value otherwise.

### GetThemeOk

`func (o *DraftsSaveRequest) GetThemeOk() (*PagesThemeRequestTheme, bool)`

GetThemeOk returns a tuple with the Theme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTheme

`func (o *DraftsSaveRequest) SetTheme(v PagesThemeRequestTheme)`

SetTheme sets Theme field to given value.

### HasTheme

`func (o *DraftsSaveRequest) HasTheme() bool`

HasTheme returns a boolean if a field has been set.

### GetBlocks

`func (o *DraftsSaveRequest) GetBlocks() []DraftsSaveRequestBlocksInner`

GetBlocks returns the Blocks field if non-nil, zero value otherwise.

### GetBlocksOk

`func (o *DraftsSaveRequest) GetBlocksOk() (*[]DraftsSaveRequestBlocksInner, bool)`

GetBlocksOk returns a tuple with the Blocks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlocks

`func (o *DraftsSaveRequest) SetBlocks(v []DraftsSaveRequestBlocksInner)`

SetBlocks sets Blocks field to given value.

### HasBlocks

`func (o *DraftsSaveRequest) HasBlocks() bool`

HasBlocks returns a boolean if a field has been set.

### GetTranslations

`func (o *DraftsSaveRequest) GetTranslations() []DraftsSaveRequestTranslationsInner`

GetTranslations returns the Translations field if non-nil, zero value otherwise.

### GetTranslationsOk

`func (o *DraftsSaveRequest) GetTranslationsOk() (*[]DraftsSaveRequestTranslationsInner, bool)`

GetTranslationsOk returns a tuple with the Translations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranslations

`func (o *DraftsSaveRequest) SetTranslations(v []DraftsSaveRequestTranslationsInner)`

SetTranslations sets Translations field to given value.

### HasTranslations

`func (o *DraftsSaveRequest) HasTranslations() bool`

HasTranslations returns a boolean if a field has been set.

### GetProfile

`func (o *DraftsSaveRequest) GetProfile() DraftsSaveRequestProfile`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *DraftsSaveRequest) GetProfileOk() (*DraftsSaveRequestProfile, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *DraftsSaveRequest) SetProfile(v DraftsSaveRequestProfile)`

SetProfile sets Profile field to given value.

### HasProfile

`func (o *DraftsSaveRequest) HasProfile() bool`

HasProfile returns a boolean if a field has been set.

### GetSeo

`func (o *DraftsSaveRequest) GetSeo() DraftsSaveRequestSeo`

GetSeo returns the Seo field if non-nil, zero value otherwise.

### GetSeoOk

`func (o *DraftsSaveRequest) GetSeoOk() (*DraftsSaveRequestSeo, bool)`

GetSeoOk returns a tuple with the Seo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeo

`func (o *DraftsSaveRequest) SetSeo(v DraftsSaveRequestSeo)`

SetSeo sets Seo field to given value.

### HasSeo

`func (o *DraftsSaveRequest) HasSeo() bool`

HasSeo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


