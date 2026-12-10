# ProductsUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** | Plain text; line breaks are kept. | [optional] 
**Images** | Pointer to [**[]ProductsCreateRequestImagesInner**](ProductsCreateRequestImagesInner.md) | The whole gallery, cover first. | [optional] 
**PriceCents** | Pointer to **int32** | In the smallest currency unit: 12.50 is 1250. | [optional] 
**CompareAtCents** | Pointer to **NullableInt32** | Shown struck through. Null clears it. | [optional] 
**Currency** | Pointer to **string** | ISO 4217. Defaults to USD. | [optional] 
**SoldOut** | Pointer to **bool** |  | [optional] 
**AllowCustomAmount** | Pointer to **bool** | Pay what you want: the buyer picks the amount. | [optional] 
**MinimumCents** | Pointer to **int32** | With allowCustomAmount: the lowest amount accepted. | [optional] 
**IsPhysical** | Pointer to **bool** | Shipped goods: checkout collects a shipping address and the order waits for fulfilment. | [optional] 
**IsActive** | Pointer to **bool** | False hides it without deleting it. | [optional] 
**ExternalId** | Pointer to **NullableString** | Your own id for it; null clears it. | [optional] 

## Methods

### NewProductsUpdateRequest

`func NewProductsUpdateRequest() *ProductsUpdateRequest`

NewProductsUpdateRequest instantiates a new ProductsUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProductsUpdateRequestWithDefaults

`func NewProductsUpdateRequestWithDefaults() *ProductsUpdateRequest`

NewProductsUpdateRequestWithDefaults instantiates a new ProductsUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ProductsUpdateRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ProductsUpdateRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ProductsUpdateRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ProductsUpdateRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDescription

`func (o *ProductsUpdateRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ProductsUpdateRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ProductsUpdateRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ProductsUpdateRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetImages

`func (o *ProductsUpdateRequest) GetImages() []ProductsCreateRequestImagesInner`

GetImages returns the Images field if non-nil, zero value otherwise.

### GetImagesOk

`func (o *ProductsUpdateRequest) GetImagesOk() (*[]ProductsCreateRequestImagesInner, bool)`

GetImagesOk returns a tuple with the Images field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImages

`func (o *ProductsUpdateRequest) SetImages(v []ProductsCreateRequestImagesInner)`

SetImages sets Images field to given value.

### HasImages

`func (o *ProductsUpdateRequest) HasImages() bool`

HasImages returns a boolean if a field has been set.

### GetPriceCents

`func (o *ProductsUpdateRequest) GetPriceCents() int32`

GetPriceCents returns the PriceCents field if non-nil, zero value otherwise.

### GetPriceCentsOk

`func (o *ProductsUpdateRequest) GetPriceCentsOk() (*int32, bool)`

GetPriceCentsOk returns a tuple with the PriceCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriceCents

`func (o *ProductsUpdateRequest) SetPriceCents(v int32)`

SetPriceCents sets PriceCents field to given value.

### HasPriceCents

`func (o *ProductsUpdateRequest) HasPriceCents() bool`

HasPriceCents returns a boolean if a field has been set.

### GetCompareAtCents

`func (o *ProductsUpdateRequest) GetCompareAtCents() int32`

GetCompareAtCents returns the CompareAtCents field if non-nil, zero value otherwise.

### GetCompareAtCentsOk

`func (o *ProductsUpdateRequest) GetCompareAtCentsOk() (*int32, bool)`

GetCompareAtCentsOk returns a tuple with the CompareAtCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompareAtCents

`func (o *ProductsUpdateRequest) SetCompareAtCents(v int32)`

SetCompareAtCents sets CompareAtCents field to given value.

### HasCompareAtCents

`func (o *ProductsUpdateRequest) HasCompareAtCents() bool`

HasCompareAtCents returns a boolean if a field has been set.

### SetCompareAtCentsNil

`func (o *ProductsUpdateRequest) SetCompareAtCentsNil(b bool)`

 SetCompareAtCentsNil sets the value for CompareAtCents to be an explicit nil

### UnsetCompareAtCents
`func (o *ProductsUpdateRequest) UnsetCompareAtCents()`

UnsetCompareAtCents ensures that no value is present for CompareAtCents, not even an explicit nil
### GetCurrency

`func (o *ProductsUpdateRequest) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *ProductsUpdateRequest) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *ProductsUpdateRequest) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *ProductsUpdateRequest) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetSoldOut

