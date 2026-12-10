# BlocksPasswordRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Password** | **NullableString** |  | 

## Methods

### NewBlocksPasswordRequest

`func NewBlocksPasswordRequest(password NullableString, ) *BlocksPasswordRequest`

NewBlocksPasswordRequest instantiates a new BlocksPasswordRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksPasswordRequestWithDefaults

`func NewBlocksPasswordRequestWithDefaults() *BlocksPasswordRequest`

NewBlocksPasswordRequestWithDefaults instantiates a new BlocksPasswordRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPassword

`func (o *BlocksPasswordRequest) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *BlocksPasswordRequest) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *BlocksPasswordRequest) SetPassword(v string)`

SetPassword sets Password field to given value.


### SetPasswordNil

`func (o *BlocksPasswordRequest) SetPasswordNil(b bool)`

 SetPasswordNil sets the value for Password to be an explicit nil

### UnsetPassword
`func (o *BlocksPasswordRequest) UnsetPassword()`

UnsetPassword ensures that no value is present for Password, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


