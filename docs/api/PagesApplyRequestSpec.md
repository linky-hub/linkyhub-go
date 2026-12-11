# PagesApplyRequestSpec

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Username** | Pointer to **string** | A guard: apply refuses when it is not the page owner’s username. | [optional] 
**Profile** | Pointer to [**PagesPlanRequestProfile**](PagesPlanRequestProfile.md) |  | [optional] 
**Theme** | Pointer to [**PagesPlanRequestTheme**](PagesPlanRequestTheme.md) |  | [optional] 
**Seo** | Pointer to [**PagesPlanRequestSeo**](PagesPlanRequestSeo.md) |  | [optional] 
**HideBranding** | Pointer to **bool** |  | [optional] 
**Site** | Pointer to **NullableString** | Where the page lives on your own site (Pro); null clears it. See /site. | [optional] 
**LinkSettings** | Pointer to [**PagesPlanRequestLinkSettings**](PagesPlanRequestLinkSettings.md) |  | [optional] 
**Blocks** | [**[]PagesPlanRequestBlocksInner**](PagesPlanRequestBlocksInner.md) |  | 

## Methods

### NewPagesApplyRequestSpec

`func NewPagesApplyRequestSpec(blocks []PagesPlanRequestBlocksInner, ) *PagesApplyRequestSpec`

NewPagesApplyRequestSpec instantiates a new PagesApplyRequestSpec object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesApplyRequestSpecWithDefaults

`func NewPagesApplyRequestSpecWithDefaults() *PagesApplyRequestSpec`

NewPagesApplyRequestSpecWithDefaults instantiates a new PagesApplyRequestSpec object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsername

`func (o *PagesApplyRequestSpec) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *PagesApplyRequestSpec) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *PagesApplyRequestSpec) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *PagesApplyRequestSpec) HasUsername() bool`

HasUsername returns a boolean if a field has been set.

### GetProfile

`func (o *PagesApplyRequestSpec) GetProfile() PagesPlanRequestProfile`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *PagesApplyRequestSpec) GetProfileOk() (*PagesPlanRequestProfile, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *PagesApplyRequestSpec) SetProfile(v PagesPlanRequestProfile)`

SetProfile sets Profile field to given value.

### HasProfile

`func (o *PagesApplyRequestSpec) HasProfile() bool`

HasProfile returns a boolean if a field has been set.

### GetTheme

`func (o *PagesApplyRequestSpec) GetTheme() PagesPlanRequestTheme`

GetTheme returns the Theme field if non-nil, zero value otherwise.

### GetThemeOk

`func (o *PagesApplyRequestSpec) GetThemeOk() (*PagesPlanRequestTheme, bool)`

GetThemeOk returns a tuple with the Theme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTheme

`func (o *PagesApplyRequestSpec) SetTheme(v PagesPlanRequestTheme)`

SetTheme sets Theme field to given value.

### HasTheme

`func (o *PagesApplyRequestSpec) HasTheme() bool`

HasTheme returns a boolean if a field has been set.

### GetSeo

`func (o *PagesApplyRequestSpec) GetSeo() PagesPlanRequestSeo`

GetSeo returns the Seo field if non-nil, zero value otherwise.

### GetSeoOk

`func (o *PagesApplyRequestSpec) GetSeoOk() (*PagesPlanRequestSeo, bool)`

GetSeoOk returns a tuple with the Seo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeo

`func (o *PagesApplyRequestSpec) SetSeo(v PagesPlanRequestSeo)`

SetSeo sets Seo field to given value.

### HasSeo

`func (o *PagesApplyRequestSpec) HasSeo() bool`

HasSeo returns a boolean if a field has been set.

### GetHideBranding

`func (o *PagesApplyRequestSpec) GetHideBranding() bool`

GetHideBranding returns the HideBranding field if non-nil, zero value otherwise.

### GetHideBrandingOk

`func (o *PagesApplyRequestSpec) GetHideBrandingOk() (*bool, bool)`

GetHideBrandingOk returns a tuple with the HideBranding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHideBranding

`func (o *PagesApplyRequestSpec) SetHideBranding(v bool)`

SetHideBranding sets HideBranding field to given value.

### HasHideBranding

`func (o *PagesApplyRequestSpec) HasHideBranding() bool`

HasHideBranding returns a boolean if a field has been set.

### GetSite

`func (o *PagesApplyRequestSpec) GetSite() string`

GetSite returns the Site field if non-nil, zero value otherwise.

### GetSiteOk

`func (o *PagesApplyRequestSpec) GetSiteOk() (*string, bool)`

GetSiteOk returns a tuple with the Site field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSite

`func (o *PagesApplyRequestSpec) SetSite(v string)`

SetSite sets Site field to given value.

### HasSite

`func (o *PagesApplyRequestSpec) HasSite() bool`

HasSite returns a boolean if a field has been set.

### SetSiteNil

`func (o *PagesApplyRequestSpec) SetSiteNil(b bool)`

 SetSiteNil sets the value for Site to be an explicit nil

### UnsetSite
`func (o *PagesApplyRequestSpec) UnsetSite()`

UnsetSite ensures that no value is present for Site, not even an explicit nil
### GetLinkSettings

`func (o *PagesApplyRequestSpec) GetLinkSettings() PagesPlanRequestLinkSettings`

GetLinkSettings returns the LinkSettings field if non-nil, zero value otherwise.

### GetLinkSettingsOk

`func (o *PagesApplyRequestSpec) GetLinkSettingsOk() (*PagesPlanRequestLinkSettings, bool)`

GetLinkSettingsOk returns a tuple with the LinkSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkSettings

`func (o *PagesApplyRequestSpec) SetLinkSettings(v PagesPlanRequestLinkSettings)`

SetLinkSettings sets LinkSettings field to given value.

### HasLinkSettings

`func (o *PagesApplyRequestSpec) HasLinkSettings() bool`

HasLinkSettings returns a boolean if a field has been set.

### GetBlocks

`func (o *PagesApplyRequestSpec) GetBlocks() []PagesPlanRequestBlocksInner`

GetBlocks returns the Blocks field if non-nil, zero value otherwise.

### GetBlocksOk

`func (o *PagesApplyRequestSpec) GetBlocksOk() (*[]PagesPlanRequestBlocksInner, bool)`

GetBlocksOk returns a tuple with the Blocks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlocks

`func (o *PagesApplyRequestSpec) SetBlocks(v []PagesPlanRequestBlocksInner)`

SetBlocks sets Blocks field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


