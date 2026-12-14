# PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LinkDetailRange** | Pointer to **string** | Range a link’s detail opens on. Default 30d. | [optional] 
**Campaigns** | Pointer to **bool** | Show a Campaigns table (utm_source / medium / campaign on visits). Default false. | [optional] 
**Geo** | Pointer to **string** | Places below country level. Default country (no extra table). | [optional] 
**Funnel** | Pointer to **bool** | Show the view → product click → checkout → paid funnel and revenue by source. Default false. | [optional] 
**Digest** | Pointer to **string** | The email summary: weekly (Mondays, last 7 days) or monthly (first Monday, last 28 days). Default weekly. | [optional] 
**DigestRecipients** | Pointer to **string** | Extra addresses for the summary, comma-separated. The account email always gets it. | [optional] 
**DigestTopLinks** | Pointer to **bool** | Summary: list the top links. Default false. | [optional] 
**DigestCountries** | Pointer to **bool** | Summary: list the top countries. Default false. | [optional] 

## Methods

### NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics

`func NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics() *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics`

NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalyticsWithDefaults

`func NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalyticsWithDefaults() *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics`

NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalyticsWithDefaults instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLinkDetailRange

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetLinkDetailRange() string`

GetLinkDetailRange returns the LinkDetailRange field if non-nil, zero value otherwise.

### GetLinkDetailRangeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetLinkDetailRangeOk() (*string, bool)`

GetLinkDetailRangeOk returns a tuple with the LinkDetailRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkDetailRange

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) SetLinkDetailRange(v string)`

SetLinkDetailRange sets LinkDetailRange field to given value.

### HasLinkDetailRange

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) HasLinkDetailRange() bool`

HasLinkDetailRange returns a boolean if a field has been set.

### GetCampaigns

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetCampaigns() bool`

GetCampaigns returns the Campaigns field if non-nil, zero value otherwise.

### GetCampaignsOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetCampaignsOk() (*bool, bool)`

GetCampaignsOk returns a tuple with the Campaigns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCampaigns

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) SetCampaigns(v bool)`

SetCampaigns sets Campaigns field to given value.

### HasCampaigns

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) HasCampaigns() bool`

HasCampaigns returns a boolean if a field has been set.

### GetGeo

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetGeo() string`

GetGeo returns the Geo field if non-nil, zero value otherwise.

### GetGeoOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetGeoOk() (*string, bool)`

GetGeoOk returns a tuple with the Geo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeo

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) SetGeo(v string)`

SetGeo sets Geo field to given value.

### HasGeo

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) HasGeo() bool`

HasGeo returns a boolean if a field has been set.

### GetFunnel

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetFunnel() bool`

GetFunnel returns the Funnel field if non-nil, zero value otherwise.

### GetFunnelOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetFunnelOk() (*bool, bool)`

GetFunnelOk returns a tuple with the Funnel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFunnel

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) SetFunnel(v bool)`

SetFunnel sets Funnel field to given value.

### HasFunnel

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) HasFunnel() bool`

HasFunnel returns a boolean if a field has been set.

### GetDigest

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetDigest() string`

GetDigest returns the Digest field if non-nil, zero value otherwise.

### GetDigestOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetDigestOk() (*string, bool)`

GetDigestOk returns a tuple with the Digest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDigest

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) SetDigest(v string)`

SetDigest sets Digest field to given value.

### HasDigest

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) HasDigest() bool`

HasDigest returns a boolean if a field has been set.

### GetDigestRecipients

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetDigestRecipients() string`

GetDigestRecipients returns the DigestRecipients field if non-nil, zero value otherwise.

### GetDigestRecipientsOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetDigestRecipientsOk() (*string, bool)`

GetDigestRecipientsOk returns a tuple with the DigestRecipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDigestRecipients

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) SetDigestRecipients(v string)`

SetDigestRecipients sets DigestRecipients field to given value.

### HasDigestRecipients

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) HasDigestRecipients() bool`

HasDigestRecipients returns a boolean if a field has been set.

### GetDigestTopLinks

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetDigestTopLinks() bool`

GetDigestTopLinks returns the DigestTopLinks field if non-nil, zero value otherwise.

### GetDigestTopLinksOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetDigestTopLinksOk() (*bool, bool)`

GetDigestTopLinksOk returns a tuple with the DigestTopLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDigestTopLinks

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) SetDigestTopLinks(v bool)`

SetDigestTopLinks sets DigestTopLinks field to given value.

### HasDigestTopLinks

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) HasDigestTopLinks() bool`

HasDigestTopLinks returns a boolean if a field has been set.

### GetDigestCountries

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetDigestCountries() bool`

GetDigestCountries returns the DigestCountries field if non-nil, zero value otherwise.

### GetDigestCountriesOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) GetDigestCountriesOk() (*bool, bool)`

GetDigestCountriesOk returns a tuple with the DigestCountries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDigestCountries

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) SetDigestCountries(v bool)`

SetDigestCountries sets DigestCountries field to given value.

### HasDigestCountries

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAnalytics) HasDigestCountries() bool`

HasDigestCountries returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


