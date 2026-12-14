# PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Mode** | Pointer to **string** | banner: tracking pixels load only after the visitor accepts. Default none (pixels load at once). | [optional] 
**Regions** | Pointer to **string** | Who sees the banner: everyone, or only visitors in the EU/EEA, UK and Switzerland (unknown country counts as EU). Default eu-uk. | [optional] 
**RememberDays** | Pointer to **int32** | Days a choice is remembered. Default 180. | [optional] 
**Position** | Pointer to **string** | Where the banner sits. Default bottom. | [optional] 
**Style** | Pointer to **string** | Full-width bar or a floating card. Default bar. | [optional] 
**ShowReject** | Pointer to **bool** | Show a Reject button next to Accept. Default true. | [optional] 
**GoogleConsentMode** | Pointer to **bool** | Load Google Analytics at once in Consent Mode (no cookies until accepted). Default true. | [optional] 
**Granular** | Pointer to **bool** | Banner gets a Preferences panel with an Analytics and a Marketing switch. Default false (Accept/Reject only). | [optional] 
**Provider** | Pointer to **string** | Who asks for consent: builtin (our banner) or the creator’s own consent tool, connected under Pixels. A tool replaces the banner and gates pixels by its own per-category answer; nothing loads until it grants. Default builtin. | [optional] 
**RespectGpc** | Pointer to **bool** | Treat Global Privacy Control / Do Not Track as a reject. Default false. | [optional] 
**GpcScope** | Pointer to **string** | What GPC/DNT rejects: marketing only, or analytics too. Default marketing. | [optional] 
**EuMode** | Pointer to **string** | EU/EEA, UK, Switzerland (and unknown country). Default opt-in. | [optional] 
**UsMode** | Pointer to **string** | US states with privacy laws (all of the US when the state is unknown). Default: as otherMode. | [optional] 
**OtherMode** | Pointer to **string** | Everywhere else. Default opt-in with regions all, else none. | [optional] 
**ReopenLink** | Pointer to **string** | Where the “Cookie settings” link sits once a choice is made (label: consentSettings). Default none; window.lhConsent.open() works either way. | [optional] 
**DoNotSellLink** | Pointer to **bool** | In opt-out regions, show “Do not sell or share my personal information” in the footer (label: doNotSell). Default true. | [optional] 
**ClientGeo** | Pointer to **bool** | When the server cannot place the visitor (a creator proxy that forwards no visitor IP), the browser asks Linky Hub for its own country/state (up to 1.5 s) before falling back to the strictest rules. Default true. | [optional] 
**CmpTimeoutMs** | Pointer to **int32** | With a consent tool: how long to wait for its answer before falling back to our own rule, and only in a detected opt-out region (unknown region stays closed). Default 3000. | [optional] 
**LucidaMode** | Pointer to **string** | Lucida before analytics consent. block: not loaded until granted; cookieless: loads at once, counting anonymously with no lc_* cookies or replay (needs cookieless mode on in the Lucida project), upgraded to full identity when analytics is granted. Default block. | [optional] 
**ReloadOnWithdraw** | Pointer to **bool** | Reload the page after a visitor withdraws consent, as well as revoking at once. Default false. | [optional] 
**Records** | Pointer to **bool** | Keep proof of each choice (pseudonymous id, choices, banner version, region, browser family; no IP). Default false. | [optional] 
**RecordRetentionMonths** | Pointer to **int32** | Months consent records are kept. Default 12. | [optional] 
**GoogleMode** | Pointer to **string** | Consent Mode v2. basic: only Google Analytics loads before consent (as before); advanced: Google Ads and GTM load too, sending cookieless pings until granted. Default basic. | [optional] 
**GoogleUrlPassthrough** | Pointer to **bool** | Consent Mode url_passthrough: carry ad click ids in links while cookies are denied. Default false. | [optional] 
**GoogleAdsDataRedaction** | Pointer to **bool** | Consent Mode ads_data_redaction while ad_storage is denied. Default false. | [optional] 
**GoogleWaitForUpdate** | Pointer to **int32** | Consent Mode wait_for_update in ms (0 &#x3D; off). Default 0. | [optional] 
**GoogleRegionDefaults** | Pointer to **bool** | Apply the denied defaults only to EU/EEA, UK and Switzerland; granted elsewhere. Default false (denied everywhere). | [optional] 

## Methods

### NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent

`func NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent() *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent`

NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsentWithDefaults

`func NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsentWithDefaults() *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent`

NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsentWithDefaults instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetMode() string`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetModeOk() (*string, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetMode(v string)`

SetMode sets Mode field to given value.

### HasMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasMode() bool`

HasMode returns a boolean if a field has been set.

### GetRegions

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetRegions() string`

GetRegions returns the Regions field if non-nil, zero value otherwise.

### GetRegionsOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetRegionsOk() (*string, bool)`

GetRegionsOk returns a tuple with the Regions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegions

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetRegions(v string)`

SetRegions sets Regions field to given value.

### HasRegions

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasRegions() bool`

HasRegions returns a boolean if a field has been set.

### GetRememberDays

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetRememberDays() int32`

GetRememberDays returns the RememberDays field if non-nil, zero value otherwise.

### GetRememberDaysOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetRememberDaysOk() (*int32, bool)`

GetRememberDaysOk returns a tuple with the RememberDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRememberDays

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetRememberDays(v int32)`

SetRememberDays sets RememberDays field to given value.

### HasRememberDays

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasRememberDays() bool`

HasRememberDays returns a boolean if a field has been set.

### GetPosition

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetPosition() string`

GetPosition returns the Position field if non-nil, zero value otherwise.

### GetPositionOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetPositionOk() (*string, bool)`

GetPositionOk returns a tuple with the Position field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPosition

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetPosition(v string)`

SetPosition sets Position field to given value.

### HasPosition

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasPosition() bool`

HasPosition returns a boolean if a field has been set.

### GetStyle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetStyle() string`

GetStyle returns the Style field if non-nil, zero value otherwise.

### GetStyleOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetStyleOk() (*string, bool)`

GetStyleOk returns a tuple with the Style field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStyle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetStyle(v string)`

SetStyle sets Style field to given value.

### HasStyle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasStyle() bool`

HasStyle returns a boolean if a field has been set.

### GetShowReject

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetShowReject() bool`

GetShowReject returns the ShowReject field if non-nil, zero value otherwise.

### GetShowRejectOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetShowRejectOk() (*bool, bool)`

GetShowRejectOk returns a tuple with the ShowReject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowReject

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetShowReject(v bool)`

SetShowReject sets ShowReject field to given value.

### HasShowReject

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasShowReject() bool`

HasShowReject returns a boolean if a field has been set.

### GetGoogleConsentMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGoogleConsentMode() bool`

GetGoogleConsentMode returns the GoogleConsentMode field if non-nil, zero value otherwise.

### GetGoogleConsentModeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGoogleConsentModeOk() (*bool, bool)`

GetGoogleConsentModeOk returns a tuple with the GoogleConsentMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGoogleConsentMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetGoogleConsentMode(v bool)`

SetGoogleConsentMode sets GoogleConsentMode field to given value.

### HasGoogleConsentMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasGoogleConsentMode() bool`

HasGoogleConsentMode returns a boolean if a field has been set.

### GetGranular

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGranular() bool`

GetGranular returns the Granular field if non-nil, zero value otherwise.

### GetGranularOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGranularOk() (*bool, bool)`

GetGranularOk returns a tuple with the Granular field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGranular

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetGranular(v bool)`

SetGranular sets Granular field to given value.

### HasGranular

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasGranular() bool`

HasGranular returns a boolean if a field has been set.

### GetProvider

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### GetRespectGpc

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetRespectGpc() bool`

GetRespectGpc returns the RespectGpc field if non-nil, zero value otherwise.

### GetRespectGpcOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetRespectGpcOk() (*bool, bool)`

GetRespectGpcOk returns a tuple with the RespectGpc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRespectGpc

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetRespectGpc(v bool)`

SetRespectGpc sets RespectGpc field to given value.

### HasRespectGpc

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasRespectGpc() bool`

HasRespectGpc returns a boolean if a field has been set.

### GetGpcScope

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGpcScope() string`

GetGpcScope returns the GpcScope field if non-nil, zero value otherwise.

### GetGpcScopeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGpcScopeOk() (*string, bool)`

GetGpcScopeOk returns a tuple with the GpcScope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGpcScope

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetGpcScope(v string)`

SetGpcScope sets GpcScope field to given value.

### HasGpcScope

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasGpcScope() bool`

HasGpcScope returns a boolean if a field has been set.

### GetEuMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetEuMode() string`

GetEuMode returns the EuMode field if non-nil, zero value otherwise.

### GetEuModeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetEuModeOk() (*string, bool)`

GetEuModeOk returns a tuple with the EuMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEuMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetEuMode(v string)`

SetEuMode sets EuMode field to given value.

### HasEuMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasEuMode() bool`

HasEuMode returns a boolean if a field has been set.

### GetUsMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetUsMode() string`

GetUsMode returns the UsMode field if non-nil, zero value otherwise.

### GetUsModeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetUsModeOk() (*string, bool)`

GetUsModeOk returns a tuple with the UsMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetUsMode(v string)`

SetUsMode sets UsMode field to given value.

### HasUsMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasUsMode() bool`

HasUsMode returns a boolean if a field has been set.

### GetOtherMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetOtherMode() string`

GetOtherMode returns the OtherMode field if non-nil, zero value otherwise.

### GetOtherModeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetOtherModeOk() (*string, bool)`

GetOtherModeOk returns a tuple with the OtherMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOtherMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetOtherMode(v string)`

SetOtherMode sets OtherMode field to given value.

### HasOtherMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasOtherMode() bool`

HasOtherMode returns a boolean if a field has been set.

### GetReopenLink

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetReopenLink() string`

GetReopenLink returns the ReopenLink field if non-nil, zero value otherwise.

### GetReopenLinkOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetReopenLinkOk() (*string, bool)`

GetReopenLinkOk returns a tuple with the ReopenLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReopenLink

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetReopenLink(v string)`

SetReopenLink sets ReopenLink field to given value.

### HasReopenLink

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasReopenLink() bool`

HasReopenLink returns a boolean if a field has been set.

### GetDoNotSellLink

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetDoNotSellLink() bool`

GetDoNotSellLink returns the DoNotSellLink field if non-nil, zero value otherwise.

### GetDoNotSellLinkOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetDoNotSellLinkOk() (*bool, bool)`

GetDoNotSellLinkOk returns a tuple with the DoNotSellLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDoNotSellLink

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetDoNotSellLink(v bool)`

SetDoNotSellLink sets DoNotSellLink field to given value.

### HasDoNotSellLink

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasDoNotSellLink() bool`

HasDoNotSellLink returns a boolean if a field has been set.

### GetClientGeo

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetClientGeo() bool`

GetClientGeo returns the ClientGeo field if non-nil, zero value otherwise.

### GetClientGeoOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetClientGeoOk() (*bool, bool)`

GetClientGeoOk returns a tuple with the ClientGeo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientGeo

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetClientGeo(v bool)`

SetClientGeo sets ClientGeo field to given value.

### HasClientGeo

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasClientGeo() bool`

HasClientGeo returns a boolean if a field has been set.

### GetCmpTimeoutMs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetCmpTimeoutMs() int32`

GetCmpTimeoutMs returns the CmpTimeoutMs field if non-nil, zero value otherwise.

### GetCmpTimeoutMsOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetCmpTimeoutMsOk() (*int32, bool)`

GetCmpTimeoutMsOk returns a tuple with the CmpTimeoutMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCmpTimeoutMs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetCmpTimeoutMs(v int32)`

SetCmpTimeoutMs sets CmpTimeoutMs field to given value.

### HasCmpTimeoutMs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasCmpTimeoutMs() bool`

HasCmpTimeoutMs returns a boolean if a field has been set.

### GetLucidaMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetLucidaMode() string`

GetLucidaMode returns the LucidaMode field if non-nil, zero value otherwise.

### GetLucidaModeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetLucidaModeOk() (*string, bool)`

GetLucidaModeOk returns a tuple with the LucidaMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLucidaMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetLucidaMode(v string)`

SetLucidaMode sets LucidaMode field to given value.

### HasLucidaMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasLucidaMode() bool`

HasLucidaMode returns a boolean if a field has been set.

### GetReloadOnWithdraw

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetReloadOnWithdraw() bool`

GetReloadOnWithdraw returns the ReloadOnWithdraw field if non-nil, zero value otherwise.

### GetReloadOnWithdrawOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetReloadOnWithdrawOk() (*bool, bool)`

GetReloadOnWithdrawOk returns a tuple with the ReloadOnWithdraw field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReloadOnWithdraw

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetReloadOnWithdraw(v bool)`

SetReloadOnWithdraw sets ReloadOnWithdraw field to given value.

### HasReloadOnWithdraw

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasReloadOnWithdraw() bool`

HasReloadOnWithdraw returns a boolean if a field has been set.

### GetRecords

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetRecords() bool`

GetRecords returns the Records field if non-nil, zero value otherwise.

### GetRecordsOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetRecordsOk() (*bool, bool)`

GetRecordsOk returns a tuple with the Records field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecords

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetRecords(v bool)`

SetRecords sets Records field to given value.

### HasRecords

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasRecords() bool`

HasRecords returns a boolean if a field has been set.

### GetRecordRetentionMonths

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetRecordRetentionMonths() int32`

GetRecordRetentionMonths returns the RecordRetentionMonths field if non-nil, zero value otherwise.

### GetRecordRetentionMonthsOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetRecordRetentionMonthsOk() (*int32, bool)`

GetRecordRetentionMonthsOk returns a tuple with the RecordRetentionMonths field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecordRetentionMonths

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetRecordRetentionMonths(v int32)`

SetRecordRetentionMonths sets RecordRetentionMonths field to given value.

### HasRecordRetentionMonths

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasRecordRetentionMonths() bool`

HasRecordRetentionMonths returns a boolean if a field has been set.

### GetGoogleMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGoogleMode() string`

GetGoogleMode returns the GoogleMode field if non-nil, zero value otherwise.

### GetGoogleModeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGoogleModeOk() (*string, bool)`

GetGoogleModeOk returns a tuple with the GoogleMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGoogleMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetGoogleMode(v string)`

SetGoogleMode sets GoogleMode field to given value.

### HasGoogleMode

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasGoogleMode() bool`

HasGoogleMode returns a boolean if a field has been set.

### GetGoogleUrlPassthrough

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGoogleUrlPassthrough() bool`

GetGoogleUrlPassthrough returns the GoogleUrlPassthrough field if non-nil, zero value otherwise.

### GetGoogleUrlPassthroughOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGoogleUrlPassthroughOk() (*bool, bool)`

GetGoogleUrlPassthroughOk returns a tuple with the GoogleUrlPassthrough field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGoogleUrlPassthrough

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetGoogleUrlPassthrough(v bool)`

SetGoogleUrlPassthrough sets GoogleUrlPassthrough field to given value.

### HasGoogleUrlPassthrough

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasGoogleUrlPassthrough() bool`

HasGoogleUrlPassthrough returns a boolean if a field has been set.

### GetGoogleAdsDataRedaction

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGoogleAdsDataRedaction() bool`

GetGoogleAdsDataRedaction returns the GoogleAdsDataRedaction field if non-nil, zero value otherwise.

### GetGoogleAdsDataRedactionOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGoogleAdsDataRedactionOk() (*bool, bool)`

GetGoogleAdsDataRedactionOk returns a tuple with the GoogleAdsDataRedaction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGoogleAdsDataRedaction

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetGoogleAdsDataRedaction(v bool)`

SetGoogleAdsDataRedaction sets GoogleAdsDataRedaction field to given value.

### HasGoogleAdsDataRedaction

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasGoogleAdsDataRedaction() bool`

HasGoogleAdsDataRedaction returns a boolean if a field has been set.

### GetGoogleWaitForUpdate

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGoogleWaitForUpdate() int32`

GetGoogleWaitForUpdate returns the GoogleWaitForUpdate field if non-nil, zero value otherwise.

### GetGoogleWaitForUpdateOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGoogleWaitForUpdateOk() (*int32, bool)`

GetGoogleWaitForUpdateOk returns a tuple with the GoogleWaitForUpdate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGoogleWaitForUpdate

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetGoogleWaitForUpdate(v int32)`

SetGoogleWaitForUpdate sets GoogleWaitForUpdate field to given value.

### HasGoogleWaitForUpdate

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasGoogleWaitForUpdate() bool`

HasGoogleWaitForUpdate returns a boolean if a field has been set.

### GetGoogleRegionDefaults

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGoogleRegionDefaults() bool`

GetGoogleRegionDefaults returns the GoogleRegionDefaults field if non-nil, zero value otherwise.

### GetGoogleRegionDefaultsOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) GetGoogleRegionDefaultsOk() (*bool, bool)`

GetGoogleRegionDefaultsOk returns a tuple with the GoogleRegionDefaults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGoogleRegionDefaults

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) SetGoogleRegionDefaults(v bool)`

SetGoogleRegionDefaults sets GoogleRegionDefaults field to given value.

### HasGoogleRegionDefaults

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsConsent) HasGoogleRegionDefaults() bool`

HasGoogleRegionDefaults returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