`func (o *ProductsUpdateRequest) GetSoldOut() bool`

GetSoldOut returns the SoldOut field if non-nil, zero value otherwise.

### GetSoldOutOk

`func (o *ProductsUpdateRequest) GetSoldOutOk() (*bool, bool)`

GetSoldOutOk returns a tuple with the SoldOut field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSoldOut

`func (o *ProductsUpdateRequest) SetSoldOut(v bool)`

SetSoldOut sets SoldOut field to given value.

### HasSoldOut

`func (o *ProductsUpdateRequest) HasSoldOut() bool`

HasSoldOut returns a boolean if a field has been set.

### GetAllowCustomAmount

`func (o *ProductsUpdateRequest) GetAllowCustomAmount() bool`

GetAllowCustomAmount returns the AllowCustomAmount field if non-nil, zero value otherwise.

### GetAllowCustomAmountOk

`func (o *ProductsUpdateRequest) GetAllowCustomAmountOk() (*bool, bool)`

GetAllowCustomAmountOk returns a tuple with the AllowCustomAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowCustomAmount

`func (o *ProductsUpdateRequest) SetAllowCustomAmount(v bool)`

SetAllowCustomAmount sets AllowCustomAmount field to given value.

### HasAllowCustomAmount

`func (o *ProductsUpdateRequest) HasAllowCustomAmount() bool`

HasAllowCustomAmount returns a boolean if a field has been set.

### GetMinimumCents

`func (o *ProductsUpdateRequest) GetMinimumCents() int32`

GetMinimumCents returns the MinimumCents field if non-nil, zero value otherwise.

### GetMinimumCentsOk

`func (o *ProductsUpdateRequest) GetMinimumCentsOk() (*int32, bool)`

GetMinimumCentsOk returns a tuple with the MinimumCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimumCents

`func (o *ProductsUpdateRequest) SetMinimumCents(v int32)`

SetMinimumCents sets MinimumCents field to given value.

### HasMinimumCents

`func (o *ProductsUpdateRequest) HasMinimumCents() bool`

HasMinimumCents returns a boolean if a field has been set.

### GetIsPhysical

`func (o *ProductsUpdateRequest) GetIsPhysical() bool`

GetIsPhysical returns the IsPhysical field if non-nil, zero value otherwise.

### GetIsPhysicalOk

`func (o *ProductsUpdateRequest) GetIsPhysicalOk() (*bool, bool)`

GetIsPhysicalOk returns a tuple with the IsPhysical field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPhysical

`func (o *ProductsUpdateRequest) SetIsPhysical(v bool)`

SetIsPhysical sets IsPhysical field to given value.

### HasIsPhysical

`func (o *ProductsUpdateRequest) HasIsPhysical() bool`

HasIsPhysical returns a boolean if a field has been set.

### GetIsActive

`func (o *ProductsUpdateRequest) GetIsActive() bool`

GetIsActive returns the IsActive field if non-nil, zero value otherwise.

### GetIsActiveOk

`func (o *ProductsUpdateRequest) GetIsActiveOk() (*bool, bool)`

GetIsActiveOk returns a tuple with the IsActive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsActive

`func (o *ProductsUpdateRequest) SetIsActive(v bool)`

SetIsActive sets IsActive field to given value.

### HasIsActive

`func (o *ProductsUpdateRequest) HasIsActive() bool`

HasIsActive returns a boolean if a field has been set.

### GetExternalId

`func (o *ProductsUpdateRequest) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *ProductsUpdateRequest) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *ProductsUpdateRequest) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.

### HasExternalId

`func (o *ProductsUpdateRequest) HasExternalId() bool`

HasExternalId returns a boolean if a field has been set.

### SetExternalIdNil

`func (o *ProductsUpdateRequest) SetExternalIdNil(b bool)`

 SetExternalIdNil sets the value for ExternalId to be an explicit nil

### UnsetExternalId
`func (o *ProductsUpdateRequest) UnsetExternalId()`

UnsetExternalId ensures that no value is present for ExternalId, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


