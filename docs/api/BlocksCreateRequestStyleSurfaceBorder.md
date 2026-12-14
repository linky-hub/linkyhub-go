# BlocksCreateRequestStyleSurfaceBorder

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Width** | Pointer to **int32** | Default 1. | [optional] 
**Style** | Pointer to **string** | Default \&quot;solid\&quot;. | [optional] 
**Color** | Pointer to **NullableString** | Use a colour like #4f46e5, #4f46e580 (with transparency), rgb(79 70 229 / 50%), hsl(243 75% 59%), oklch(0.51 0.23 277) or a name like white. | [optional] 
**Gradient** | Pointer to **[]string** | Gradient border colours (replaces color). | [optional] 
**GradientMask** | Pointer to **bool** | Draw the gradient border as a masked ring, so a translucent fill shows what is behind the card, not the gradient. Default false. | [optional] 

## Methods

### NewBlocksCreateRequestStyleSurfaceBorder

`func NewBlocksCreateRequestStyleSurfaceBorder() *BlocksCreateRequestStyleSurfaceBorder`

NewBlocksCreateRequestStyleSurfaceBorder instantiates a new BlocksCreateRequestStyleSurfaceBorder object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksCreateRequestStyleSurfaceBorderWithDefaults

`func NewBlocksCreateRequestStyleSurfaceBorderWithDefaults() *BlocksCreateRequestStyleSurfaceBorder`

NewBlocksCreateRequestStyleSurfaceBorderWithDefaults instantiates a new BlocksCreateRequestStyleSurfaceBorder object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetWidth

`func (o *BlocksCreateRequestStyleSurfaceBorder) GetWidth() int32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *BlocksCreateRequestStyleSurfaceBorder) GetWidthOk() (*int32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *BlocksCreateRequestStyleSurfaceBorder) SetWidth(v int32)`

SetWidth sets Width field to given value.

### HasWidth

`func (o *BlocksCreateRequestStyleSurfaceBorder) HasWidth() bool`

HasWidth returns a boolean if a field has been set.

### GetStyle

`func (o *BlocksCreateRequestStyleSurfaceBorder) GetStyle() string`

GetStyle returns the Style field if non-nil, zero value otherwise.

### GetStyleOk

`func (o *BlocksCreateRequestStyleSurfaceBorder) GetStyleOk() (*string, bool)`

GetStyleOk returns a tuple with the Style field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStyle

`func (o *BlocksCreateRequestStyleSurfaceBorder) SetStyle(v string)`

SetStyle sets Style field to given value.

### HasStyle

`func (o *BlocksCreateRequestStyleSurfaceBorder) HasStyle() bool`

HasStyle returns a boolean if a field has been set.

### GetColor

`func (o *BlocksCreateRequestStyleSurfaceBorder) GetColor() string`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *BlocksCreateRequestStyleSurfaceBorder) GetColorOk() (*string, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *BlocksCreateRequestStyleSurfaceBorder) SetColor(v string)`

SetColor sets Color field to given value.

### HasColor

`func (o *BlocksCreateRequestStyleSurfaceBorder) HasColor() bool`

HasColor returns a boolean if a field has been set.

### SetColorNil

`func (o *BlocksCreateRequestStyleSurfaceBorder) SetColorNil(b bool)`

 SetColorNil sets the value for Color to be an explicit nil

### UnsetColor
`func (o *BlocksCreateRequestStyleSurfaceBorder) UnsetColor()`

UnsetColor ensures that no value is present for Color, not even an explicit nil
### GetGradient

`func (o *BlocksCreateRequestStyleSurfaceBorder) GetGradient() []*string`

GetGradient returns the Gradient field if non-nil, zero value otherwise.

### GetGradientOk

`func (o *BlocksCreateRequestStyleSurfaceBorder) GetGradientOk() (*[]*string, bool)`

GetGradientOk returns a tuple with the Gradient field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGradient

`func (o *BlocksCreateRequestStyleSurfaceBorder) SetGradient(v []*string)`

SetGradient sets Gradient field to given value.

### HasGradient

`func (o *BlocksCreateRequestStyleSurfaceBorder) HasGradient() bool`

HasGradient returns a boolean if a field has been set.

### GetGradientMask

`func (o *BlocksCreateRequestStyleSurfaceBorder) GetGradientMask() bool`

GetGradientMask returns the GradientMask field if non-nil, zero value otherwise.

### GetGradientMaskOk

`func (o *BlocksCreateRequestStyleSurfaceBorder) GetGradientMaskOk() (*bool, bool)`

GetGradientMaskOk returns a tuple with the GradientMask field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGradientMask

`func (o *BlocksCreateRequestStyleSurfaceBorder) SetGradientMask(v bool)`

SetGradientMask sets GradientMask field to given value.

### HasGradientMask

`func (o *BlocksCreateRequestStyleSurfaceBorder) HasGradientMask() bool`

HasGradientMask returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


