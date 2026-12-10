# BlocksCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | A block type, e.g. LINK, TEXT, PRODUCT. | 
**AfterBlockId** | Pointer to **string** |  | [optional] 
**Settings** | Pointer to **map[string]interface{}** | Checked against the block type’s schema. | [optional] 

## Methods

### NewBlocksCreateRequest

`func NewBlocksCreateRequest(type_ string, ) *BlocksCreateRequest`

NewBlocksCreateRequest instantiates a new BlocksCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksCreateRequestWithDefaults

`func NewBlocksCreateRequestWithDefaults() *BlocksCreateRequest`

NewBlocksCreateRequestWithDefaults instantiates a new BlocksCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *BlocksCreateRequest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *BlocksCreateRequest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *BlocksCreateRequest) SetType(v string)`

SetType sets Type field to given value.


### GetAfterBlockId

`func (o *BlocksCreateRequest) GetAfterBlockId() string`

GetAfterBlockId returns the AfterBlockId field if non-nil, zero value otherwise.

### GetAfterBlockIdOk

`func (o *BlocksCreateRequest) GetAfterBlockIdOk() (*string, bool)`

GetAfterBlockIdOk returns a tuple with the AfterBlockId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAfterBlockId

`func (o *BlocksCreateRequest) SetAfterBlockId(v string)`

SetAfterBlockId sets AfterBlockId field to given value.

### HasAfterBlockId

`func (o *BlocksCreateRequest) HasAfterBlockId() bool`

HasAfterBlockId returns a boolean if a field has been set.

### GetSettings

`func (o *BlocksCreateRequest) GetSettings() map[string]interface{}`

GetSettings returns the Settings field if non-nil, zero value otherwise.

### GetSettingsOk

`func (o *BlocksCreateRequest) GetSettingsOk() (*map[string]interface{}, bool)`

GetSettingsOk returns a tuple with the Settings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSettings

`func (o *BlocksCreateRequest) SetSettings(v map[string]interface{})`

SetSettings sets Settings field to given value.

### HasSettings

`func (o *BlocksCreateRequest) HasSettings() bool`

HasSettings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


