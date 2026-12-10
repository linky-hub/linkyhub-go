# DiscountsCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | **string** |  | 
**Kind** | **string** |  | 
**Value** | **int32** | 1–100 for PERCENT; minor units for FIXED. | 
**Currency** | Pointer to **string** |  | [optional] 
**MaxRedemptions** | Pointer to **NullableInt32** |  | [optional] 
**MaxPerBuyer** | Pointer to **NullableInt32** |  | [optional] 
**MinSubtotalCents** | Pointer to **int32** |  | [optional] 
**StartsAt** | Pointer to **NullableTime** |  | [optional] 
**EndsAt** | Pointer to **NullableTime** |  | [optional] 
**ProductIds** | Pointer to **[]string** | Omitted: every product. | [optional] 

## Methods

### NewDiscountsCreateRequest

`func NewDiscountsCreateRequest(code string, kind string, value int32, ) *DiscountsCreateRequest`

NewDiscountsCreateRequest instantiates a new DiscountsCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDiscountsCreateRequestWithDefaults

`func NewDiscountsCreateRequestWithDefaults() *DiscountsCreateRequest`

NewDiscountsCreateRequestWithDefaults instantiates a new DiscountsCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCode

`func (o *DiscountsCreateRequest) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *DiscountsCreateRequest) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *DiscountsCreateRequest) SetCode(v string)`

SetCode sets Code field to given value.


### GetKind

`func (o *DiscountsCreateRequest) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *DiscountsCreateRequest) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *DiscountsCreateRequest) SetKind(v string)`

SetKind sets Kind field to given value.


### GetValue

`func (o *DiscountsCreateRequest) GetValue() int32`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *DiscountsCreateRequest) GetValueOk() (*int32, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *DiscountsCreateRequest) SetValue(v int32)`

SetValue sets Value field to given value.


### GetCurrency

`func (o *DiscountsCreateRequest) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *DiscountsCreateRequest) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *DiscountsCreateRequest) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *DiscountsCreateRequest) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetMaxRedemptions

`func (o *DiscountsCreateRequest) GetMaxRedemptions() int32`

GetMaxRedemptions returns the MaxRedemptions field if non-nil, zero value otherwise.

### GetMaxRedemptionsOk

`func (o *DiscountsCreateRequest) GetMaxRedemptionsOk() (*int32, bool)`

GetMaxRedemptionsOk returns a tuple with the MaxRedemptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxRedemptions

`func (o *DiscountsCreateRequest) SetMaxRedemptions(v int32)`

SetMaxRedemptions sets MaxRedemptions field to given value.

### HasMaxRedemptions

`func (o *DiscountsCreateRequest) HasMaxRedemptions() bool`

HasMaxRedemptions returns a boolean if a field has been set.

### SetMaxRedemptionsNil

`func (o *DiscountsCreateRequest) SetMaxRedemptionsNil(b bool)`

 SetMaxRedemptionsNil sets the value for MaxRedemptions to be an explicit nil

### UnsetMaxRedemptions
`func (o *DiscountsCreateRequest) UnsetMaxRedemptions()`

UnsetMaxRedemptions ensures that no value is present for MaxRedemptions, not even an explicit nil
### GetMaxPerBuyer

`func (o *DiscountsCreateRequest) GetMaxPerBuyer() int32`

GetMaxPerBuyer returns the MaxPerBuyer field if non-nil, zero value otherwise.

### GetMaxPerBuyerOk

`func (o *DiscountsCreateRequest) GetMaxPerBuyerOk() (*int32, bool)`

GetMaxPerBuyerOk returns a tuple with the MaxPerBuyer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxPerBuyer

`func (o *DiscountsCreateRequest) SetMaxPerBuyer(v int32)`

SetMaxPerBuyer sets MaxPerBuyer field to given value.

### HasMaxPerBuyer

`func (o *DiscountsCreateRequest) HasMaxPerBuyer() bool`

