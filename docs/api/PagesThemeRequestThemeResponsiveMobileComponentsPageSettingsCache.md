# PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cdn** | Pointer to **bool** | Let CDNs (yours or ours) cache this page when nothing on it varies per visitor. Default false. | [optional] 
**SMaxAge** | Pointer to **int32** | Seconds a CDN may serve its copy. Default 300. | [optional] 
**StaleWhileRevalidate** | Pointer to **int32** | Seconds a CDN may serve a stale copy while it refetches. Default 3600. | [optional] 
**CloudflarePurge** | Pointer to **bool** | Purge your own Cloudflare zone (Integrations → Cloudflare) when the page changes. Default false. | [optional] 
**CloudflarePurgeMode** | Pointer to **string** | files: every URL of the page (base, each language, ?lang&#x3D;), any plan. prefixes: also purge by path prefix (Cloudflare Enterprise). Default files. | [optional] 

## Methods

### NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache

`func NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache() *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache`

NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCacheWithDefaults

`func NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCacheWithDefaults() *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache`

NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCacheWithDefaults instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCdn

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) GetCdn() bool`

GetCdn returns the Cdn field if non-nil, zero value otherwise.

### GetCdnOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) GetCdnOk() (*bool, bool)`

GetCdnOk returns a tuple with the Cdn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCdn

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) SetCdn(v bool)`

SetCdn sets Cdn field to given value.

### HasCdn

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) HasCdn() bool`

HasCdn returns a boolean if a field has been set.

### GetSMaxAge

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) GetSMaxAge() int32`

GetSMaxAge returns the SMaxAge field if non-nil, zero value otherwise.

### GetSMaxAgeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) GetSMaxAgeOk() (*int32, bool)`

GetSMaxAgeOk returns a tuple with the SMaxAge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSMaxAge

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) SetSMaxAge(v int32)`

SetSMaxAge sets SMaxAge field to given value.

### HasSMaxAge

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) HasSMaxAge() bool`

HasSMaxAge returns a boolean if a field has been set.

### GetStaleWhileRevalidate

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) GetStaleWhileRevalidate() int32`

GetStaleWhileRevalidate returns the StaleWhileRevalidate field if non-nil, zero value otherwise.

### GetStaleWhileRevalidateOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) GetStaleWhileRevalidateOk() (*int32, bool)`

GetStaleWhileRevalidateOk returns a tuple with the StaleWhileRevalidate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStaleWhileRevalidate

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) SetStaleWhileRevalidate(v int32)`

SetStaleWhileRevalidate sets StaleWhileRevalidate field to given value.

### HasStaleWhileRevalidate

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) HasStaleWhileRevalidate() bool`

HasStaleWhileRevalidate returns a boolean if a field has been set.

### GetCloudflarePurge

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) GetCloudflarePurge() bool`

GetCloudflarePurge returns the CloudflarePurge field if non-nil, zero value otherwise.

### GetCloudflarePurgeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) GetCloudflarePurgeOk() (*bool, bool)`

GetCloudflarePurgeOk returns a tuple with the CloudflarePurge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudflarePurge

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) SetCloudflarePurge(v bool)`

SetCloudflarePurge sets CloudflarePurge field to given value.

### HasCloudflarePurge

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) HasCloudflarePurge() bool`

HasCloudflarePurge returns a boolean if a field has been set.

### GetCloudflarePurgeMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) GetCloudflarePurgeMode() string`

GetCloudflarePurgeMode returns the CloudflarePurgeMode field if non-nil, zero value otherwise.

### GetCloudflarePurgeModeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) GetCloudflarePurgeModeOk() (*string, bool)`

GetCloudflarePurgeModeOk returns a tuple with the CloudflarePurgeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudflarePurgeMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) SetCloudflarePurgeMode(v string)`

SetCloudflarePurgeMode sets CloudflarePurgeMode field to given value.

### HasCloudflarePurgeMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsCache) HasCloudflarePurgeMode() bool`

HasCloudflarePurgeMode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


