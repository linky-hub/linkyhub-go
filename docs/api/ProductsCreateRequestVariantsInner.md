# ProductsCreateRequestVariantsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Shown to buyers, e.g. \&quot;Large / Blue\&quot;. | 
**Sku** | Pointer to **NullableString** |  | [optional] 
**PriceCents** | Pointer to **NullableInt32** | Null or omitted: the product price. | [optional] 
**CompareAtCents** | Pointer to **NullableInt32** |  | [optional] 
**Inventory** | Pointer to **NullableInt32** | Null or omitted: untracked. | [optional] 
**IsActive** | Pointer to **bool** |  | [optional] 

## Methods

### NewProductsCreateRequestVariantsInner

`func NewProductsCreateRequestVariantsInner(name string, ) *ProductsCreateRequestVariantsInner`

NewProductsCreateRequestVariantsInner instantiates a new ProductsCreateRequestVariantsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProductsCreateRequestVariantsInnerWithDefaults

`func NewProductsCreateRequestVariantsInnerWithDefaults() *ProductsCreateRequestVariantsInner`

NewProductsCreateRequestVariantsInnerWithDefaults instantiates a new ProductsCreateRequestVariantsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ProductsCreateRequestVariantsInner) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ProductsCreateRequestVariantsInner) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ProductsCreateRequestVariantsInner) SetName(v string)`

SetName sets Name field to given value.


### GetSku

`func (o *ProductsCreateRequestVariantsInner) GetSku() string`

GetSku returns the Sku field if non-nil, zero value otherwise.

### GetSkuOk

`func (o *ProductsCreateRequestVariantsInner) GetSkuOk() (*string, bool)`

GetSkuOk returns a tuple with the Sku field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSku

`func (o *ProductsCreateRequestVariantsInner) SetSku(v string)`

SetSku sets Sku field to given value.

### HasSku

`func (o *ProductsCreateRequestVariantsInner) HasSku() bool`

HasSku returns a boolean if a field has been set.

### SetSkuNil

`func (o *ProductsCreateRequestVariantsInner) SetSkuNil(b bool)`

 SetSkuNil sets the value for Sku to be an explicit nil

### UnsetSku
`func (o *ProductsCreateRequestVariantsInner) UnsetSku()`

UnsetSku ensures that no value is present for Sku, not even an explicit nil
### GetPriceCents

`func (o *ProductsCreateRequestVariantsInner) GetPriceCents() int32`

GetPriceCents returns the PriceCents field if non-nil, zero value otherwise.

### GetPriceCentsOk

`func (o *ProductsCreateRequestVariantsInner) GetPriceCentsOk() (*int32, bool)`

GetPriceCentsOk returns a tuple with the PriceCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriceCents

`func (o *ProductsCreateRequestVariantsInner) SetPriceCents(v int32)`

SetPriceCents sets PriceCents field to given value.

### HasPriceCents

`func (o *ProductsCreateRequestVariantsInner) HasPriceCents() bool`

HasPriceCents returns a boolean if a field has been set.

### SetPriceCentsNil

`func (o *ProductsCreateRequestVariantsInner) SetPriceCentsNil(b bool)`

 SetPriceCentsNil sets the value for PriceCents to be an explicit nil

### UnsetPriceCents
`func (o *ProductsCreateRequestVariantsInner) UnsetPriceCents()`

UnsetPriceCents ensures that no value is present for PriceCents, not even an explicit nil
### GetCompareAtCents

`func (o *ProductsCreateRequestVariantsInner) GetCompareAtCents() int32`

GetCompareAtCents returns the CompareAtCents field if non-nil, zero value otherwise.

### GetCompareAtCentsOk

`func (o *ProductsCreateRequestVariantsInner) GetCompareAtCentsOk() (*int32, bool)`

GetCompareAtCentsOk returns a tuple with the CompareAtCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompareAtCents

`func (o *ProductsCreateRequestVariantsInner) SetCompareAtCents(v int32)`

SetCompareAtCents sets CompareAtCents field to given value.

### HasCompareAtCents

`func (o *ProductsCreateRequestVariantsInner) HasCompareAtCents() bool`

HasCompareAtCents returns a boolean if a field has been set.

### SetCompareAtCentsNil

`func (o *ProductsCreateRequestVariantsInner) SetCompareAtCentsNil(b bool)`

 SetCompareAtCentsNil sets the value for CompareAtCents to be an explicit nil

### UnsetCompareAtCents
`func (o *ProductsCreateRequestVariantsInner) UnsetCompareAtCents()`

UnsetCompareAtCents ensures that no value is present for CompareAtCents, not even an explicit nil
### GetInventory

`func (o *ProductsCreateRequestVariantsInner) GetInventory() int32`

GetInventory returns the Inventory field if non-nil, zero value otherwise.

### GetInventoryOk

`func (o *ProductsCreateRequestVariantsInner) GetInventoryOk() (*int32, bool)`

GetInventoryOk returns a tuple with the Inventory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInventory

`func (o *ProductsCreateRequestVariantsInner) SetInventory(v int32)`

SetInventory sets Inventory field to given value.

### HasInventory

`func (o *ProductsCreateRequestVariantsInner) HasInventory() bool`

HasInventory returns a boolean if a field has been set.

### SetInventoryNil

`func (o *ProductsCreateRequestVariantsInner) SetInventoryNil(b bool)`

 SetInventoryNil sets the value for Inventory to be an explicit nil

### UnsetInventory
`func (o *ProductsCreateRequestVariantsInner) UnsetInventory()`

UnsetInventory ensures that no value is present for Inventory, not even an explicit nil
### GetIsActive

`func (o *ProductsCreateRequestVariantsInner) GetIsActive() bool`

GetIsActive returns the IsActive field if non-nil, zero value otherwise.

### GetIsActiveOk

`func (o *ProductsCreateRequestVariantsInner) GetIsActiveOk() (*bool, bool)`

GetIsActiveOk returns a tuple with the IsActive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsActive

`func (o *ProductsCreateRequestVariantsInner) SetIsActive(v bool)`

SetIsActive sets IsActive field to given value.

### HasIsActive

`func (o *ProductsCreateRequestVariantsInner) HasIsActive() bool`

HasIsActive returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


