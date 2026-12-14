# BlocksCreateRequestStyleSurfaceGradient

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | Pointer to **string** | Default \&quot;linear\&quot;. | [optional] 
**Angle** | Pointer to **int32** | Default 135. | [optional] 
**Stops** | [**[]BlocksCreateRequestStyleSurfaceGradientStopsInner**](BlocksCreateRequestStyleSurfaceGradientStopsInner.md) | 2–4 colours; positions in % (spread evenly when absent). | 

## Methods

### NewBlocksCreateRequestStyleSurfaceGradient

`func NewBlocksCreateRequestStyleSurfaceGradient(stops []BlocksCreateRequestStyleSurfaceGradientStopsInner, ) *BlocksCreateRequestStyleSurfaceGradient`

NewBlocksCreateRequestStyleSurfaceGradient instantiates a new BlocksCreateRequestStyleSurfaceGradient object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksCreateRequestStyleSurfaceGradientWithDefaults

`func NewBlocksCreateRequestStyleSurfaceGradientWithDefaults() *BlocksCreateRequestStyleSurfaceGradient`

NewBlocksCreateRequestStyleSurfaceGradientWithDefaults instantiates a new BlocksCreateRequestStyleSurfaceGradient object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *BlocksCreateRequestStyleSurfaceGradient) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *BlocksCreateRequestStyleSurfaceGradient) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *BlocksCreateRequestStyleSurfaceGradient) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *BlocksCreateRequestStyleSurfaceGradient) HasType() bool`

HasType returns a boolean if a field has been set.

### GetAngle

`func (o *BlocksCreateRequestStyleSurfaceGradient) GetAngle() int32`

GetAngle returns the Angle field if non-nil, zero value otherwise.

### GetAngleOk

`func (o *BlocksCreateRequestStyleSurfaceGradient) GetAngleOk() (*int32, bool)`

GetAngleOk returns a tuple with the Angle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAngle

`func (o *BlocksCreateRequestStyleSurfaceGradient) SetAngle(v int32)`

SetAngle sets Angle field to given value.

### HasAngle

`func (o *BlocksCreateRequestStyleSurfaceGradient) HasAngle() bool`

HasAngle returns a boolean if a field has been set.

### GetStops

`func (o *BlocksCreateRequestStyleSurfaceGradient) GetStops() []BlocksCreateRequestStyleSurfaceGradientStopsInner`

GetStops returns the Stops field if non-nil, zero value otherwise.

### GetStopsOk

`func (o *BlocksCreateRequestStyleSurfaceGradient) GetStopsOk() (*[]BlocksCreateRequestStyleSurfaceGradientStopsInner, bool)`

GetStopsOk returns a tuple with the Stops field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStops

`func (o *BlocksCreateRequestStyleSurfaceGradient) SetStops(v []BlocksCreateRequestStyleSurfaceGradientStopsInner)`

SetStops sets Stops field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


