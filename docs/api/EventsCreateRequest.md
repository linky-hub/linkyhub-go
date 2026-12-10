# EventsCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | **string** |  | 
**Description** | Pointer to **string** |  | [optional] 
**Slug** | **string** |  | 
**StartsAt** | **time.Time** |  | 
**EndsAt** | **time.Time** |  | 
**Timezone** | **string** |  | 
**JoinUrl** | Pointer to **string** |  | [optional] 
**ReplayUrl** | Pointer to **string** |  | [optional] 
**Capacity** | Pointer to **NullableInt32** |  | [optional] 
**PriceCents** | Pointer to **int32** |  | [optional] 
**Currency** | Pointer to **string** |  | [optional] 
**Status** | Pointer to **string** |  | [optional] 

## Methods

### NewEventsCreateRequest

`func NewEventsCreateRequest(title string, slug string, startsAt time.Time, endsAt time.Time, timezone string, ) *EventsCreateRequest`

NewEventsCreateRequest instantiates a new EventsCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventsCreateRequestWithDefaults

`func NewEventsCreateRequestWithDefaults() *EventsCreateRequest`

NewEventsCreateRequestWithDefaults instantiates a new EventsCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *EventsCreateRequest) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *EventsCreateRequest) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *EventsCreateRequest) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetDescription

`func (o *EventsCreateRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *EventsCreateRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *EventsCreateRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *EventsCreateRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetSlug

`func (o *EventsCreateRequest) GetSlug() string`

GetSlug returns the Slug field if non-nil, zero value otherwise.

### GetSlugOk

`func (o *EventsCreateRequest) GetSlugOk() (*string, bool)`

GetSlugOk returns a tuple with the Slug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlug

`func (o *EventsCreateRequest) SetSlug(v string)`

SetSlug sets Slug field to given value.


### GetStartsAt

`func (o *EventsCreateRequest) GetStartsAt() time.Time`

GetStartsAt returns the StartsAt field if non-nil, zero value otherwise.

### GetStartsAtOk

`func (o *EventsCreateRequest) GetStartsAtOk() (*time.Time, bool)`

GetStartsAtOk returns a tuple with the StartsAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartsAt

`func (o *EventsCreateRequest) SetStartsAt(v time.Time)`

SetStartsAt sets StartsAt field to given value.


### GetEndsAt

`func (o *EventsCreateRequest) GetEndsAt() time.Time`

GetEndsAt returns the EndsAt field if non-nil, zero value otherwise.

### GetEndsAtOk

`func (o *EventsCreateRequest) GetEndsAtOk() (*time.Time, bool)`

GetEndsAtOk returns a tuple with the EndsAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndsAt

`func (o *EventsCreateRequest) SetEndsAt(v time.Time)`

SetEndsAt sets EndsAt field to given value.


### GetTimezone

`func (o *EventsCreateRequest) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *EventsCreateRequest) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *EventsCreateRequest) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.


### GetJoinUrl

`func (o *EventsCreateRequest) GetJoinUrl() string`

GetJoinUrl returns the JoinUrl field if non-nil, zero value otherwise.

### GetJoinUrlOk

`func (o *EventsCreateRequest) GetJoinUrlOk() (*string, bool)`

GetJoinUrlOk returns a tuple with the JoinUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJoinUrl

`func (o *EventsCreateRequest) SetJoinUrl(v string)`

SetJoinUrl sets JoinUrl field to given value.

### HasJoinUrl

`func (o *EventsCreateRequest) HasJoinUrl() bool`

HasJoinUrl returns a boolean if a field has been set.

### GetReplayUrl

`func (o *EventsCreateRequest) GetReplayUrl() string`

GetReplayUrl returns the ReplayUrl field if non-nil, zero value otherwise.

### GetReplayUrlOk

`func (o *EventsCreateRequest) GetReplayUrlOk() (*string, bool)`

GetReplayUrlOk returns a tuple with the ReplayUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplayUrl

`func (o *EventsCreateRequest) SetReplayUrl(v string)`

SetReplayUrl sets ReplayUrl field to given value.

### HasReplayUrl

`func (o *EventsCreateRequest) HasReplayUrl() bool`

HasReplayUrl returns a boolean if a field has been set.

### GetCapacity

`func (o *EventsCreateRequest) GetCapacity() int32`

GetCapacity returns the Capacity field if non-nil, zero value otherwise.

### GetCapacityOk

`func (o *EventsCreateRequest) GetCapacityOk() (*int32, bool)`

GetCapacityOk returns a tuple with the Capacity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCapacity

`func (o *EventsCreateRequest) SetCapacity(v int32)`

SetCapacity sets Capacity field to given value.

### HasCapacity

`func (o *EventsCreateRequest) HasCapacity() bool`

HasCapacity returns a boolean if a field has been set.

### SetCapacityNil

`func (o *EventsCreateRequest) SetCapacityNil(b bool)`

 SetCapacityNil sets the value for Capacity to be an explicit nil

### UnsetCapacity
`func (o *EventsCreateRequest) UnsetCapacity()`

UnsetCapacity ensures that no value is present for Capacity, not even an explicit nil
### GetPriceCents

`func (o *EventsCreateRequest) GetPriceCents() int32`

GetPriceCents returns the PriceCents field if non-nil, zero value otherwise.

### GetPriceCentsOk

`func (o *EventsCreateRequest) GetPriceCentsOk() (*int32, bool)`

GetPriceCentsOk returns a tuple with the PriceCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriceCents

`func (o *EventsCreateRequest) SetPriceCents(v int32)`

SetPriceCents sets PriceCents field to given value.

### HasPriceCents

`func (o *EventsCreateRequest) HasPriceCents() bool`

HasPriceCents returns a boolean if a field has been set.

### GetCurrency

`func (o *EventsCreateRequest) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *EventsCreateRequest) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *EventsCreateRequest) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *EventsCreateRequest) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetStatus

`func (o *EventsCreateRequest) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *EventsCreateRequest) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *EventsCreateRequest) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *EventsCreateRequest) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


