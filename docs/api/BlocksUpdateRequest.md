# BlocksUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Settings** | Pointer to **map[string]interface{}** | The full settings; checked against the block type’s schema. | [optional] 
**Hidden** | Pointer to **bool** |  | [optional] 
**Style** | Pointer to [**BlocksUpdateRequestStyle**](BlocksUpdateRequestStyle.md) |  | [optional] 
**VisibleFrom** | Pointer to **NullableTime** |  | [optional] 
**VisibleUntil** | Pointer to **NullableTime** |  | [optional] 
**DryRun** | Pointer to **bool** | Validate the settings only; changes nothing. | [optional] 
**AllowEmpty** | Pointer to **bool** | Allow emptying the type’s required content (see blocks.create). | [optional] 

## Methods

### NewBlocksUpdateRequest

`func NewBlocksUpdateRequest() *BlocksUpdateRequest`

NewBlocksUpdateRequest instantiates a new BlocksUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksUpdateRequestWithDefaults

`func NewBlocksUpdateRequestWithDefaults() *BlocksUpdateRequest`

NewBlocksUpdateRequestWithDefaults instantiates a new BlocksUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSettings

`func (o *BlocksUpdateRequest) GetSettings() map[string]interface{}`

GetSettings returns the Settings field if non-nil, zero value otherwise.

### GetSettingsOk

`func (o *BlocksUpdateRequest) GetSettingsOk() (*map[string]interface{}, bool)`

GetSettingsOk returns a tuple with the Settings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSettings

`func (o *BlocksUpdateRequest) SetSettings(v map[string]interface{})`

SetSettings sets Settings field to given value.

### HasSettings

`func (o *BlocksUpdateRequest) HasSettings() bool`

HasSettings returns a boolean if a field has been set.

### GetHidden

`func (o *BlocksUpdateRequest) GetHidden() bool`

GetHidden returns the Hidden field if non-nil, zero value otherwise.

### GetHiddenOk

`func (o *BlocksUpdateRequest) GetHiddenOk() (*bool, bool)`

GetHiddenOk returns a tuple with the Hidden field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHidden

`func (o *BlocksUpdateRequest) SetHidden(v bool)`

SetHidden sets Hidden field to given value.

### HasHidden

`func (o *BlocksUpdateRequest) HasHidden() bool`

HasHidden returns a boolean if a field has been set.

### GetStyle

`func (o *BlocksUpdateRequest) GetStyle() BlocksUpdateRequestStyle`

GetStyle returns the Style field if non-nil, zero value otherwise.

### GetStyleOk

`func (o *BlocksUpdateRequest) GetStyleOk() (*BlocksUpdateRequestStyle, bool)`

GetStyleOk returns a tuple with the Style field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStyle

`func (o *BlocksUpdateRequest) SetStyle(v BlocksUpdateRequestStyle)`

SetStyle sets Style field to given value.

### HasStyle

`func (o *BlocksUpdateRequest) HasStyle() bool`

HasStyle returns a boolean if a field has been set.

### GetVisibleFrom

`func (o *BlocksUpdateRequest) GetVisibleFrom() time.Time`

GetVisibleFrom returns the VisibleFrom field if non-nil, zero value otherwise.

### GetVisibleFromOk

`func (o *BlocksUpdateRequest) GetVisibleFromOk() (*time.Time, bool)`

GetVisibleFromOk returns a tuple with the VisibleFrom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisibleFrom

`func (o *BlocksUpdateRequest) SetVisibleFrom(v time.Time)`

SetVisibleFrom sets VisibleFrom field to given value.

### HasVisibleFrom

`func (o *BlocksUpdateRequest) HasVisibleFrom() bool`

HasVisibleFrom returns a boolean if a field has been set.

### SetVisibleFromNil

`func (o *BlocksUpdateRequest) SetVisibleFromNil(b bool)`

 SetVisibleFromNil sets the value for VisibleFrom to be an explicit nil

### UnsetVisibleFrom
`func (o *BlocksUpdateRequest) UnsetVisibleFrom()`

UnsetVisibleFrom ensures that no value is present for VisibleFrom, not even an explicit nil
### GetVisibleUntil

`func (o *BlocksUpdateRequest) GetVisibleUntil() time.Time`

GetVisibleUntil returns the VisibleUntil field if non-nil, zero value otherwise.

### GetVisibleUntilOk

`func (o *BlocksUpdateRequest) GetVisibleUntilOk() (*time.Time, bool)`

GetVisibleUntilOk returns a tuple with the VisibleUntil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisibleUntil

`func (o *BlocksUpdateRequest) SetVisibleUntil(v time.Time)`

SetVisibleUntil sets VisibleUntil field to given value.

### HasVisibleUntil

`func (o *BlocksUpdateRequest) HasVisibleUntil() bool`

HasVisibleUntil returns a boolean if a field has been set.

### SetVisibleUntilNil

`func (o *BlocksUpdateRequest) SetVisibleUntilNil(b bool)`

 SetVisibleUntilNil sets the value for VisibleUntil to be an explicit nil

### UnsetVisibleUntil
`func (o *BlocksUpdateRequest) UnsetVisibleUntil()`

UnsetVisibleUntil ensures that no value is present for VisibleUntil, not even an explicit nil
### GetDryRun

`func (o *BlocksUpdateRequest) GetDryRun() bool`

GetDryRun returns the DryRun field if non-nil, zero value otherwise.

### GetDryRunOk

`func (o *BlocksUpdateRequest) GetDryRunOk() (*bool, bool)`

GetDryRunOk returns a tuple with the DryRun field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDryRun

`func (o *BlocksUpdateRequest) SetDryRun(v bool)`

SetDryRun sets DryRun field to given value.

### HasDryRun

`func (o *BlocksUpdateRequest) HasDryRun() bool`

HasDryRun returns a boolean if a field has been set.

### GetAllowEmpty

`func (o *BlocksUpdateRequest) GetAllowEmpty() bool`

GetAllowEmpty returns the AllowEmpty field if non-nil, zero value otherwise.

### GetAllowEmptyOk

`func (o *BlocksUpdateRequest) GetAllowEmptyOk() (*bool, bool)`

GetAllowEmptyOk returns a tuple with the AllowEmpty field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowEmpty

`func (o *BlocksUpdateRequest) SetAllowEmpty(v bool)`

SetAllowEmpty sets AllowEmpty field to given value.

### HasAllowEmpty

`func (o *BlocksUpdateRequest) HasAllowEmpty() bool`

HasAllowEmpty returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


