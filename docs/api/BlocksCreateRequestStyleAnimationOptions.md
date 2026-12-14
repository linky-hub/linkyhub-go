# BlocksCreateRequestStyleAnimationOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DurationMs** | Pointer to **int32** | In ms, 100 to 10000. Default per animation (entrances 500-600, loops 2000-2800). | [optional] 
**DelayMs** | Pointer to **int32** | In ms before it starts, 0 to 10000. Default 0. | [optional] 
**Repeat** | Pointer to **NullableInt32** |  | [optional] 
**Intensity** | Pointer to **float32** | Distance/size multiplier, 0.25 to 3. Default 1. | [optional] 

## Methods

### NewBlocksCreateRequestStyleAnimationOptions

`func NewBlocksCreateRequestStyleAnimationOptions() *BlocksCreateRequestStyleAnimationOptions`

NewBlocksCreateRequestStyleAnimationOptions instantiates a new BlocksCreateRequestStyleAnimationOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksCreateRequestStyleAnimationOptionsWithDefaults

`func NewBlocksCreateRequestStyleAnimationOptionsWithDefaults() *BlocksCreateRequestStyleAnimationOptions`

NewBlocksCreateRequestStyleAnimationOptionsWithDefaults instantiates a new BlocksCreateRequestStyleAnimationOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDurationMs

`func (o *BlocksCreateRequestStyleAnimationOptions) GetDurationMs() int32`

GetDurationMs returns the DurationMs field if non-nil, zero value otherwise.

### GetDurationMsOk

`func (o *BlocksCreateRequestStyleAnimationOptions) GetDurationMsOk() (*int32, bool)`

GetDurationMsOk returns a tuple with the DurationMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationMs

`func (o *BlocksCreateRequestStyleAnimationOptions) SetDurationMs(v int32)`

SetDurationMs sets DurationMs field to given value.

### HasDurationMs

`func (o *BlocksCreateRequestStyleAnimationOptions) HasDurationMs() bool`

HasDurationMs returns a boolean if a field has been set.

### GetDelayMs

`func (o *BlocksCreateRequestStyleAnimationOptions) GetDelayMs() int32`

GetDelayMs returns the DelayMs field if non-nil, zero value otherwise.

### GetDelayMsOk

`func (o *BlocksCreateRequestStyleAnimationOptions) GetDelayMsOk() (*int32, bool)`

GetDelayMsOk returns a tuple with the DelayMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelayMs

`func (o *BlocksCreateRequestStyleAnimationOptions) SetDelayMs(v int32)`

SetDelayMs sets DelayMs field to given value.

### HasDelayMs

`func (o *BlocksCreateRequestStyleAnimationOptions) HasDelayMs() bool`

HasDelayMs returns a boolean if a field has been set.

### GetRepeat

`func (o *BlocksCreateRequestStyleAnimationOptions) GetRepeat() int32`

GetRepeat returns the Repeat field if non-nil, zero value otherwise.

### GetRepeatOk

`func (o *BlocksCreateRequestStyleAnimationOptions) GetRepeatOk() (*int32, bool)`

GetRepeatOk returns a tuple with the Repeat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeat

`func (o *BlocksCreateRequestStyleAnimationOptions) SetRepeat(v int32)`

SetRepeat sets Repeat field to given value.

### HasRepeat

`func (o *BlocksCreateRequestStyleAnimationOptions) HasRepeat() bool`

HasRepeat returns a boolean if a field has been set.

### SetRepeatNil

`func (o *BlocksCreateRequestStyleAnimationOptions) SetRepeatNil(b bool)`

 SetRepeatNil sets the value for Repeat to be an explicit nil

### UnsetRepeat
`func (o *BlocksCreateRequestStyleAnimationOptions) UnsetRepeat()`

UnsetRepeat ensures that no value is present for Repeat, not even an explicit nil
### GetIntensity

`func (o *BlocksCreateRequestStyleAnimationOptions) GetIntensity() float32`

GetIntensity returns the Intensity field if non-nil, zero value otherwise.

### GetIntensityOk

`func (o *BlocksCreateRequestStyleAnimationOptions) GetIntensityOk() (*float32, bool)`

GetIntensityOk returns a tuple with the Intensity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntensity

`func (o *BlocksCreateRequestStyleAnimationOptions) SetIntensity(v float32)`

SetIntensity sets Intensity field to given value.

### HasIntensity

`func (o *BlocksCreateRequestStyleAnimationOptions) HasIntensity() bool`

HasIntensity returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


