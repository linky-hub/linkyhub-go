# PagesPlanRequestLinkSettings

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

### NewPagesPlanRequestLinkSettings

`func NewPagesPlanRequestLinkSettings() *PagesPlanRequestLinkSettings`

NewPagesPlanRequestLinkSettings instantiates a new PagesPlanRequestLinkSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesPlanRequestLinkSettingsWithDefaults

`func NewPagesPlanRequestLinkSettingsWithDefaults() *PagesPlanRequestLinkSettings`

NewPagesPlanRequestLinkSettingsWithDefaults instantiates a new PagesPlanRequestLinkSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLinkRouting

`func (o *PagesPlanRequestLinkSettings) GetLinkRouting() string`

GetLinkRouting returns the LinkRouting field if non-nil, zero value otherwise.

### GetLinkRoutingOk

`func (o *PagesPlanRequestLinkSettings) GetLinkRoutingOk() (*string, bool)`

GetLinkRoutingOk returns a tuple with the LinkRouting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkRouting

`func (o *PagesPlanRequestLinkSettings) SetLinkRouting(v string)`

SetLinkRouting sets LinkRouting field to given value.

### HasLinkRouting

`func (o *PagesPlanRequestLinkSettings) HasLinkRouting() bool`

HasLinkRouting returns a boolean if a field has been set.

### GetUtmSource

`func (o *PagesPlanRequestLinkSettings) GetUtmSource() string`

GetUtmSource returns the UtmSource field if non-nil, zero value otherwise.

### GetUtmSourceOk

`func (o *PagesPlanRequestLinkSettings) GetUtmSourceOk() (*string, bool)`

GetUtmSourceOk returns a tuple with the UtmSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtmSource

`func (o *PagesPlanRequestLinkSettings) SetUtmSource(v string)`

SetUtmSource sets UtmSource field to given value.

### HasUtmSource

`func (o *PagesPlanRequestLinkSettings) HasUtmSource() bool`

HasUtmSource returns a boolean if a field has been set.

### GetUtmMedium

`func (o *PagesPlanRequestLinkSettings) GetUtmMedium() string`

GetUtmMedium returns the UtmMedium field if non-nil, zero value otherwise.

### GetUtmMediumOk

`func (o *PagesPlanRequestLinkSettings) GetUtmMediumOk() (*string, bool)`

GetUtmMediumOk returns a tuple with the UtmMedium field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtmMedium

`func (o *PagesPlanRequestLinkSettings) SetUtmMedium(v string)`

SetUtmMedium sets UtmMedium field to given value.

### HasUtmMedium

`func (o *PagesPlanRequestLinkSettings) HasUtmMedium() bool`

HasUtmMedium returns a boolean if a field has been set.

### GetUtmCampaign

`func (o *PagesPlanRequestLinkSettings) GetUtmCampaign() string`

GetUtmCampaign returns the UtmCampaign field if non-nil, zero value otherwise.

### GetUtmCampaignOk

`func (o *PagesPlanRequestLinkSettings) GetUtmCampaignOk() (*string, bool)`

GetUtmCampaignOk returns a tuple with the UtmCampaign field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtmCampaign

`func (o *PagesPlanRequestLinkSettings) SetUtmCampaign(v string)`

SetUtmCampaign sets UtmCampaign field to given value.

### HasUtmCampaign

`func (o *PagesPlanRequestLinkSettings) HasUtmCampaign() bool`

HasUtmCampaign returns a boolean if a field has been set.

### GetUtmContent

`func (o *PagesPlanRequestLinkSettings) GetUtmContent() string`

GetUtmContent returns the UtmContent field if non-nil, zero value otherwise.

### GetUtmContentOk

`func (o *PagesPlanRequestLinkSettings) GetUtmContentOk() (*string, bool)`

GetUtmContentOk returns a tuple with the UtmContent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtmContent

`func (o *PagesPlanRequestLinkSettings) SetUtmContent(v string)`

SetUtmContent sets UtmContent field to given value.

### HasUtmContent

`func (o *PagesPlanRequestLinkSettings) HasUtmContent() bool`

HasUtmContent returns a boolean if a field has been set.

### GetDefaultFollow

`func (o *PagesPlanRequestLinkSettings) GetDefaultFollow() string`

GetDefaultFollow returns the DefaultFollow field if non-nil, zero value otherwise.

### GetDefaultFollowOk

`func (o *PagesPlanRequestLinkSettings) GetDefaultFollowOk() (*string, bool)`

GetDefaultFollowOk returns a tuple with the DefaultFollow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultFollow

`func (o *PagesPlanRequestLinkSettings) SetDefaultFollow(v string)`

