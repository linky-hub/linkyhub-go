# HooksSubscribeRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** |  | 
**Events** | **[]string** |  | 
**Source** | Pointer to **string** | Who subscribed, e.g. zapier. | [optional] 

## Methods

### NewHooksSubscribeRequest

`func NewHooksSubscribeRequest(url string, events []string, ) *HooksSubscribeRequest`

NewHooksSubscribeRequest instantiates a new HooksSubscribeRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHooksSubscribeRequestWithDefaults

`func NewHooksSubscribeRequestWithDefaults() *HooksSubscribeRequest`

NewHooksSubscribeRequestWithDefaults instantiates a new HooksSubscribeRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *HooksSubscribeRequest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *HooksSubscribeRequest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *HooksSubscribeRequest) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetEvents

`func (o *HooksSubscribeRequest) GetEvents() []string`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *HooksSubscribeRequest) GetEventsOk() (*[]string, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *HooksSubscribeRequest) SetEvents(v []string)`

SetEvents sets Events field to given value.


### GetSource

`func (o *HooksSubscribeRequest) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *HooksSubscribeRequest) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *HooksSubscribeRequest) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *HooksSubscribeRequest) HasSource() bool`

HasSource returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


