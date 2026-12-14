# PagesUpdateRequestLinkSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LinkRouting** | Pointer to **string** |  | [optional] 
**UtmSource** | Pointer to **string** |  | [optional] 
**UtmMedium** | Pointer to **string** |  | [optional] 
**UtmCampaign** | Pointer to **string** |  | [optional] 
**UtmContent** | Pointer to **string** |  | [optional] 
**DefaultFollow** | Pointer to **string** |  | [optional] 
**AutoSponsored** | Pointer to **bool** |  | [optional] 
**SponsoredDomains** | Pointer to **[]string** |  | [optional] 
**FollowDomains** | Pointer to **[]string** |  | [optional] 
**NofollowDomains** | Pointer to **[]string** |  | [optional] 
**DefaultGate** | Pointer to **string** | Mark every link on the page as sensitive or age-restricted (links can override). | [optional] 
**AttributionDays** | Pointer to **int32** | Credit a sale to the last link clicked within this many days (0 &#x3D; off). | [optional] 

## Methods

### NewPagesUpdateRequestLinkSettings

`func NewPagesUpdateRequestLinkSettings() *PagesUpdateRequestLinkSettings`

NewPagesUpdateRequestLinkSettings instantiates a new PagesUpdateRequestLinkSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesUpdateRequestLinkSettingsWithDefaults

`func NewPagesUpdateRequestLinkSettingsWithDefaults() *PagesUpdateRequestLinkSettings`

NewPagesUpdateRequestLinkSettingsWithDefaults instantiates a new PagesUpdateRequestLinkSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLinkRouting

`func (o *PagesUpdateRequestLinkSettings) GetLinkRouting() string`

GetLinkRouting returns the LinkRouting field if non-nil, zero value otherwise.

### GetLinkRoutingOk

`func (o *PagesUpdateRequestLinkSettings) GetLinkRoutingOk() (*string, bool)`

GetLinkRoutingOk returns a tuple with the LinkRouting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkRouting

`func (o *PagesUpdateRequestLinkSettings) SetLinkRouting(v string)`

SetLinkRouting sets LinkRouting field to given value.

### HasLinkRouting

`func (o *PagesUpdateRequestLinkSettings) HasLinkRouting() bool`

HasLinkRouting returns a boolean if a field has been set.

### GetUtmSource

`func (o *PagesUpdateRequestLinkSettings) GetUtmSource() string`

GetUtmSource returns the UtmSource field if non-nil, zero value otherwise.

### GetUtmSourceOk

`func (o *PagesUpdateRequestLinkSettings) GetUtmSourceOk() (*string, bool)`

GetUtmSourceOk returns a tuple with the UtmSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtmSource

`func (o *PagesUpdateRequestLinkSettings) SetUtmSource(v string)`

SetUtmSource sets UtmSource field to given value.

### HasUtmSource

`func (o *PagesUpdateRequestLinkSettings) HasUtmSource() bool`

HasUtmSource returns a boolean if a field has been set.

### GetUtmMedium

`func (o *PagesUpdateRequestLinkSettings) GetUtmMedium() string`

GetUtmMedium returns the UtmMedium field if non-nil, zero value otherwise.

### GetUtmMediumOk

`func (o *PagesUpdateRequestLinkSettings) GetUtmMediumOk() (*string, bool)`

GetUtmMediumOk returns a tuple with the UtmMedium field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtmMedium

`func (o *PagesUpdateRequestLinkSettings) SetUtmMedium(v string)`

SetUtmMedium sets UtmMedium field to given value.

### HasUtmMedium

`func (o *PagesUpdateRequestLinkSettings) HasUtmMedium() bool`

HasUtmMedium returns a boolean if a field has been set.

### GetUtmCampaign

`func (o *PagesUpdateRequestLinkSettings) GetUtmCampaign() string`

GetUtmCampaign returns the UtmCampaign field if non-nil, zero value otherwise.

### GetUtmCampaignOk

`func (o *PagesUpdateRequestLinkSettings) GetUtmCampaignOk() (*string, bool)`

GetUtmCampaignOk returns a tuple with the UtmCampaign field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtmCampaign

`func (o *PagesUpdateRequestLinkSettings) SetUtmCampaign(v string)`

SetUtmCampaign sets UtmCampaign field to given value.

### HasUtmCampaign

`func (o *PagesUpdateRequestLinkSettings) HasUtmCampaign() bool`

HasUtmCampaign returns a boolean if a field has been set.

### GetUtmContent

`func (o *PagesUpdateRequestLinkSettings) GetUtmContent() string`

GetUtmContent returns the UtmContent field if non-nil, zero value otherwise.

### GetUtmContentOk

`func (o *PagesUpdateRequestLinkSettings) GetUtmContentOk() (*string, bool)`

GetUtmContentOk returns a tuple with the UtmContent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtmContent

`func (o *PagesUpdateRequestLinkSettings) SetUtmContent(v string)`

SetUtmContent sets UtmContent field to given value.

### HasUtmContent

`func (o *PagesUpdateRequestLinkSettings) HasUtmContent() bool`

HasUtmContent returns a boolean if a field has been set.

### GetDefaultFollow

`func (o *PagesUpdateRequestLinkSettings) GetDefaultFollow() string`

GetDefaultFollow returns the DefaultFollow field if non-nil, zero value otherwise.

### GetDefaultFollowOk

`func (o *PagesUpdateRequestLinkSettings) GetDefaultFollowOk() (*string, bool)`

GetDefaultFollowOk returns a tuple with the DefaultFollow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultFollow

`func (o *PagesUpdateRequestLinkSettings) SetDefaultFollow(v string)`

SetDefaultFollow sets DefaultFollow field to given value.

### HasDefaultFollow

`func (o *PagesUpdateRequestLinkSettings) HasDefaultFollow() bool`

HasDefaultFollow returns a boolean if a field has been set.

### GetAutoSponsored

`func (o *PagesUpdateRequestLinkSettings) GetAutoSponsored() bool`

GetAutoSponsored returns the AutoSponsored field if non-nil, zero value otherwise.

### GetAutoSponsoredOk

`func (o *PagesUpdateRequestLinkSettings) GetAutoSponsoredOk() (*bool, bool)`

GetAutoSponsoredOk returns a tuple with the AutoSponsored field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoSponsored

`func (o *PagesUpdateRequestLinkSettings) SetAutoSponsored(v bool)`

SetAutoSponsored sets AutoSponsored field to given value.

### HasAutoSponsored

`func (o *PagesUpdateRequestLinkSettings) HasAutoSponsored() bool`

HasAutoSponsored returns a boolean if a field has been set.

### GetSponsoredDomains

`func (o *PagesUpdateRequestLinkSettings) GetSponsoredDomains() []string`

GetSponsoredDomains returns the SponsoredDomains field if non-nil, zero value otherwise.

### GetSponsoredDomainsOk

`func (o *PagesUpdateRequestLinkSettings) GetSponsoredDomainsOk() (*[]string, bool)`

GetSponsoredDomainsOk returns a tuple with the SponsoredDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSponsoredDomains

`func (o *PagesUpdateRequestLinkSettings) SetSponsoredDomains(v []string)`

SetSponsoredDomains sets SponsoredDomains field to given value.

### HasSponsoredDomains

`func (o *PagesUpdateRequestLinkSettings) HasSponsoredDomains() bool`

HasSponsoredDomains returns a boolean if a field has been set.

### GetFollowDomains

`func (o *PagesUpdateRequestLinkSettings) GetFollowDomains() []string`

GetFollowDomains returns the FollowDomains field if non-nil, zero value otherwise.

### GetFollowDomainsOk

`func (o *PagesUpdateRequestLinkSettings) GetFollowDomainsOk() (*[]string, bool)`

GetFollowDomainsOk returns a tuple with the FollowDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFollowDomains

`func (o *PagesUpdateRequestLinkSettings) SetFollowDomains(v []string)`

SetFollowDomains sets FollowDomains field to given value.

### HasFollowDomains

`func (o *PagesUpdateRequestLinkSettings) HasFollowDomains() bool`

HasFollowDomains returns a boolean if a field has been set.

### GetNofollowDomains

`func (o *PagesUpdateRequestLinkSettings) GetNofollowDomains() []string`

GetNofollowDomains returns the NofollowDomains field if non-nil, zero value otherwise.

### GetNofollowDomainsOk

`func (o *PagesUpdateRequestLinkSettings) GetNofollowDomainsOk() (*[]string, bool)`

GetNofollowDomainsOk returns a tuple with the NofollowDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNofollowDomains

`func (o *PagesUpdateRequestLinkSettings) SetNofollowDomains(v []string)`

SetNofollowDomains sets NofollowDomains field to given value.

### HasNofollowDomains

`func (o *PagesUpdateRequestLinkSettings) HasNofollowDomains() bool`

HasNofollowDomains returns a boolean if a field has been set.

### GetDefaultGate

`func (o *PagesUpdateRequestLinkSettings) GetDefaultGate() string`

GetDefaultGate returns the DefaultGate field if non-nil, zero value otherwise.

### GetDefaultGateOk

`func (o *PagesUpdateRequestLinkSettings) GetDefaultGateOk() (*string, bool)`

GetDefaultGateOk returns a tuple with the DefaultGate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultGate

`func (o *PagesUpdateRequestLinkSettings) SetDefaultGate(v string)`

SetDefaultGate sets DefaultGate field to given value.

### HasDefaultGate

`func (o *PagesUpdateRequestLinkSettings) HasDefaultGate() bool`

HasDefaultGate returns a boolean if a field has been set.

### GetAttributionDays

`func (o *PagesUpdateRequestLinkSettings) GetAttributionDays() int32`

GetAttributionDays returns the AttributionDays field if non-nil, zero value otherwise.

### GetAttributionDaysOk

`func (o *PagesUpdateRequestLinkSettings) GetAttributionDaysOk() (*int32, bool)`

GetAttributionDaysOk returns a tuple with the AttributionDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributionDays

`func (o *PagesUpdateRequestLinkSettings) SetAttributionDays(v int32)`

SetAttributionDays sets AttributionDays field to given value.

### HasAttributionDays

`func (o *PagesUpdateRequestLinkSettings) HasAttributionDays() bool`

HasAttributionDays returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


