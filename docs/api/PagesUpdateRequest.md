# PagesUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SeoTitle** | Pointer to **NullableString** |  | [optional] 
**SeoDescription** | Pointer to **NullableString** |  | [optional] 
**OgImageUrl** | Pointer to **NullableString** | Share image (og:image), 1200×630 works best; upload with POST /media. null uses the generated card. | [optional] 
**CustomCss** | Pointer to **NullableString** |  | [optional] 
**HideBranding** | Pointer to **bool** |  | [optional] 
**LinkSettings** | Pointer to [**PagesUpdateRequestLinkSettings**](PagesUpdateRequestLinkSettings.md) |  | [optional] 

## Methods

### NewPagesUpdateRequest

`func NewPagesUpdateRequest() *PagesUpdateRequest`

NewPagesUpdateRequest instantiates a new PagesUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesUpdateRequestWithDefaults

`func NewPagesUpdateRequestWithDefaults() *PagesUpdateRequest`

NewPagesUpdateRequestWithDefaults instantiates a new PagesUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSeoTitle

`func (o *PagesUpdateRequest) GetSeoTitle() string`

GetSeoTitle returns the SeoTitle field if non-nil, zero value otherwise.

### GetSeoTitleOk

`func (o *PagesUpdateRequest) GetSeoTitleOk() (*string, bool)`

GetSeoTitleOk returns a tuple with the SeoTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeoTitle

`func (o *PagesUpdateRequest) SetSeoTitle(v string)`

SetSeoTitle sets SeoTitle field to given value.

### HasSeoTitle

`func (o *PagesUpdateRequest) HasSeoTitle() bool`

HasSeoTitle returns a boolean if a field has been set.

### SetSeoTitleNil

`func (o *PagesUpdateRequest) SetSeoTitleNil(b bool)`

 SetSeoTitleNil sets the value for SeoTitle to be an explicit nil

### UnsetSeoTitle
`func (o *PagesUpdateRequest) UnsetSeoTitle()`

UnsetSeoTitle ensures that no value is present for SeoTitle, not even an explicit nil
### GetSeoDescription

`func (o *PagesUpdateRequest) GetSeoDescription() string`

GetSeoDescription returns the SeoDescription field if non-nil, zero value otherwise.

### GetSeoDescriptionOk

`func (o *PagesUpdateRequest) GetSeoDescriptionOk() (*string, bool)`

GetSeoDescriptionOk returns a tuple with the SeoDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeoDescription

`func (o *PagesUpdateRequest) SetSeoDescription(v string)`

SetSeoDescription sets SeoDescription field to given value.

### HasSeoDescription

`func (o *PagesUpdateRequest) HasSeoDescription() bool`

HasSeoDescription returns a boolean if a field has been set.

### SetSeoDescriptionNil

`func (o *PagesUpdateRequest) SetSeoDescriptionNil(b bool)`

 SetSeoDescriptionNil sets the value for SeoDescription to be an explicit nil

### UnsetSeoDescription
`func (o *PagesUpdateRequest) UnsetSeoDescription()`

UnsetSeoDescription ensures that no value is present for SeoDescription, not even an explicit nil
### GetOgImageUrl

`func (o *PagesUpdateRequest) GetOgImageUrl() string`

GetOgImageUrl returns the OgImageUrl field if non-nil, zero value otherwise.

### GetOgImageUrlOk

`func (o *PagesUpdateRequest) GetOgImageUrlOk() (*string, bool)`

GetOgImageUrlOk returns a tuple with the OgImageUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOgImageUrl

`func (o *PagesUpdateRequest) SetOgImageUrl(v string)`

SetOgImageUrl sets OgImageUrl field to given value.

### HasOgImageUrl

`func (o *PagesUpdateRequest) HasOgImageUrl() bool`

HasOgImageUrl returns a boolean if a field has been set.

### SetOgImageUrlNil

`func (o *PagesUpdateRequest) SetOgImageUrlNil(b bool)`

 SetOgImageUrlNil sets the value for OgImageUrl to be an explicit nil

### UnsetOgImageUrl
`func (o *PagesUpdateRequest) UnsetOgImageUrl()`

UnsetOgImageUrl ensures that no value is present for OgImageUrl, not even an explicit nil
### GetCustomCss

`func (o *PagesUpdateRequest) GetCustomCss() string`

GetCustomCss returns the CustomCss field if non-nil, zero value otherwise.

### GetCustomCssOk

`func (o *PagesUpdateRequest) GetCustomCssOk() (*string, bool)`

GetCustomCssOk returns a tuple with the CustomCss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomCss

`func (o *PagesUpdateRequest) SetCustomCss(v string)`

SetCustomCss sets CustomCss field to given value.

### HasCustomCss

`func (o *PagesUpdateRequest) HasCustomCss() bool`

HasCustomCss returns a boolean if a field has been set.

### SetCustomCssNil

`func (o *PagesUpdateRequest) SetCustomCssNil(b bool)`

 SetCustomCssNil sets the value for CustomCss to be an explicit nil

### UnsetCustomCss
`func (o *PagesUpdateRequest) UnsetCustomCss()`

UnsetCustomCss ensures that no value is present for CustomCss, not even an explicit nil
### GetHideBranding

`func (o *PagesUpdateRequest) GetHideBranding() bool`

GetHideBranding returns the HideBranding field if non-nil, zero value otherwise.

### GetHideBrandingOk

`func (o *PagesUpdateRequest) GetHideBrandingOk() (*bool, bool)`

GetHideBrandingOk returns a tuple with the HideBranding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHideBranding

`func (o *PagesUpdateRequest) SetHideBranding(v bool)`

SetHideBranding sets HideBranding field to given value.

### HasHideBranding

`func (o *PagesUpdateRequest) HasHideBranding() bool`

HasHideBranding returns a boolean if a field has been set.

### GetLinkSettings

`func (o *PagesUpdateRequest) GetLinkSettings() PagesUpdateRequestLinkSettings`

GetLinkSettings returns the LinkSettings field if non-nil, zero value otherwise.

### GetLinkSettingsOk

`func (o *PagesUpdateRequest) GetLinkSettingsOk() (*PagesUpdateRequestLinkSettings, bool)`

GetLinkSettingsOk returns a tuple with the LinkSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkSettings

`func (o *PagesUpdateRequest) SetLinkSettings(v PagesUpdateRequestLinkSettings)`

SetLinkSettings sets LinkSettings field to given value.

### HasLinkSettings

`func (o *PagesUpdateRequest) HasLinkSettings() bool`

HasLinkSettings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


