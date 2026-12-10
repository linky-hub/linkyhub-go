# MediaKitUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Headline** | Pointer to **string** |  | [optional] 
**Bio** | Pointer to **string** |  | [optional] 
**AudienceNote** | Pointer to **string** |  | [optional] 
**RateCard** | Pointer to **string** |  | [optional] 
**ContactEmail** | Pointer to **string** | An email, or empty. | [optional] 
**ShowViews** | **bool** |  | 
**ShowClicks** | **bool** |  | 
**ShowCountries** | **bool** |  | 
**ShowDevices** | **bool** |  | 
**ShowTopLinks** | **bool** |  | 
**ShowSubscriberCount** | **bool** |  | 
**IsPublished** | **bool** |  | 

## Methods

### NewMediaKitUpdateRequest

`func NewMediaKitUpdateRequest(showViews bool, showClicks bool, showCountries bool, showDevices bool, showTopLinks bool, showSubscriberCount bool, isPublished bool, ) *MediaKitUpdateRequest`

NewMediaKitUpdateRequest instantiates a new MediaKitUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMediaKitUpdateRequestWithDefaults

`func NewMediaKitUpdateRequestWithDefaults() *MediaKitUpdateRequest`

NewMediaKitUpdateRequestWithDefaults instantiates a new MediaKitUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHeadline

`func (o *MediaKitUpdateRequest) GetHeadline() string`

GetHeadline returns the Headline field if non-nil, zero value otherwise.

### GetHeadlineOk

`func (o *MediaKitUpdateRequest) GetHeadlineOk() (*string, bool)`

GetHeadlineOk returns a tuple with the Headline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeadline

`func (o *MediaKitUpdateRequest) SetHeadline(v string)`

SetHeadline sets Headline field to given value.

### HasHeadline

`func (o *MediaKitUpdateRequest) HasHeadline() bool`

HasHeadline returns a boolean if a field has been set.

### GetBio

`func (o *MediaKitUpdateRequest) GetBio() string`

GetBio returns the Bio field if non-nil, zero value otherwise.

### GetBioOk

`func (o *MediaKitUpdateRequest) GetBioOk() (*string, bool)`

GetBioOk returns a tuple with the Bio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBio

`func (o *MediaKitUpdateRequest) SetBio(v string)`

SetBio sets Bio field to given value.

### HasBio

`func (o *MediaKitUpdateRequest) HasBio() bool`

HasBio returns a boolean if a field has been set.

### GetAudienceNote

`func (o *MediaKitUpdateRequest) GetAudienceNote() string`

GetAudienceNote returns the AudienceNote field if non-nil, zero value otherwise.

### GetAudienceNoteOk

`func (o *MediaKitUpdateRequest) GetAudienceNoteOk() (*string, bool)`

GetAudienceNoteOk returns a tuple with the AudienceNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudienceNote

`func (o *MediaKitUpdateRequest) SetAudienceNote(v string)`

SetAudienceNote sets AudienceNote field to given value.

### HasAudienceNote

`func (o *MediaKitUpdateRequest) HasAudienceNote() bool`

HasAudienceNote returns a boolean if a field has been set.

### GetRateCard

`func (o *MediaKitUpdateRequest) GetRateCard() string`

GetRateCard returns the RateCard field if non-nil, zero value otherwise.

### GetRateCardOk

`func (o *MediaKitUpdateRequest) GetRateCardOk() (*string, bool)`

GetRateCardOk returns a tuple with the RateCard field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRateCard

`func (o *MediaKitUpdateRequest) SetRateCard(v string)`

SetRateCard sets RateCard field to given value.

### HasRateCard

`func (o *MediaKitUpdateRequest) HasRateCard() bool`

HasRateCard returns a boolean if a field has been set.

### GetContactEmail

`func (o *MediaKitUpdateRequest) GetContactEmail() string`

GetContactEmail returns the ContactEmail field if non-nil, zero value otherwise.

### GetContactEmailOk

`func (o *MediaKitUpdateRequest) GetContactEmailOk() (*string, bool)`

