# InventorySetRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Inventory** | **NullableInt32** |  | 

## Methods

### NewInventorySetRequest

`func NewInventorySetRequest(inventory NullableInt32, ) *InventorySetRequest`

NewInventorySetRequest instantiates a new InventorySetRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInventorySetRequestWithDefaults

`func NewInventorySetRequestWithDefaults() *InventorySetRequest`

NewInventorySetRequestWithDefaults instantiates a new InventorySetRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInventory

`func (o *InventorySetRequest) GetInventory() int32`

GetInventory returns the Inventory field if non-nil, zero value otherwise.

### GetInventoryOk

`func (o *InventorySetRequest) GetInventoryOk() (*int32, bool)`

GetInventoryOk returns a tuple with the Inventory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInventory

`func (o *InventorySetRequest) SetInventory(v int32)`

SetInventory sets Inventory field to given value.


### SetInventoryNil

`func (o *InventorySetRequest) SetInventoryNil(b bool)`

 SetInventoryNil sets the value for Inventory to be an explicit nil

### UnsetInventory
`func (o *InventorySetRequest) UnsetInventory()`

UnsetInventory ensures that no value is present for Inventory, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


