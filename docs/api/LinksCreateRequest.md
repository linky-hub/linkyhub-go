# LinksCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Destination** | **string** |  | 
**Slug** | Pointer to **string** |  | [optional] 
**Title** | Pointer to **string** |  | [optional] 
**UtmSource** | Pointer to **string** |  | [optional] 
**UtmMedium** | Pointer to **string** |  | [optional] 
**UtmCampaign** | Pointer to **string** |  | [optional] 
**UtmTerm** | Pointer to **string** |  | [optional] 
**UtmContent** | Pointer to **string** |  | [optional] 
**ExpiresAt** | Pointer to **time.Time** | After this the link stops redirecting. | [optional] 

## Methods

### NewLinksCreateRequest

`func NewLinksCreateRequest(destination string, ) *LinksCreateRequest`

NewLinksCreateRequest instantiates a new LinksCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLinksCreateRequestWithDefaults

`func NewLinksCreateRequestWithDefaults() *LinksCreateRequest`

NewLinksCreateRequestWithDefaults instantiates a new LinksCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDestination

`func (o *LinksCreateRequest) GetDestination() string`

GetDestination returns the Destination field if non-nil, zero value otherwise.

### GetDestinationOk

`func (o *LinksCreateRequest) GetDestinationOk() (*string, bool)`

GetDestinationOk returns a tuple with the Destination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestination

`func (o *LinksCreateRequest) SetDestination(v string)`

SetDestination sets Destination field to given value.


### GetSlug

`func (o *LinksCreateRequest) GetSlug() string`

GetSlug returns the Slug field if non-nil, zero value otherwise.

### GetSlugOk

`func (o *LinksCreateRequest) GetSlugOk() (*string, bool)`

GetSlugOk returns a tuple with the Slug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlug

`func (o *LinksCreateRequest) SetSlug(v string)`

SetSlug sets Slug field to given value.

### HasSlug

`func (o *LinksCreateRequest) HasSlug() bool`

HasSlug returns a boolean if a field has been set.

### GetTitle

`func (o *LinksCreateRequest) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *LinksCreateRequest) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *LinksCreateRequest) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *LinksCreateRequest) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetUtmSource

`func (o *LinksCreateRequest) GetUtmSource() string`

GetUtmSource returns the UtmSource field if non-nil, zero value otherwise.

### GetUtmSourceOk

`func (o *LinksCreateRequest) GetUtmSourceOk() (*string, bool)`

GetUtmSourceOk returns a tuple with the UtmSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtmSource

`func (o *LinksCreateRequest) SetUtmSource(v string)`

SetUtmSource sets UtmSource field to given value.

### HasUtmSource

`func (o *LinksCreateRequest) HasUtmSource() bool`

HasUtmSource returns a boolean if a field has been set.

### GetUtmMedium

`func (o *LinksCreateRequest) GetUtmMedium() string`

GetUtmMedium returns the UtmMedium field if non-nil, zero value otherwise.

### GetUtmMediumOk

`func (o *LinksCreateRequest) GetUtmMediumOk() (*string, bool)`

GetUtmMediumOk returns a tuple with the UtmMedium field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtmMedium

`func (o *LinksCreateRequest) SetUtmMedium(v string)`

SetUtmMedium sets UtmMedium field to given value.

### HasUtmMedium

`func (o *LinksCreateRequest) HasUtmMedium() bool`

HasUtmMedium returns a boolean if a field has been set.

### GetUtmCampaign

`func (o *LinksCreateRequest) GetUtmCampaign() string`

GetUtmCampaign returns the UtmCampaign field if non-nil, zero value otherwise.

### GetUtmCampaignOk

`func (o *LinksCreateRequest) GetUtmCampaignOk() (*string, bool)`

GetUtmCampaignOk returns a tuple with the UtmCampaign field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtmCampaign

`func (o *LinksCreateRequest) SetUtmCampaign(v string)`

SetUtmCampaign sets UtmCampaign field to given value.

### HasUtmCampaign

`func (o *LinksCreateRequest) HasUtmCampaign() bool`

HasUtmCampaign returns a boolean if a field has been set.

### GetUtmTerm

`func (o *LinksCreateRequest) GetUtmTerm() string`

GetUtmTerm returns the UtmTerm field if non-nil, zero value otherwise.

### GetUtmTermOk

`func (o *LinksCreateRequest) GetUtmTermOk() (*string, bool)`

GetUtmTermOk returns a tuple with the UtmTerm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtmTerm

`func (o *LinksCreateRequest) SetUtmTerm(v string)`

SetUtmTerm sets UtmTerm field to given value.

### HasUtmTerm

`func (o *LinksCreateRequest) HasUtmTerm() bool`

HasUtmTerm returns a boolean if a field has been set.

### GetUtmContent

`func (o *LinksCreateRequest) GetUtmContent() string`

GetUtmContent returns the UtmContent field if non-nil, zero value otherwise.

### GetUtmContentOk

`func (o *LinksCreateRequest) GetUtmContentOk() (*string, bool)`

GetUtmContentOk returns a tuple with the UtmContent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtmContent

`func (o *LinksCreateRequest) SetUtmContent(v string)`

SetUtmContent sets UtmContent field to given value.

### HasUtmContent

`func (o *LinksCreateRequest) HasUtmContent() bool`

HasUtmContent returns a boolean if a field has been set.

### GetExpiresAt

`func (o *LinksCreateRequest) GetExpiresAt() time.Time`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *LinksCreateRequest) GetExpiresAtOk() (*time.Time, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *LinksCreateRequest) SetExpiresAt(v time.Time)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *LinksCreateRequest) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


