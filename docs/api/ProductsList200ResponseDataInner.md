# ProductsList200ResponseDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**BlockId** | **NullableString** |  | 
**Kind** | **string** |  | 
**Name** | **string** |  | 
**Description** | **NullableString** |  | 
**Images** | [**[]ProductsList200ResponseDataInnerImagesInner**](ProductsList200ResponseDataInnerImagesInner.md) |  | 
**PriceCents** | **int32** |  | 
**CompareAtCents** | **NullableInt32** |  | 
**Currency** | **string** |  | 
**IsActive** | **bool** |  | 
**IsPhysical** | **bool** |  | 
**SoldOut** | **bool** |  | 
**Inventory** | **NullableInt32** |  | 
**Variants** | [**[]ProductsList200ResponseDataInnerVariantsInner**](ProductsList200ResponseDataInnerVariantsInner.md) |  | 
**SalesCount** | **int32** |  | 
**Source** | **string** |  | 
**EditableInPlace** | **bool** |  | 
**ExternalId** | **NullableString** | Your own id for the product, as you set it. Other apps never see it. | 
**Url** | **NullableString** | The product on the creator’s public page; null when no block sells it. | 
**UpdatedAt** | **time.Time** | The latest change to the product or any of its variants. | 

## Methods

### NewProductsList200ResponseDataInner

`func NewProductsList200ResponseDataInner(id string, blockId NullableString, kind string, name string, description NullableString, images []ProductsList200ResponseDataInnerImagesInner, priceCents int32, compareAtCents NullableInt32, currency string, isActive bool, isPhysical bool, soldOut bool, inventory NullableInt32, variants []ProductsList200ResponseDataInnerVariantsInner, salesCount int32, source string, editableInPlace bool, externalId NullableString, url NullableString, updatedAt time.Time, ) *ProductsList200ResponseDataInner`

NewProductsList200ResponseDataInner instantiates a new ProductsList200ResponseDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProductsList200ResponseDataInnerWithDefaults

`func NewProductsList200ResponseDataInnerWithDefaults() *ProductsList200ResponseDataInner`

NewProductsList200ResponseDataInnerWithDefaults instantiates a new ProductsList200ResponseDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ProductsList200ResponseDataInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ProductsList200ResponseDataInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ProductsList200ResponseDataInner) SetId(v string)`

SetId sets Id field to given value.


### GetBlockId

`func (o *ProductsList200ResponseDataInner) GetBlockId() string`

GetBlockId returns the BlockId field if non-nil, zero value otherwise.

### GetBlockIdOk

`func (o *ProductsList200ResponseDataInner) GetBlockIdOk() (*string, bool)`

GetBlockIdOk returns a tuple with the BlockId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockId

`func (o *ProductsList200ResponseDataInner) SetBlockId(v string)`

SetBlockId sets BlockId field to given value.


### SetBlockIdNil

`func (o *ProductsList200ResponseDataInner) SetBlockIdNil(b bool)`

 SetBlockIdNil sets the value for BlockId to be an explicit nil

### UnsetBlockId
`func (o *ProductsList200ResponseDataInner) UnsetBlockId()`

UnsetBlockId ensures that no value is present for BlockId, not even an explicit nil
### GetKind

`func (o *ProductsList200ResponseDataInner) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *ProductsList200ResponseDataInner) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *ProductsList200ResponseDataInner) SetKind(v string)`

SetKind sets Kind field to given value.


### GetName

`func (o *ProductsList200ResponseDataInner) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ProductsList200ResponseDataInner) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ProductsList200ResponseDataInner) SetName(v string)`

SetName sets Name field to given value.


### GetDescription

`func (o *ProductsList200ResponseDataInner) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ProductsList200ResponseDataInner) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ProductsList200ResponseDataInner) SetDescription(v string)`

SetDescription sets Description field to given value.


### SetDescriptionNil

`func (o *ProductsList200ResponseDataInner) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *ProductsList200ResponseDataInner) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetImages

`func (o *ProductsList200ResponseDataInner) GetImages() []ProductsList200ResponseDataInnerImagesInner`

GetImages returns the Images field if non-nil, zero value otherwise.

### GetImagesOk

`func (o *ProductsList200ResponseDataInner) GetImagesOk() (*[]ProductsList200ResponseDataInnerImagesInner, bool)`

GetImagesOk returns a tuple with the Images field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImages

`func (o *ProductsList200ResponseDataInner) SetImages(v []ProductsList200ResponseDataInnerImagesInner)`

SetImages sets Images field to given value.


### GetPriceCents

`func (o *ProductsList200ResponseDataInner) GetPriceCents() int32`

GetPriceCents returns the PriceCents field if non-nil, zero value otherwise.

### GetPriceCentsOk

`func (o *ProductsList200ResponseDataInner) GetPriceCentsOk() (*int32, bool)`

GetPriceCentsOk returns a tuple with the PriceCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriceCents

`func (o *ProductsList200ResponseDataInner) SetPriceCents(v int32)`

SetPriceCents sets PriceCents field to given value.


### GetCompareAtCents

`func (o *ProductsList200ResponseDataInner) GetCompareAtCents() int32`

GetCompareAtCents returns the CompareAtCents field if non-nil, zero value otherwise.

### GetCompareAtCentsOk

`func (o *ProductsList200ResponseDataInner) GetCompareAtCentsOk() (*int32, bool)`

GetCompareAtCentsOk returns a tuple with the CompareAtCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompareAtCents

`func (o *ProductsList200ResponseDataInner) SetCompareAtCents(v int32)`

SetCompareAtCents sets CompareAtCents field to given value.


### SetCompareAtCentsNil

`func (o *ProductsList200ResponseDataInner) SetCompareAtCentsNil(b bool)`

 SetCompareAtCentsNil sets the value for CompareAtCents to be an explicit nil

### UnsetCompareAtCents
`func (o *ProductsList200ResponseDataInner) UnsetCompareAtCents()`

UnsetCompareAtCents ensures that no value is present for CompareAtCents, not even an explicit nil
### GetCurrency