GetContactEmailOk returns a tuple with the ContactEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContactEmail

`func (o *MediaKitUpdateRequest) SetContactEmail(v string)`

SetContactEmail sets ContactEmail field to given value.

### HasContactEmail

`func (o *MediaKitUpdateRequest) HasContactEmail() bool`

HasContactEmail returns a boolean if a field has been set.

### GetShowViews

`func (o *MediaKitUpdateRequest) GetShowViews() bool`

GetShowViews returns the ShowViews field if non-nil, zero value otherwise.

### GetShowViewsOk

`func (o *MediaKitUpdateRequest) GetShowViewsOk() (*bool, bool)`

GetShowViewsOk returns a tuple with the ShowViews field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowViews

`func (o *MediaKitUpdateRequest) SetShowViews(v bool)`

SetShowViews sets ShowViews field to given value.


### GetShowClicks

`func (o *MediaKitUpdateRequest) GetShowClicks() bool`

GetShowClicks returns the ShowClicks field if non-nil, zero value otherwise.

### GetShowClicksOk

`func (o *MediaKitUpdateRequest) GetShowClicksOk() (*bool, bool)`

GetShowClicksOk returns a tuple with the ShowClicks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowClicks

`func (o *MediaKitUpdateRequest) SetShowClicks(v bool)`

SetShowClicks sets ShowClicks field to given value.


### GetShowCountries

`func (o *MediaKitUpdateRequest) GetShowCountries() bool`

GetShowCountries returns the ShowCountries field if non-nil, zero value otherwise.

### GetShowCountriesOk

`func (o *MediaKitUpdateRequest) GetShowCountriesOk() (*bool, bool)`

GetShowCountriesOk returns a tuple with the ShowCountries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowCountries

`func (o *MediaKitUpdateRequest) SetShowCountries(v bool)`

SetShowCountries sets ShowCountries field to given value.


### GetShowDevices

`func (o *MediaKitUpdateRequest) GetShowDevices() bool`

GetShowDevices returns the ShowDevices field if non-nil, zero value otherwise.

### GetShowDevicesOk

`func (o *MediaKitUpdateRequest) GetShowDevicesOk() (*bool, bool)`

GetShowDevicesOk returns a tuple with the ShowDevices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowDevices

`func (o *MediaKitUpdateRequest) SetShowDevices(v bool)`

SetShowDevices sets ShowDevices field to given value.


### GetShowTopLinks

`func (o *MediaKitUpdateRequest) GetShowTopLinks() bool`

GetShowTopLinks returns the ShowTopLinks field if non-nil, zero value otherwise.

### GetShowTopLinksOk

`func (o *MediaKitUpdateRequest) GetShowTopLinksOk() (*bool, bool)`

GetShowTopLinksOk returns a tuple with the ShowTopLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowTopLinks

`func (o *MediaKitUpdateRequest) SetShowTopLinks(v bool)`

SetShowTopLinks sets ShowTopLinks field to given value.


### GetShowSubscriberCount

`func (o *MediaKitUpdateRequest) GetShowSubscriberCount() bool`

GetShowSubscriberCount returns the ShowSubscriberCount field if non-nil, zero value otherwise.

### GetShowSubscriberCountOk

`func (o *MediaKitUpdateRequest) GetShowSubscriberCountOk() (*bool, bool)`

GetShowSubscriberCountOk returns a tuple with the ShowSubscriberCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowSubscriberCount

`func (o *MediaKitUpdateRequest) SetShowSubscriberCount(v bool)`

SetShowSubscriberCount sets ShowSubscriberCount field to given value.


### GetIsPublished

`func (o *MediaKitUpdateRequest) GetIsPublished() bool`

GetIsPublished returns the IsPublished field if non-nil, zero value otherwise.

### GetIsPublishedOk

`func (o *MediaKitUpdateRequest) GetIsPublishedOk() (*bool, bool)`

GetIsPublishedOk returns a tuple with the IsPublished field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPublished

`func (o *MediaKitUpdateRequest) SetIsPublished(v bool)`

SetIsPublished sets IsPublished field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


