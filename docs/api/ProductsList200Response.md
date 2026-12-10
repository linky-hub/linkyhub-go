# ProductsList200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ProductsList200ResponseDataInner**](ProductsList200ResponseDataInner.md) |  | 
**Products** | Pointer to [**[]ProductsList200ResponseDataInner**](ProductsList200ResponseDataInner.md) | Deprecated: the same array as data. | [optional] 
**NextCursor** | **NullableString** | Pass as ?cursor&#x3D; for the next page; null on the last. | 

## Methods

### NewProductsList200Response

`func NewProductsList200Response(data []ProductsList200ResponseDataInner, nextCursor NullableString, ) *ProductsList200Response`

NewProductsList200Response instantiates a new ProductsList200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProductsList200ResponseWithDefaults

`func NewProductsList200ResponseWithDefaults() *ProductsList200Response`

NewProductsList200ResponseWithDefaults instantiates a new ProductsList200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ProductsList200Response) GetData() []ProductsList200ResponseDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ProductsList200Response) GetDataOk() (*[]ProductsList200ResponseDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ProductsList200Response) SetData(v []ProductsList200ResponseDataInner)`

SetData sets Data field to given value.


### GetProducts

`func (o *ProductsList200Response) GetProducts() []ProductsList200ResponseDataInner`

GetProducts returns the Products field if non-nil, zero value otherwise.

### GetProductsOk

`func (o *ProductsList200Response) GetProductsOk() (*[]ProductsList200ResponseDataInner, bool)`

GetProductsOk returns a tuple with the Products field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProducts

`func (o *ProductsList200Response) SetProducts(v []ProductsList200ResponseDataInner)`

SetProducts sets Products field to given value.

### HasProducts

`func (o *ProductsList200Response) HasProducts() bool`

HasProducts returns a boolean if a field has been set.

### GetNextCursor

`func (o *ProductsList200Response) GetNextCursor() string`

GetNextCursor returns the NextCursor field if non-nil, zero value otherwise.

### GetNextCursorOk

`func (o *ProductsList200Response) GetNextCursorOk() (*string, bool)`

GetNextCursorOk returns a tuple with the NextCursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCursor

`func (o *ProductsList200Response) SetNextCursor(v string)`

SetNextCursor sets NextCursor field to given value.


### SetNextCursorNil

`func (o *ProductsList200Response) SetNextCursorNil(b bool)`

 SetNextCursorNil sets the value for NextCursor to be an explicit nil

### UnsetNextCursor
`func (o *ProductsList200Response) UnsetNextCursor()`

UnsetNextCursor ensures that no value is present for NextCursor, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