`func (o *ProductsList200ResponseDataInner) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *ProductsList200ResponseDataInner) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *ProductsList200ResponseDataInner) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### GetIsActive

`func (o *ProductsList200ResponseDataInner) GetIsActive() bool`

GetIsActive returns the IsActive field if non-nil, zero value otherwise.

### GetIsActiveOk

`func (o *ProductsList200ResponseDataInner) GetIsActiveOk() (*bool, bool)`

GetIsActiveOk returns a tuple with the IsActive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsActive

`func (o *ProductsList200ResponseDataInner) SetIsActive(v bool)`

SetIsActive sets IsActive field to given value.


### GetIsPhysical

`func (o *ProductsList200ResponseDataInner) GetIsPhysical() bool`

GetIsPhysical returns the IsPhysical field if non-nil, zero value otherwise.

### GetIsPhysicalOk

`func (o *ProductsList200ResponseDataInner) GetIsPhysicalOk() (*bool, bool)`

GetIsPhysicalOk returns a tuple with the IsPhysical field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPhysical

`func (o *ProductsList200ResponseDataInner) SetIsPhysical(v bool)`

SetIsPhysical sets IsPhysical field to given value.


### GetSoldOut

`func (o *ProductsList200ResponseDataInner) GetSoldOut() bool`

GetSoldOut returns the SoldOut field if non-nil, zero value otherwise.

### GetSoldOutOk

`func (o *ProductsList200ResponseDataInner) GetSoldOutOk() (*bool, bool)`

GetSoldOutOk returns a tuple with the SoldOut field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSoldOut

`func (o *ProductsList200ResponseDataInner) SetSoldOut(v bool)`

SetSoldOut sets SoldOut field to given value.


### GetInventory

`func (o *ProductsList200ResponseDataInner) GetInventory() int32`

GetInventory returns the Inventory field if non-nil, zero value otherwise.

### GetInventoryOk

`func (o *ProductsList200ResponseDataInner) GetInventoryOk() (*int32, bool)`

GetInventoryOk returns a tuple with the Inventory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInventory

`func (o *ProductsList200ResponseDataInner) SetInventory(v int32)`

SetInventory sets Inventory field to given value.


### SetInventoryNil

`func (o *ProductsList200ResponseDataInner) SetInventoryNil(b bool)`

 SetInventoryNil sets the value for Inventory to be an explicit nil

### UnsetInventory
`func (o *ProductsList200ResponseDataInner) UnsetInventory()`

UnsetInventory ensures that no value is present for Inventory, not even an explicit nil
### GetVariants

`func (o *ProductsList200ResponseDataInner) GetVariants() []ProductsList200ResponseDataInnerVariantsInner`

GetVariants returns the Variants field if non-nil, zero value otherwise.

### GetVariantsOk

`func (o *ProductsList200ResponseDataInner) GetVariantsOk() (*[]ProductsList200ResponseDataInnerVariantsInner, bool)`

GetVariantsOk returns a tuple with the Variants field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariants

`func (o *ProductsList200ResponseDataInner) SetVariants(v []ProductsList200ResponseDataInnerVariantsInner)`

SetVariants sets Variants field to given value.


### GetSalesCount

`func (o *ProductsList200ResponseDataInner) GetSalesCount() int32`

GetSalesCount returns the SalesCount field if non-nil, zero value otherwise.

### GetSalesCountOk

`func (o *ProductsList200ResponseDataInner) GetSalesCountOk() (*int32, bool)`

GetSalesCountOk returns a tuple with the SalesCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesCount

`func (o *ProductsList200ResponseDataInner) SetSalesCount(v int32)`

SetSalesCount sets SalesCount field to given value.


### GetSource

`func (o *ProductsList200ResponseDataInner) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *ProductsList200ResponseDataInner) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *ProductsList200ResponseDataInner) SetSource(v string)`

SetSource sets Source field to given value.


### GetEditableInPlace

`func (o *ProductsList200ResponseDataInner) GetEditableInPlace() bool`

GetEditableInPlace returns the EditableInPlace field if non-nil, zero value otherwise.

### GetEditableInPlaceOk

`func (o *ProductsList200ResponseDataInner) GetEditableInPlaceOk() (*bool, bool)`

GetEditableInPlaceOk returns a tuple with the EditableInPlace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditableInPlace

`func (o *ProductsList200ResponseDataInner) SetEditableInPlace(v bool)`

SetEditableInPlace sets EditableInPlace field to given value.


### GetExternalId

`func (o *ProductsList200ResponseDataInner) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *ProductsList200ResponseDataInner) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *ProductsList200ResponseDataInner) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.


### SetExternalIdNil

`func (o *ProductsList200ResponseDataInner) SetExternalIdNil(b bool)`

 SetExternalIdNil sets the value for ExternalId to be an explicit nil

### UnsetExternalId
`func (o *ProductsList200ResponseDataInner) UnsetExternalId()`

UnsetExternalId ensures that no value is present for ExternalId, not even an explicit nil
### GetUrl

`func (o *ProductsList200ResponseDataInner) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ProductsList200ResponseDataInner) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ProductsList200ResponseDataInner) SetUrl(v string)`

SetUrl sets Url field to given value.


### SetUrlNil

`func (o *ProductsList200ResponseDataInner) SetUrlNil(b bool)`

 SetUrlNil sets the value for Url to be an explicit nil

### UnsetUrl
`func (o *ProductsList200ResponseDataInner) UnsetUrl()`

UnsetUrl ensures that no value is present for Url, not even an explicit nil
### GetUpdatedAt

`func (o *ProductsList200ResponseDataInner) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ProductsList200ResponseDataInner) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ProductsList200ResponseDataInner) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


