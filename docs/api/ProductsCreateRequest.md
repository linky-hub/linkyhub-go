# ProductsCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** |  | 
**Description** | Pointer to **string** | Plain text; line breaks are kept. | [optional] 
**Images** | Pointer to [**[]ProductsCreateRequestImagesInner**](ProductsCreateRequestImagesInner.md) | The whole gallery, cover first. | [optional] 
**PriceCents** | **int32** | In the smallest currency unit: 12.50 is 1250. | 
**CompareAtCents** | Pointer to **NullableInt32** | Shown struck through. Null clears it. | [optional] 
**Currency** | Pointer to **string** | ISO 4217. Defaults to USD. | [optional] 
**SoldOut** | Pointer to **bool** |  | [optional] 
**AllowCustomAmount** | Pointer to **bool** | Pay what you want: the buyer picks the amount. | [optional] 
**MinimumCents** | Pointer to **int32** | With allowCustomAmount: the lowest amount accepted. | [optional] 
**IsPhysical** | Pointer to **bool** | Shipped goods: checkout collects a shipping address and the order waits for fulfilment. | [optional] 
**Inventory** | Pointer to **NullableInt32** | Units in stock; null for unlimited. | [optional] 
**PageId** | Pointer to **string** | Defaults to the main page. | [optional] 
**Variants** | Pointer to [**[]ProductsCreateRequestVariantsInner**](ProductsCreateRequestVariantsInner.md) |  | [optional] 
**ExternalId** | Pointer to **string** | Your own id for it, unique per creator for your app. | [optional] 

## Methods

### NewProductsCreateRequest

`func NewProductsCreateRequest(name string, priceCents int32, ) *ProductsCreateRequest`

NewProductsCreateRequest instantiates a new ProductsCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProductsCreateRequestWithDefaults

`func NewProductsCreateRequestWithDefaults() *ProductsCreateRequest`

