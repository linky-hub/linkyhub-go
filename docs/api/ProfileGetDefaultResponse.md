# ProfileGetDefaultResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Error** | **string** | A stable code to branch on, e.g. insufficient_scope. | 
**Message** | **string** | A sentence to show a person. | 

## Methods

### NewProfileGetDefaultResponse

`func NewProfileGetDefaultResponse(error_ string, message string, ) *ProfileGetDefaultResponse`

NewProfileGetDefaultResponse instantiates a new ProfileGetDefaultResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProfileGetDefaultResponseWithDefaults

`func NewProfileGetDefaultResponseWithDefaults() *ProfileGetDefaultResponse`

NewProfileGetDefaultResponseWithDefaults instantiates a new ProfileGetDefaultResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetError

`func (o *ProfileGetDefaultResponse) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *ProfileGetDefaultResponse) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *ProfileGetDefaultResponse) SetError(v string)`

SetError sets Error field to given value.


### GetMessage

`func (o *ProfileGetDefaultResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *ProfileGetDefaultResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *ProfileGetDefaultResponse) SetMessage(v string)`

SetMessage sets Message field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


