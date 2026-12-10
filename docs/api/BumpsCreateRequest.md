# BumpsCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProductId** | **string** | The product id. | 
**Headline** | **string** |  | 
**Description** | Pointer to **string** |  | [optional] 
**DiscountPercent** | **int32** |  | 

## Methods

### NewBumpsCreateRequest

`func NewBumpsCreateRequest(productId string, headline string, discountPercent int32, ) *BumpsCreateRequest`

NewBumpsCreateRequest instantiates a new BumpsCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBumpsCreateRequestWithDefaults

`func NewBumpsCreateRequestWithDefaults() *BumpsCreateRequest`

NewBumpsCreateRequestWithDefaults instantiates a new BumpsCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProductId

`func (o *BumpsCreateRequest) GetProductId() string`

GetProductId returns the ProductId field if non-nil, zero value otherwise.

### GetProductIdOk

`func (o *BumpsCreateRequest) GetProductIdOk() (*string, bool)`

GetProductIdOk returns a tuple with the ProductId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductId

`func (o *BumpsCreateRequest) SetProductId(v string)`

SetProductId sets ProductId field to given value.


### GetHeadline

`func (o *BumpsCreateRequest) GetHeadline() string`

GetHeadline returns the Headline field if non-nil, zero value otherwise.

### GetHeadlineOk

`func (o *BumpsCreateRequest) GetHeadlineOk() (*string, bool)`

GetHeadlineOk returns a tuple with the Headline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeadline

`func (o *BumpsCreateRequest) SetHeadline(v string)`

SetHeadline sets Headline field to given value.


### GetDescription

`func (o *BumpsCreateRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *BumpsCreateRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *BumpsCreateRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *BumpsCreateRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDiscountPercent

`func (o *BumpsCreateRequest) GetDiscountPercent() int32`

GetDiscountPercent returns the DiscountPercent field if non-nil, zero value otherwise.

### GetDiscountPercentOk

`func (o *BumpsCreateRequest) GetDiscountPercentOk() (*int32, bool)`

GetDiscountPercentOk returns a tuple with the DiscountPercent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscountPercent

`func (o *BumpsCreateRequest) SetDiscountPercent(v int32)`

SetDiscountPercent sets DiscountPercent field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


