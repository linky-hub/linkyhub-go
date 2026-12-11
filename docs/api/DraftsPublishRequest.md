# DraftsPublishRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Force** | Pointer to **bool** | Publish even though the live page changed since the draft started. | [optional] 

## Methods

### NewDraftsPublishRequest

`func NewDraftsPublishRequest() *DraftsPublishRequest`

NewDraftsPublishRequest instantiates a new DraftsPublishRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDraftsPublishRequestWithDefaults

`func NewDraftsPublishRequestWithDefaults() *DraftsPublishRequest`

NewDraftsPublishRequestWithDefaults instantiates a new DraftsPublishRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetForce

`func (o *DraftsPublishRequest) GetForce() bool`

GetForce returns the Force field if non-nil, zero value otherwise.

### GetForceOk

`func (o *DraftsPublishRequest) GetForceOk() (*bool, bool)`

GetForceOk returns a tuple with the Force field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForce

`func (o *DraftsPublishRequest) SetForce(v bool)`

SetForce sets Force field to given value.

### HasForce

`func (o *DraftsPublishRequest) HasForce() bool`

HasForce returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


