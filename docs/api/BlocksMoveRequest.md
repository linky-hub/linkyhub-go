# BlocksMoveRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BeforeId** | Pointer to **NullableString** | The block that should come before it (null: first). | [optional] 
**AfterId** | Pointer to **NullableString** | The block that should come after it (null: last). | [optional] 

## Methods

### NewBlocksMoveRequest

`func NewBlocksMoveRequest() *BlocksMoveRequest`

NewBlocksMoveRequest instantiates a new BlocksMoveRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksMoveRequestWithDefaults

`func NewBlocksMoveRequestWithDefaults() *BlocksMoveRequest`

NewBlocksMoveRequestWithDefaults instantiates a new BlocksMoveRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBeforeId

`func (o *BlocksMoveRequest) GetBeforeId() string`

GetBeforeId returns the BeforeId field if non-nil, zero value otherwise.

### GetBeforeIdOk

`func (o *BlocksMoveRequest) GetBeforeIdOk() (*string, bool)`

GetBeforeIdOk returns a tuple with the BeforeId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBeforeId

`func (o *BlocksMoveRequest) SetBeforeId(v string)`

SetBeforeId sets BeforeId field to given value.

### HasBeforeId

`func (o *BlocksMoveRequest) HasBeforeId() bool`

HasBeforeId returns a boolean if a field has been set.

### SetBeforeIdNil

`func (o *BlocksMoveRequest) SetBeforeIdNil(b bool)`

 SetBeforeIdNil sets the value for BeforeId to be an explicit nil

### UnsetBeforeId
`func (o *BlocksMoveRequest) UnsetBeforeId()`

UnsetBeforeId ensures that no value is present for BeforeId, not even an explicit nil
### GetAfterId

`func (o *BlocksMoveRequest) GetAfterId() string`

GetAfterId returns the AfterId field if non-nil, zero value otherwise.

### GetAfterIdOk

`func (o *BlocksMoveRequest) GetAfterIdOk() (*string, bool)`

GetAfterIdOk returns a tuple with the AfterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAfterId

`func (o *BlocksMoveRequest) SetAfterId(v string)`

SetAfterId sets AfterId field to given value.

### HasAfterId

`func (o *BlocksMoveRequest) HasAfterId() bool`

HasAfterId returns a boolean if a field has been set.

### SetAfterIdNil

`func (o *BlocksMoveRequest) SetAfterIdNil(b bool)`

 SetAfterIdNil sets the value for AfterId to be an explicit nil

### UnsetAfterId
`func (o *BlocksMoveRequest) UnsetAfterId()`

UnsetAfterId ensures that no value is present for AfterId, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


