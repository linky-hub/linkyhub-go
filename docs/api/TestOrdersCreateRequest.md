# TestOrdersCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProductId** | **string** | The product id. | 
**VariantId** | Pointer to **string** | Required when the product has variants. | [optional] 
**Buyer** | Pointer to [**TestOrdersCreateRequestBuyer**](TestOrdersCreateRequestBuyer.md) |  | [optional] 

## Methods

### NewTestOrdersCreateRequest

`func NewTestOrdersCreateRequest(productId string, ) *TestOrdersCreateRequest`

NewTestOrdersCreateRequest instantiates a new TestOrdersCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestOrdersCreateRequestWithDefaults

`func NewTestOrdersCreateRequestWithDefaults() *TestOrdersCreateRequest`

NewTestOrdersCreateRequestWithDefaults instantiates a new TestOrdersCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProductId

`func (o *TestOrdersCreateRequest) GetProductId() string`

GetProductId returns the ProductId field if non-nil, zero value otherwise.

### GetProductIdOk

`func (o *TestOrdersCreateRequest) GetProductIdOk() (*string, bool)`

GetProductIdOk returns a tuple with the ProductId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductId

`func (o *TestOrdersCreateRequest) SetProductId(v string)`

SetProductId sets ProductId field to given value.


### GetVariantId

`func (o *TestOrdersCreateRequest) GetVariantId() string`

GetVariantId returns the VariantId field if non-nil, zero value otherwise.

### GetVariantIdOk

`func (o *TestOrdersCreateRequest) GetVariantIdOk() (*string, bool)`

GetVariantIdOk returns a tuple with the VariantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariantId

`func (o *TestOrdersCreateRequest) SetVariantId(v string)`

SetVariantId sets VariantId field to given value.

### HasVariantId

`func (o *TestOrdersCreateRequest) HasVariantId() bool`

HasVariantId returns a boolean if a field has been set.

### GetBuyer

`func (o *TestOrdersCreateRequest) GetBuyer() TestOrdersCreateRequestBuyer`

GetBuyer returns the Buyer field if non-nil, zero value otherwise.

### GetBuyerOk

`func (o *TestOrdersCreateRequest) GetBuyerOk() (*TestOrdersCreateRequestBuyer, bool)`

GetBuyerOk returns a tuple with the Buyer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyer

`func (o *TestOrdersCreateRequest) SetBuyer(v TestOrdersCreateRequestBuyer)`

SetBuyer sets Buyer field to given value.

### HasBuyer

`func (o *TestOrdersCreateRequest) HasBuyer() bool`

HasBuyer returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