SetDefaultFollow sets DefaultFollow field to given value.

### HasDefaultFollow

`func (o *PagesPlanRequestLinkSettings) HasDefaultFollow() bool`

HasDefaultFollow returns a boolean if a field has been set.

### GetAutoSponsored

`func (o *PagesPlanRequestLinkSettings) GetAutoSponsored() bool`

GetAutoSponsored returns the AutoSponsored field if non-nil, zero value otherwise.

### GetAutoSponsoredOk

`func (o *PagesPlanRequestLinkSettings) GetAutoSponsoredOk() (*bool, bool)`

GetAutoSponsoredOk returns a tuple with the AutoSponsored field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoSponsored

`func (o *PagesPlanRequestLinkSettings) SetAutoSponsored(v bool)`

SetAutoSponsored sets AutoSponsored field to given value.

### HasAutoSponsored

`func (o *PagesPlanRequestLinkSettings) HasAutoSponsored() bool`

HasAutoSponsored returns a boolean if a field has been set.

### GetSponsoredDomains

`func (o *PagesPlanRequestLinkSettings) GetSponsoredDomains() []string`

GetSponsoredDomains returns the SponsoredDomains field if non-nil, zero value otherwise.

### GetSponsoredDomainsOk

`func (o *PagesPlanRequestLinkSettings) GetSponsoredDomainsOk() (*[]string, bool)`

GetSponsoredDomainsOk returns a tuple with the SponsoredDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSponsoredDomains

`func (o *PagesPlanRequestLinkSettings) SetSponsoredDomains(v []string)`

SetSponsoredDomains sets SponsoredDomains field to given value.

### HasSponsoredDomains

`func (o *PagesPlanRequestLinkSettings) HasSponsoredDomains() bool`

HasSponsoredDomains returns a boolean if a field has been set.

### GetFollowDomains

`func (o *PagesPlanRequestLinkSettings) GetFollowDomains() []string`

GetFollowDomains returns the FollowDomains field if non-nil, zero value otherwise.

### GetFollowDomainsOk

`func (o *PagesPlanRequestLinkSettings) GetFollowDomainsOk() (*[]string, bool)`

GetFollowDomainsOk returns a tuple with the FollowDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFollowDomains

`func (o *PagesPlanRequestLinkSettings) SetFollowDomains(v []string)`

SetFollowDomains sets FollowDomains field to given value.

### HasFollowDomains

`func (o *PagesPlanRequestLinkSettings) HasFollowDomains() bool`

HasFollowDomains returns a boolean if a field has been set.

### GetNofollowDomains

`func (o *PagesPlanRequestLinkSettings) GetNofollowDomains() []string`

GetNofollowDomains returns the NofollowDomains field if non-nil, zero value otherwise.

### GetNofollowDomainsOk

`func (o *PagesPlanRequestLinkSettings) GetNofollowDomainsOk() (*[]string, bool)`

GetNofollowDomainsOk returns a tuple with the NofollowDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNofollowDomains

`func (o *PagesPlanRequestLinkSettings) SetNofollowDomains(v []string)`

SetNofollowDomains sets NofollowDomains field to given value.

### HasNofollowDomains

`func (o *PagesPlanRequestLinkSettings) HasNofollowDomains() bool`

HasNofollowDomains returns a boolean if a field has been set.

### GetDefaultGate

`func (o *PagesPlanRequestLinkSettings) GetDefaultGate() string`

GetDefaultGate returns the DefaultGate field if non-nil, zero value otherwise.

### GetDefaultGateOk

`func (o *PagesPlanRequestLinkSettings) GetDefaultGateOk() (*string, bool)`

GetDefaultGateOk returns a tuple with the DefaultGate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultGate

`func (o *PagesPlanRequestLinkSettings) SetDefaultGate(v string)`

SetDefaultGate sets DefaultGate field to given value.

### HasDefaultGate

`func (o *PagesPlanRequestLinkSettings) HasDefaultGate() bool`

HasDefaultGate returns a boolean if a field has been set.

### GetAttributionDays

`func (o *PagesPlanRequestLinkSettings) GetAttributionDays() int32`

GetAttributionDays returns the AttributionDays field if non-nil, zero value otherwise.

### GetAttributionDaysOk

`func (o *PagesPlanRequestLinkSettings) GetAttributionDaysOk() (*int32, bool)`

GetAttributionDaysOk returns a tuple with the AttributionDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributionDays

`func (o *PagesPlanRequestLinkSettings) SetAttributionDays(v int32)`

SetAttributionDays sets AttributionDays field to given value.

### HasAttributionDays

`func (o *PagesPlanRequestLinkSettings) HasAttributionDays() bool`

HasAttributionDays returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


