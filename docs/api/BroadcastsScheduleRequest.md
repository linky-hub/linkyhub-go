# BroadcastsScheduleRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ScheduledFor** | Pointer to **NullableTime** |  | [optional] 

## Methods

### NewBroadcastsScheduleRequest

`func NewBroadcastsScheduleRequest() *BroadcastsScheduleRequest`

NewBroadcastsScheduleRequest instantiates a new BroadcastsScheduleRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBroadcastsScheduleRequestWithDefaults

`func NewBroadcastsScheduleRequestWithDefaults() *BroadcastsScheduleRequest`

NewBroadcastsScheduleRequestWithDefaults instantiates a new BroadcastsScheduleRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScheduledFor

`func (o *BroadcastsScheduleRequest) GetScheduledFor() time.Time`

GetScheduledFor returns the ScheduledFor field if non-nil, zero value otherwise.

### GetScheduledForOk

`func (o *BroadcastsScheduleRequest) GetScheduledForOk() (*time.Time, bool)`

GetScheduledForOk returns a tuple with the ScheduledFor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledFor

`func (o *BroadcastsScheduleRequest) SetScheduledFor(v time.Time)`

SetScheduledFor sets ScheduledFor field to given value.

### HasScheduledFor

`func (o *BroadcastsScheduleRequest) HasScheduledFor() bool`

HasScheduledFor returns a boolean if a field has been set.

### SetScheduledForNil

`func (o *BroadcastsScheduleRequest) SetScheduledForNil(b bool)`

 SetScheduledForNil sets the value for ScheduledFor to be an explicit nil

### UnsetScheduledFor
`func (o *BroadcastsScheduleRequest) UnsetScheduledFor()`

UnsetScheduledFor ensures that no value is present for ScheduledFor, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


