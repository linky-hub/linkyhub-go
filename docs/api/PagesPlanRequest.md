# PagesPlanRequest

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
**Prune** | Pointer to **bool** | Remove blocks that have no key. Default false: they are left alone and listed as unmanaged. | [optional] 
**PruneFields** | Pointer to **bool** | Clear block settings the live block has but the spec leaves out (default false: omitted settings are kept). null on a setting always clears it. | [optional] 
**AllowEmpty** | Pointer to **bool** | Allow new blocks whose required content is empty. | [optional] 
**Draft** | Pointer to **bool** | Compare with (plan) or write to (apply) the page’s draft instead of the live page. | [optional] 

## Methods

### NewPagesPlanRequest

`func NewPagesPlanRequest(blocks []PagesPlanRequestBlocksInner, ) *PagesPlanRequest`

NewPagesPlanRequest instantiates a new PagesPlanRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesPlanRequestWithDefaults

`func NewPagesPlanRequestWithDefaults() *PagesPlanRequest`

NewPagesPlanRequestWithDefaults instantiates a new PagesPlanRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsername

`func (o *PagesPlanRequest) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *PagesPlanRequest) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *PagesPlanRequest) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *PagesPlanRequest) HasUsername() bool`

HasUsername returns a boolean if a field has been set.

### GetProfile