NewProductsCreateRequestWithDefaults instantiates a new ProductsCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ProductsCreateRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ProductsCreateRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ProductsCreateRequest) SetName(v string)`

SetName sets Name field to given value.


### GetDescription

`func (o *ProductsCreateRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ProductsCreateRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ProductsCreateRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ProductsCreateRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetImages

`func (o *ProductsCreateRequest) GetImages() []ProductsCreateRequestImagesInner`

GetImages returns the Images field if non-nil, zero value otherwise.

### GetImagesOk

`func (o *ProductsCreateRequest) GetImagesOk() (*[]ProductsCreateRequestImagesInner, bool)`

GetImagesOk returns a tuple with the Images field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImages

`func (o *ProductsCreateRequest) SetImages(v []ProductsCreateRequestImagesInner)`

SetImages sets Images field to given value.

### HasImages

`func (o *ProductsCreateRequest) HasImages() bool`

HasImages returns a boolean if a field has been set.

### GetPriceCents

`func (o *ProductsCreateRequest) GetPriceCents() int32`

GetPriceCents returns the PriceCents field if non-nil, zero value otherwise.

### GetPriceCentsOk

`func (o *ProductsCreateRequest) GetPriceCentsOk() (*int32, bool)`

GetPriceCentsOk returns a tuple with the PriceCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriceCents

`func (o *ProductsCreateRequest) SetPriceCents(v int32)`

SetPriceCents sets PriceCents field to given value.


### GetCompareAtCents

`func (o *ProductsCreateRequest) GetCompareAtCents() int32`

GetCompareAtCents returns the CompareAtCents field if non-nil, zero value otherwise.

### GetCompareAtCentsOk

`func (o *ProductsCreateRequest) GetCompareAtCentsOk() (*int32, bool)`

GetCompareAtCentsOk returns a tuple with the CompareAtCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompareAtCents

`func (o *ProductsCreateRequest) SetCompareAtCents(v int32)`

SetCompareAtCents sets CompareAtCents field to given value.

### HasCompareAtCents

`func (o *ProductsCreateRequest) HasCompareAtCents() bool`

HasCompareAtCents returns a boolean if a field has been set.

### SetCompareAtCentsNil

`func (o *ProductsCreateRequest) SetCompareAtCentsNil(b bool)`

 SetCompareAtCentsNil sets the value for CompareAtCents to be an explicit nil

### UnsetCompareAtCents
`func (o *ProductsCreateRequest) UnsetCompareAtCents()`

UnsetCompareAtCents ensures that no value is present for CompareAtCents, not even an explicit nil
### GetCurrency

`func (o *ProductsCreateRequest) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *ProductsCreateRequest) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *ProductsCreateRequest) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *ProductsCreateRequest) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetSoldOut

`func (o *ProductsCreateRequest) GetSoldOut() bool`

GetSoldOut returns the SoldOut field if non-nil, zero value otherwise.

### GetSoldOutOk

`func (o *ProductsCreateRequest) GetSoldOutOk() (*bool, bool)`

GetSoldOutOk returns a tuple with the SoldOut field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSoldOut

`func (o *ProductsCreateRequest) SetSoldOut(v bool)`

SetSoldOut sets SoldOut field to given value.

### HasSoldOut

`func (o *ProductsCreateRequest) HasSoldOut() bool`

HasSoldOut returns a boolean if a field has been set.

### GetAllowCustomAmount

`func (o *ProductsCreateRequest) GetAllowCustomAmount() bool`

GetAllowCustomAmount returns the AllowCustomAmount field if non-nil, zero value otherwise.

### GetAllowCustomAmountOk

`func (o *ProductsCreateRequest) GetAllowCustomAmountOk() (*bool, bool)`

GetAllowCustomAmountOk returns a tuple with the AllowCustomAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowCustomAmount

`func (o *ProductsCreateRequest) SetAllowCustomAmount(v bool)`

SetAllowCustomAmount sets AllowCustomAmount field to given value.

### HasAllowCustomAmount

`func (o *ProductsCreateRequest) HasAllowCustomAmount() bool`

HasAllowCustomAmount returns a boolean if a field has been set.

### GetMinimumCents

`func (o *ProductsCreateRequest) GetMinimumCents() int32`

GetMinimumCents returns the MinimumCents field if non-nil, zero value otherwise.

### GetMinimumCentsOk

`func (o *ProductsCreateRequest) GetMinimumCentsOk() (*int32, bool)`

GetMinimumCentsOk returns a tuple with the MinimumCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimumCents

`func (o *ProductsCreateRequest) SetMinimumCents(v int32)`

SetMinimumCents sets MinimumCents field to given value.

### HasMinimumCents

`func (o *ProductsCreateRequest) HasMinimumCents() bool`

HasMinimumCents returns a boolean if a field has been set.

### GetIsPhysical

`func (o *ProductsCreateRequest) GetIsPhysical() bool`

GetIsPhysical returns the IsPhysical field if non-nil, zero value otherwise.

### GetIsPhysicalOk

`func (o *ProductsCreateRequest) GetIsPhysicalOk() (*bool, bool)`

GetIsPhysicalOk returns a tuple with the IsPhysical field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPhysical

`func (o *ProductsCreateRequest) SetIsPhysical(v bool)`

SetIsPhysical sets IsPhysical field to given value.

### HasIsPhysical

`func (o *ProductsCreateRequest) HasIsPhysical() bool`

HasIsPhysical returns a boolean if a field has been set.

### GetInventory

`func (o *ProductsCreateRequest) GetInventory() int32`

GetInventory returns the Inventory field if non-nil, zero value otherwise.

### GetInventoryOk

`func (o *ProductsCreateRequest) GetInventoryOk() (*int32, bool)`

GetInventoryOk returns a tuple with the Inventory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInventory

`func (o *ProductsCreateRequest) SetInventory(v int32)`

SetInventory sets Inventory field to given value.

### HasInventory

`func (o *ProductsCreateRequest) HasInventory() bool`

HasInventory returns a boolean if a field has been set.

### SetInventoryNil

`func (o *ProductsCreateRequest) SetInventoryNil(b bool)`

 SetInventoryNil sets the value for Inventory to be an explicit nil

### UnsetInventory
`func (o *ProductsCreateRequest) UnsetInventory()`

UnsetInventory ensures that no value is present for Inventory, not even an explicit nil
### GetPageId

`func (o *ProductsCreateRequest) GetPageId() string`

GetPageId returns the PageId field if non-nil, zero value otherwise.

### GetPageIdOk

`func (o *ProductsCreateRequest) GetPageIdOk() (*string, bool)`

GetPageIdOk returns a tuple with the PageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageId

`func (o *ProductsCreateRequest) SetPageId(v string)`

SetPageId sets PageId field to given value.

### HasPageId

`func (o *ProductsCreateRequest) HasPageId() bool`

HasPageId returns a boolean if a field has been set.

### GetVariants

`func (o *ProductsCreateRequest) GetVariants() []ProductsCreateRequestVariantsInner`

GetVariants returns the Variants field if non-nil, zero value otherwise.

### GetVariantsOk

`func (o *ProductsCreateRequest) GetVariantsOk() (*[]ProductsCreateRequestVariantsInner, bool)`

GetVariantsOk returns a tuple with the Variants field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariants

`func (o *ProductsCreateRequest) SetVariants(v []ProductsCreateRequestVariantsInner)`

SetVariants sets Variants field to given value.

### HasVariants

`func (o *ProductsCreateRequest) HasVariants() bool`

HasVariants returns a boolean if a field has been set.

### GetExternalId

`func (o *ProductsCreateRequest) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *ProductsCreateRequest) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *ProductsCreateRequest) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.

### HasExternalId

`func (o *ProductsCreateRequest) HasExternalId() bool`

HasExternalId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


