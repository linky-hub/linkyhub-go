# PagesLockRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Password** | Pointer to **NullableString** | At least 8 characters; null unlocks the page. | [optional] 
**Hint** | Pointer to **NullableString** |  | [optional] 

## Methods

### NewPagesLockRequest

`func NewPagesLockRequest() *PagesLockRequest`

NewPagesLockRequest instantiates a new PagesLockRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesLockRequestWithDefaults

`func NewPagesLockRequestWithDefaults() *PagesLockRequest`

NewPagesLockRequestWithDefaults instantiates a new PagesLockRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPassword

`func (o *PagesLockRequest) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *PagesLockRequest) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *PagesLockRequest) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *PagesLockRequest) HasPassword() bool`

HasPassword returns a boolean if a field has been set.

### SetPasswordNil

`func (o *PagesLockRequest) SetPasswordNil(b bool)`

 SetPasswordNil sets the value for Password to be an explicit nil

### UnsetPassword
`func (o *PagesLockRequest) UnsetPassword()`

UnsetPassword ensures that no value is present for Password, not even an explicit nil
### GetHint

`func (o *PagesLockRequest) GetHint() string`

GetHint returns the Hint field if non-nil, zero value otherwise.

### GetHintOk

`func (o *PagesLockRequest) GetHintOk() (*string, bool)`

GetHintOk returns a tuple with the Hint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHint

`func (o *PagesLockRequest) SetHint(v string)`

SetHint sets Hint field to given value.

### HasHint

`func (o *PagesLockRequest) HasHint() bool`

HasHint returns a boolean if a field has been set.

### SetHintNil

`func (o *PagesLockRequest) SetHintNil(b bool)`

 SetHintNil sets the value for Hint to be an explicit nil

### UnsetHint
`func (o *PagesLockRequest) UnsetHint()`

UnsetHint ensures that no value is present for Hint, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