`func (o *PagesPlanRequest) GetProfile() PagesPlanRequestProfile`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *PagesPlanRequest) GetProfileOk() (*PagesPlanRequestProfile, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *PagesPlanRequest) SetProfile(v PagesPlanRequestProfile)`

SetProfile sets Profile field to given value.

### HasProfile

`func (o *PagesPlanRequest) HasProfile() bool`

HasProfile returns a boolean if a field has been set.

### GetTheme

`func (o *PagesPlanRequest) GetTheme() PagesPlanRequestTheme`

GetTheme returns the Theme field if non-nil, zero value otherwise.

### GetThemeOk

`func (o *PagesPlanRequest) GetThemeOk() (*PagesPlanRequestTheme, bool)`

GetThemeOk returns a tuple with the Theme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTheme

`func (o *PagesPlanRequest) SetTheme(v PagesPlanRequestTheme)`

SetTheme sets Theme field to given value.

### HasTheme

`func (o *PagesPlanRequest) HasTheme() bool`

HasTheme returns a boolean if a field has been set.

### GetSeo

`func (o *PagesPlanRequest) GetSeo() PagesPlanRequestSeo`

GetSeo returns the Seo field if non-nil, zero value otherwise.

### GetSeoOk

`func (o *PagesPlanRequest) GetSeoOk() (*PagesPlanRequestSeo, bool)`

GetSeoOk returns a tuple with the Seo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeo

`func (o *PagesPlanRequest) SetSeo(v PagesPlanRequestSeo)`

SetSeo sets Seo field to given value.

### HasSeo

`func (o *PagesPlanRequest) HasSeo() bool`

HasSeo returns a boolean if a field has been set.

### GetHideBranding

`func (o *PagesPlanRequest) GetHideBranding() bool`

GetHideBranding returns the HideBranding field if non-nil, zero value otherwise.

### GetHideBrandingOk

`func (o *PagesPlanRequest) GetHideBrandingOk() (*bool, bool)`

GetHideBrandingOk returns a tuple with the HideBranding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHideBranding

`func (o *PagesPlanRequest) SetHideBranding(v bool)`

SetHideBranding sets HideBranding field to given value.

### HasHideBranding

`func (o *PagesPlanRequest) HasHideBranding() bool`

HasHideBranding returns a boolean if a field has been set.

### GetSite

`func (o *PagesPlanRequest) GetSite() string`

GetSite returns the Site field if non-nil, zero value otherwise.

### GetSiteOk

`func (o *PagesPlanRequest) GetSiteOk() (*string, bool)`

GetSiteOk returns a tuple with the Site field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSite

`func (o *PagesPlanRequest) SetSite(v string)`

SetSite sets Site field to given value.

### HasSite

`func (o *PagesPlanRequest) HasSite() bool`

HasSite returns a boolean if a field has been set.

### SetSiteNil

`func (o *PagesPlanRequest) SetSiteNil(b bool)`

 SetSiteNil sets the value for Site to be an explicit nil

### UnsetSite
`func (o *PagesPlanRequest) UnsetSite()`

UnsetSite ensures that no value is present for Site, not even an explicit nil
### GetLinkSettings

`func (o *PagesPlanRequest) GetLinkSettings() PagesPlanRequestLinkSettings`

GetLinkSettings returns the LinkSettings field if non-nil, zero value otherwise.

### GetLinkSettingsOk

`func (o *PagesPlanRequest) GetLinkSettingsOk() (*PagesPlanRequestLinkSettings, bool)`

GetLinkSettingsOk returns a tuple with the LinkSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkSettings

`func (o *PagesPlanRequest) SetLinkSettings(v PagesPlanRequestLinkSettings)`

SetLinkSettings sets LinkSettings field to given value.

### HasLinkSettings

`func (o *PagesPlanRequest) HasLinkSettings() bool`

HasLinkSettings returns a boolean if a field has been set.

### GetBlocks

`func (o *PagesPlanRequest) GetBlocks() []PagesPlanRequestBlocksInner`

GetBlocks returns the Blocks field if non-nil, zero value otherwise.

### GetBlocksOk

`func (o *PagesPlanRequest) GetBlocksOk() (*[]PagesPlanRequestBlocksInner, bool)`

GetBlocksOk returns a tuple with the Blocks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlocks

`func (o *PagesPlanRequest) SetBlocks(v []PagesPlanRequestBlocksInner)`

SetBlocks sets Blocks field to given value.


### GetPrune

`func (o *PagesPlanRequest) GetPrune() bool`

GetPrune returns the Prune field if non-nil, zero value otherwise.

### GetPruneOk

`func (o *PagesPlanRequest) GetPruneOk() (*bool, bool)`

GetPruneOk returns a tuple with the Prune field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrune

`func (o *PagesPlanRequest) SetPrune(v bool)`

SetPrune sets Prune field to given value.

### HasPrune

`func (o *PagesPlanRequest) HasPrune() bool`

HasPrune returns a boolean if a field has been set.

### GetPruneFields

`func (o *PagesPlanRequest) GetPruneFields() bool`

GetPruneFields returns the PruneFields field if non-nil, zero value otherwise.

### GetPruneFieldsOk

`func (o *PagesPlanRequest) GetPruneFieldsOk() (*bool, bool)`

GetPruneFieldsOk returns a tuple with the PruneFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPruneFields

`func (o *PagesPlanRequest) SetPruneFields(v bool)`

SetPruneFields sets PruneFields field to given value.

### HasPruneFields

`func (o *PagesPlanRequest) HasPruneFields() bool`

HasPruneFields returns a boolean if a field has been set.

### GetAllowEmpty

`func (o *PagesPlanRequest) GetAllowEmpty() bool`

GetAllowEmpty returns the AllowEmpty field if non-nil, zero value otherwise.

### GetAllowEmptyOk

`func (o *PagesPlanRequest) GetAllowEmptyOk() (*bool, bool)`

GetAllowEmptyOk returns a tuple with the AllowEmpty field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowEmpty

`func (o *PagesPlanRequest) SetAllowEmpty(v bool)`

SetAllowEmpty sets AllowEmpty field to given value.

### HasAllowEmpty

`func (o *PagesPlanRequest) HasAllowEmpty() bool`

HasAllowEmpty returns a boolean if a field has been set.

### GetDraft

`func (o *PagesPlanRequest) GetDraft() bool`

GetDraft returns the Draft field if non-nil, zero value otherwise.

### GetDraftOk

`func (o *PagesPlanRequest) GetDraftOk() (*bool, bool)`

GetDraftOk returns a tuple with the Draft field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDraft

`func (o *PagesPlanRequest) SetDraft(v bool)`

SetDraft sets Draft field to given value.

### HasDraft

`func (o *PagesPlanRequest) HasDraft() bool`

HasDraft returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


