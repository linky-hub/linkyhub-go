# DealsCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BrandName** | **string** |  | 
**ContactEmail** | Pointer to **string** |  | [optional] 
**ValueCents** | Pointer to **NullableInt32** |  | [optional] 
**Currency** | Pointer to **string** |  | [optional] 

## Methods

### NewDealsCreateRequest

`func NewDealsCreateRequest(brandName string, ) *DealsCreateRequest`

NewDealsCreateRequest instantiates a new DealsCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDealsCreateRequestWithDefaults

`func NewDealsCreateRequestWithDefaults() *DealsCreateRequest`

NewDealsCreateRequestWithDefaults instantiates a new DealsCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBrandName

`func (o *DealsCreateRequest) GetBrandName() string`

GetBrandName returns the BrandName field if non-nil, zero value otherwise.

### GetBrandNameOk

`func (o *DealsCreateRequest) GetBrandNameOk() (*string, bool)`

GetBrandNameOk returns a tuple with the BrandName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrandName

`func (o *DealsCreateRequest) SetBrandName(v string)`

SetBrandName sets BrandName field to given value.


### GetContactEmail

`func (o *DealsCreateRequest) GetContactEmail() string`

GetContactEmail returns the ContactEmail field if non-nil, zero value otherwise.

### GetContactEmailOk

`func (o *DealsCreateRequest) GetContactEmailOk() (*string, bool)`

GetContactEmailOk returns a tuple with the ContactEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContactEmail

`func (o *DealsCreateRequest) SetContactEmail(v string)`

SetContactEmail sets ContactEmail field to given value.

### HasContactEmail

`func (o *DealsCreateRequest) HasContactEmail() bool`

HasContactEmail returns a boolean if a field has been set.

### GetValueCents

`func (o *DealsCreateRequest) GetValueCents() int32`

GetValueCents returns the ValueCents field if non-nil, zero value otherwise.

### GetValueCentsOk

`func (o *DealsCreateRequest) GetValueCentsOk() (*int32, bool)`

GetValueCentsOk returns a tuple with the ValueCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValueCents

`func (o *DealsCreateRequest) SetValueCents(v int32)`

SetValueCents sets ValueCents field to given value.

### HasValueCents

`func (o *DealsCreateRequest) HasValueCents() bool`

HasValueCents returns a boolean if a field has been set.

### SetValueCentsNil

`func (o *DealsCreateRequest) SetValueCentsNil(b bool)`

 SetValueCentsNil sets the value for ValueCents to be an explicit nil

### UnsetValueCents
`func (o *DealsCreateRequest) UnsetValueCents()`

UnsetValueCents ensures that no value is present for ValueCents, not even an explicit nil
### GetCurrency

`func (o *DealsCreateRequest) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *DealsCreateRequest) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *DealsCreateRequest) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *DealsCreateRequest) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