HasMaxPerBuyer returns a boolean if a field has been set.

### SetMaxPerBuyerNil

`func (o *DiscountsCreateRequest) SetMaxPerBuyerNil(b bool)`

 SetMaxPerBuyerNil sets the value for MaxPerBuyer to be an explicit nil

### UnsetMaxPerBuyer
`func (o *DiscountsCreateRequest) UnsetMaxPerBuyer()`

UnsetMaxPerBuyer ensures that no value is present for MaxPerBuyer, not even an explicit nil
### GetMinSubtotalCents

`func (o *DiscountsCreateRequest) GetMinSubtotalCents() int32`

GetMinSubtotalCents returns the MinSubtotalCents field if non-nil, zero value otherwise.

### GetMinSubtotalCentsOk

`func (o *DiscountsCreateRequest) GetMinSubtotalCentsOk() (*int32, bool)`

GetMinSubtotalCentsOk returns a tuple with the MinSubtotalCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinSubtotalCents

`func (o *DiscountsCreateRequest) SetMinSubtotalCents(v int32)`

SetMinSubtotalCents sets MinSubtotalCents field to given value.

### HasMinSubtotalCents

`func (o *DiscountsCreateRequest) HasMinSubtotalCents() bool`

HasMinSubtotalCents returns a boolean if a field has been set.

### GetStartsAt

`func (o *DiscountsCreateRequest) GetStartsAt() time.Time`

GetStartsAt returns the StartsAt field if non-nil, zero value otherwise.

### GetStartsAtOk

`func (o *DiscountsCreateRequest) GetStartsAtOk() (*time.Time, bool)`

GetStartsAtOk returns a tuple with the StartsAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartsAt

`func (o *DiscountsCreateRequest) SetStartsAt(v time.Time)`

SetStartsAt sets StartsAt field to given value.

### HasStartsAt

`func (o *DiscountsCreateRequest) HasStartsAt() bool`

HasStartsAt returns a boolean if a field has been set.

### SetStartsAtNil

`func (o *DiscountsCreateRequest) SetStartsAtNil(b bool)`

 SetStartsAtNil sets the value for StartsAt to be an explicit nil

### UnsetStartsAt
`func (o *DiscountsCreateRequest) UnsetStartsAt()`

UnsetStartsAt ensures that no value is present for StartsAt, not even an explicit nil
### GetEndsAt

`func (o *DiscountsCreateRequest) GetEndsAt() time.Time`

GetEndsAt returns the EndsAt field if non-nil, zero value otherwise.

### GetEndsAtOk

`func (o *DiscountsCreateRequest) GetEndsAtOk() (*time.Time, bool)`

GetEndsAtOk returns a tuple with the EndsAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndsAt

`func (o *DiscountsCreateRequest) SetEndsAt(v time.Time)`

SetEndsAt sets EndsAt field to given value.

### HasEndsAt

`func (o *DiscountsCreateRequest) HasEndsAt() bool`

HasEndsAt returns a boolean if a field has been set.

### SetEndsAtNil

`func (o *DiscountsCreateRequest) SetEndsAtNil(b bool)`

 SetEndsAtNil sets the value for EndsAt to be an explicit nil

### UnsetEndsAt
`func (o *DiscountsCreateRequest) UnsetEndsAt()`

UnsetEndsAt ensures that no value is present for EndsAt, not even an explicit nil
### GetProductIds

`func (o *DiscountsCreateRequest) GetProductIds() []string`

GetProductIds returns the ProductIds field if non-nil, zero value otherwise.

### GetProductIdsOk

`func (o *DiscountsCreateRequest) GetProductIdsOk() (*[]string, bool)`

GetProductIdsOk returns a tuple with the ProductIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductIds

`func (o *DiscountsCreateRequest) SetProductIds(v []string)`

SetProductIds sets ProductIds field to given value.

### HasProductIds

`func (o *DiscountsCreateRequest) HasProductIds() bool`

HasProductIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


