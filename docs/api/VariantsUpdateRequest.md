# VariantsUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | Shown to buyers, e.g. \&quot;Large / Blue\&quot;. | [optional] 
**Sku** | Pointer to **NullableString** |  | [optional] 
**PriceCents** | Pointer to **NullableInt32** | Null or omitted: the product price. | [optional] 
**CompareAtCents** | Pointer to **NullableInt32** |  | [optional] 
**Inventory** | Pointer to **NullableInt32** | Null or omitted: untracked. | [optional] 
**IsActive** | Pointer to **bool** |  | [optional] 
**Position** | Pointer to **int32** |  | [optional] 

## Methods

### NewVariantsUpdateRequest

`func NewVariantsUpdateRequest() *VariantsUpdateRequest`

NewVariantsUpdateRequest instantiates a new VariantsUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVariantsUpdateRequestWithDefaults

`func NewVariantsUpdateRequestWithDefaults() *VariantsUpdateRequest`

NewVariantsUpdateRequestWithDefaults instantiates a new VariantsUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *VariantsUpdateRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *VariantsUpdateRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *VariantsUpdateRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *VariantsUpdateRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetSku

`func (o *VariantsUpdateRequest) GetSku() string`

GetSku returns the Sku field if non-nil, zero value otherwise.

### GetSkuOk

`func (o *VariantsUpdateRequest) GetSkuOk() (*string, bool)`

GetSkuOk returns a tuple with the Sku field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSku

`func (o *VariantsUpdateRequest) SetSku(v string)`

SetSku sets Sku field to given value.

### HasSku

`func (o *VariantsUpdateRequest) HasSku() bool`

HasSku returns a boolean if a field has been set.

### SetSkuNil

`func (o *VariantsUpdateRequest) SetSkuNil(b bool)`

 SetSkuNil sets the value for Sku to be an explicit nil

### UnsetSku
`func (o *VariantsUpdateRequest) UnsetSku()`

UnsetSku ensures that no value is present for Sku, not even an explicit nil
### GetPriceCents

`func (o *VariantsUpdateRequest) GetPriceCents() int32`

GetPriceCents returns the PriceCents field if non-nil, zero value otherwise.

### GetPriceCentsOk

`func (o *VariantsUpdateRequest) GetPriceCentsOk() (*int32, bool)`

GetPriceCentsOk returns a tuple with the PriceCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriceCents

`func (o *VariantsUpdateRequest) SetPriceCents(v int32)`

SetPriceCents sets PriceCents field to given value.

### HasPriceCents

`func (o *VariantsUpdateRequest) HasPriceCents() bool`

HasPriceCents returns a boolean if a field has been set.

### SetPriceCentsNil

`func (o *VariantsUpdateRequest) SetPriceCentsNil(b bool)`

 SetPriceCentsNil sets the value for PriceCents to be an explicit nil

### UnsetPriceCents
`func (o *VariantsUpdateRequest) UnsetPriceCents()`

UnsetPriceCents ensures that no value is present for PriceCents, not even an explicit nil
### GetCompareAtCents

`func (o *VariantsUpdateRequest) GetCompareAtCents() int32`

GetCompareAtCents returns the CompareAtCents field if non-nil, zero value otherwise.

### GetCompareAtCentsOk

`func (o *VariantsUpdateRequest) GetCompareAtCentsOk() (*int32, bool)`

GetCompareAtCentsOk returns a tuple with the CompareAtCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompareAtCents

`func (o *VariantsUpdateRequest) SetCompareAtCents(v int32)`

SetCompareAtCents sets CompareAtCents field to given value.

### HasCompareAtCents

`func (o *VariantsUpdateRequest) HasCompareAtCents() bool`

HasCompareAtCents returns a boolean if a field has been set.

### SetCompareAtCentsNil

`func (o *VariantsUpdateRequest) SetCompareAtCentsNil(b bool)`

 SetCompareAtCentsNil sets the value for CompareAtCents to be an explicit nil

### UnsetCompareAtCents
`func (o *VariantsUpdateRequest) UnsetCompareAtCents()`

UnsetCompareAtCents ensures that no value is present for CompareAtCents, not even an explicit nil
### GetInventory

`func (o *VariantsUpdateRequest) GetInventory() int32`

GetInventory returns the Inventory field if non-nil, zero value otherwise.

### GetInventoryOk

`func (o *VariantsUpdateRequest) GetInventoryOk() (*int32, bool)`

GetInventoryOk returns a tuple with the Inventory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInventory

`func (o *VariantsUpdateRequest) SetInventory(v int32)`

SetInventory sets Inventory field to given value.

### HasInventory

`func (o *VariantsUpdateRequest) HasInventory() bool`

HasInventory returns a boolean if a field has been set.

### SetInventoryNil

`func (o *VariantsUpdateRequest) SetInventoryNil(b bool)`

 SetInventoryNil sets the value for Inventory to be an explicit nil

### UnsetInventory
`func (o *VariantsUpdateRequest) UnsetInventory()`

UnsetInventory ensures that no value is present for Inventory, not even an explicit nil
### GetIsActive

`func (o *VariantsUpdateRequest) GetIsActive() bool`

GetIsActive returns the IsActive field if non-nil, zero value otherwise.

### GetIsActiveOk

`func (o *VariantsUpdateRequest) GetIsActiveOk() (*bool, bool)`

GetIsActiveOk returns a tuple with the IsActive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsActive

`func (o *VariantsUpdateRequest) SetIsActive(v bool)`

SetIsActive sets IsActive field to given value.

### HasIsActive

`func (o *VariantsUpdateRequest) HasIsActive() bool`

HasIsActive returns a boolean if a field has been set.

### GetPosition

`func (o *VariantsUpdateRequest) GetPosition() int32`

GetPosition returns the Position field if non-nil, zero value otherwise.

### GetPositionOk

`func (o *VariantsUpdateRequest) GetPositionOk() (*int32, bool)`

GetPositionOk returns a tuple with the Position field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPosition

`func (o *VariantsUpdateRequest) SetPosition(v int32)`

SetPosition sets Position field to given value.

### HasPosition

`func (o *VariantsUpdateRequest) HasPosition() bool`

HasPosition returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


