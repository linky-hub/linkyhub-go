# LinksOptionsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ExpiredUrl** | Pointer to **NullableString** |  | [optional] 
**Rules** | Pointer to [**LinksOptionsRequestRules**](LinksOptionsRequestRules.md) |  | [optional] 
**Password** | Pointer to **NullableString** |  | [optional] 

## Methods

### NewLinksOptionsRequest

`func NewLinksOptionsRequest() *LinksOptionsRequest`

NewLinksOptionsRequest instantiates a new LinksOptionsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLinksOptionsRequestWithDefaults

`func NewLinksOptionsRequestWithDefaults() *LinksOptionsRequest`

NewLinksOptionsRequestWithDefaults instantiates a new LinksOptionsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetExpiredUrl

`func (o *LinksOptionsRequest) GetExpiredUrl() string`

GetExpiredUrl returns the ExpiredUrl field if non-nil, zero value otherwise.

### GetExpiredUrlOk

`func (o *LinksOptionsRequest) GetExpiredUrlOk() (*string, bool)`

GetExpiredUrlOk returns a tuple with the ExpiredUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiredUrl

`func (o *LinksOptionsRequest) SetExpiredUrl(v string)`

SetExpiredUrl sets ExpiredUrl field to given value.

### HasExpiredUrl

`func (o *LinksOptionsRequest) HasExpiredUrl() bool`

HasExpiredUrl returns a boolean if a field has been set.

### SetExpiredUrlNil

`func (o *LinksOptionsRequest) SetExpiredUrlNil(b bool)`

 SetExpiredUrlNil sets the value for ExpiredUrl to be an explicit nil

### UnsetExpiredUrl
`func (o *LinksOptionsRequest) UnsetExpiredUrl()`

UnsetExpiredUrl ensures that no value is present for ExpiredUrl, not even an explicit nil
### GetRules

`func (o *LinksOptionsRequest) GetRules() LinksOptionsRequestRules`

GetRules returns the Rules field if non-nil, zero value otherwise.

### GetRulesOk

`func (o *LinksOptionsRequest) GetRulesOk() (*LinksOptionsRequestRules, bool)`

GetRulesOk returns a tuple with the Rules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRules

`func (o *LinksOptionsRequest) SetRules(v LinksOptionsRequestRules)`

SetRules sets Rules field to given value.

### HasRules

`func (o *LinksOptionsRequest) HasRules() bool`

HasRules returns a boolean if a field has been set.

### GetPassword

`func (o *LinksOptionsRequest) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *LinksOptionsRequest) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *LinksOptionsRequest) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *LinksOptionsRequest) HasPassword() bool`

HasPassword returns a boolean if a field has been set.

### SetPasswordNil

`func (o *LinksOptionsRequest) SetPasswordNil(b bool)`

 SetPasswordNil sets the value for Password to be an explicit nil

### UnsetPassword
`func (o *LinksOptionsRequest) UnsetPassword()`

UnsetPassword ensures that no value is present for Password, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


