# BlocksCreateRequestStyleSurface

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Preset** | Pointer to **string** | Named starting point; the other keys override it. | [optional] 
**Fill** | Pointer to **string** | none | solid (color) | gradient | image | glass | tint (accent/secondary wash). | [optional] 
**Color** | Pointer to **string** | Solid fill colour. | [optional] 
**Gradient** | Pointer to [**BlocksCreateRequestStyleSurfaceGradient**](BlocksCreateRequestStyleSurfaceGradient.md) |  | [optional] 
**Image** | Pointer to [**BlocksCreateRequestStyleSurfaceImage**](BlocksCreateRequestStyleSurfaceImage.md) |  | [optional] 
**Glass** | Pointer to [**BlocksCreateRequestStyleSurfaceGlass**](BlocksCreateRequestStyleSurfaceGlass.md) |  | [optional] 
**Tint** | Pointer to [**BlocksCreateRequestStyleSurfaceTint**](BlocksCreateRequestStyleSurfaceTint.md) |  | [optional] 
**Border** | Pointer to [**BlocksCreateRequestStyleSurfaceBorder**](BlocksCreateRequestStyleSurfaceBorder.md) |  | [optional] 
**Shadow** | Pointer to [**BlocksCreateRequestStyleSurfaceShadow**](BlocksCreateRequestStyleSurfaceShadow.md) |  | [optional] 
**Padding** | Pointer to **string** | Density. | [optional] 
**Radius** | Pointer to **int32** | Corner radius in px (sets the card shape token). | [optional] 
**Text** | Pointer to **NullableString** | Use a colour like #4f46e5, #4f46e580 (with transparency), rgb(79 70 229 / 50%), hsl(243 75% 59%), oklch(0.51 0.23 277) or a name like white. | [optional] 
**Hover** | Pointer to **string** |  | [optional] 
**HoverMs** | Pointer to **int32** | Hover transition in ms (off under reduced motion). | [optional] 
**Accent** | Pointer to **string** | Accent for this surface: icon tile, accent borders, glow. | [optional] 

## Methods

### NewBlocksCreateRequestStyleSurface

`func NewBlocksCreateRequestStyleSurface() *BlocksCreateRequestStyleSurface`

NewBlocksCreateRequestStyleSurface instantiates a new BlocksCreateRequestStyleSurface object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksCreateRequestStyleSurfaceWithDefaults

`func NewBlocksCreateRequestStyleSurfaceWithDefaults() *BlocksCreateRequestStyleSurface`

NewBlocksCreateRequestStyleSurfaceWithDefaults instantiates a new BlocksCreateRequestStyleSurface object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPreset

`func (o *BlocksCreateRequestStyleSurface) GetPreset() string`

GetPreset returns the Preset field if non-nil, zero value otherwise.

### GetPresetOk

`func (o *BlocksCreateRequestStyleSurface) GetPresetOk() (*string, bool)`

GetPresetOk returns a tuple with the Preset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreset

`func (o *BlocksCreateRequestStyleSurface) SetPreset(v string)`

SetPreset sets Preset field to given value.

### HasPreset

`func (o *BlocksCreateRequestStyleSurface) HasPreset() bool`

HasPreset returns a boolean if a field has been set.

### GetFill

`func (o *BlocksCreateRequestStyleSurface) GetFill() string`

GetFill returns the Fill field if non-nil, zero value otherwise.

### GetFillOk

`func (o *BlocksCreateRequestStyleSurface) GetFillOk() (*string, bool)`

GetFillOk returns a tuple with the Fill field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFill

`func (o *BlocksCreateRequestStyleSurface) SetFill(v string)`

SetFill sets Fill field to given value.

### HasFill

`func (o *BlocksCreateRequestStyleSurface) HasFill() bool`

HasFill returns a boolean if a field has been set.

### GetColor

`func (o *BlocksCreateRequestStyleSurface) GetColor() string`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *BlocksCreateRequestStyleSurface) GetColorOk() (*string, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *BlocksCreateRequestStyleSurface) SetColor(v string)`

SetColor sets Color field to given value.

### HasColor

`func (o *BlocksCreateRequestStyleSurface) HasColor() bool`

HasColor returns a boolean if a field has been set.

### GetGradient

`func (o *BlocksCreateRequestStyleSurface) GetGradient() BlocksCreateRequestStyleSurfaceGradient`

GetGradient returns the Gradient field if non-nil, zero value otherwise.

### GetGradientOk

`func (o *BlocksCreateRequestStyleSurface) GetGradientOk() (*BlocksCreateRequestStyleSurfaceGradient, bool)`

GetGradientOk returns a tuple with the Gradient field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGradient

`func (o *BlocksCreateRequestStyleSurface) SetGradient(v BlocksCreateRequestStyleSurfaceGradient)`

SetGradient sets Gradient field to given value.

### HasGradient

`func (o *BlocksCreateRequestStyleSurface) HasGradient() bool`

HasGradient returns a boolean if a field has been set.

### GetImage

`func (o *BlocksCreateRequestStyleSurface) GetImage() BlocksCreateRequestStyleSurfaceImage`

GetImage returns the Image field if non-nil, zero value otherwise.

### GetImageOk

`func (o *BlocksCreateRequestStyleSurface) GetImageOk() (*BlocksCreateRequestStyleSurfaceImage, bool)`

GetImageOk returns a tuple with the Image field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImage

`func (o *BlocksCreateRequestStyleSurface) SetImage(v BlocksCreateRequestStyleSurfaceImage)`

SetImage sets Image field to given value.

### HasImage

`func (o *BlocksCreateRequestStyleSurface) HasImage() bool`

HasImage returns a boolean if a field has been set.

### GetGlass

`func (o *BlocksCreateRequestStyleSurface) GetGlass() BlocksCreateRequestStyleSurfaceGlass`

GetGlass returns the Glass field if non-nil, zero value otherwise.

### GetGlassOk

`func (o *BlocksCreateRequestStyleSurface) GetGlassOk() (*BlocksCreateRequestStyleSurfaceGlass, bool)`

GetGlassOk returns a tuple with the Glass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlass

`func (o *BlocksCreateRequestStyleSurface) SetGlass(v BlocksCreateRequestStyleSurfaceGlass)`

SetGlass sets Glass field to given value.

### HasGlass

`func (o *BlocksCreateRequestStyleSurface) HasGlass() bool`

HasGlass returns a boolean if a field has been set.

### GetTint

`func (o *BlocksCreateRequestStyleSurface) GetTint() BlocksCreateRequestStyleSurfaceTint`

GetTint returns the Tint field if non-nil, zero value otherwise.

### GetTintOk

`func (o *BlocksCreateRequestStyleSurface) GetTintOk() (*BlocksCreateRequestStyleSurfaceTint, bool)`

GetTintOk returns a tuple with the Tint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTint

`func (o *BlocksCreateRequestStyleSurface) SetTint(v BlocksCreateRequestStyleSurfaceTint)`

SetTint sets Tint field to given value.

### HasTint

`func (o *BlocksCreateRequestStyleSurface) HasTint() bool`

HasTint returns a boolean if a field has been set.

### GetBorder

`func (o *BlocksCreateRequestStyleSurface) GetBorder() BlocksCreateRequestStyleSurfaceBorder`

GetBorder returns the Border field if non-nil, zero value otherwise.

### GetBorderOk

`func (o *BlocksCreateRequestStyleSurface) GetBorderOk() (*BlocksCreateRequestStyleSurfaceBorder, bool)`

GetBorderOk returns a tuple with the Border field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBorder

`func (o *BlocksCreateRequestStyleSurface) SetBorder(v BlocksCreateRequestStyleSurfaceBorder)`

SetBorder sets Border field to given value.

### HasBorder

`func (o *BlocksCreateRequestStyleSurface) HasBorder() bool`

HasBorder returns a boolean if a field has been set.

### GetShadow

`func (o *BlocksCreateRequestStyleSurface) GetShadow() BlocksCreateRequestStyleSurfaceShadow`

GetShadow returns the Shadow field if non-nil, zero value otherwise.

### GetShadowOk

`func (o *BlocksCreateRequestStyleSurface) GetShadowOk() (*BlocksCreateRequestStyleSurfaceShadow, bool)`

GetShadowOk returns a tuple with the Shadow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShadow

`func (o *BlocksCreateRequestStyleSurface) SetShadow(v BlocksCreateRequestStyleSurfaceShadow)`

SetShadow sets Shadow field to given value.

### HasShadow

`func (o *BlocksCreateRequestStyleSurface) HasShadow() bool`

HasShadow returns a boolean if a field has been set.

### GetPadding

`func (o *BlocksCreateRequestStyleSurface) GetPadding() string`

GetPadding returns the Padding field if non-nil, zero value otherwise.

### GetPaddingOk

`func (o *BlocksCreateRequestStyleSurface) GetPaddingOk() (*string, bool)`

GetPaddingOk returns a tuple with the Padding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPadding

`func (o *BlocksCreateRequestStyleSurface) SetPadding(v string)`

SetPadding sets Padding field to given value.

### HasPadding

`func (o *BlocksCreateRequestStyleSurface) HasPadding() bool`

HasPadding returns a boolean if a field has been set.

### GetRadius

`func (o *BlocksCreateRequestStyleSurface) GetRadius() int32`

GetRadius returns the Radius field if non-nil, zero value otherwise.

### GetRadiusOk

`func (o *BlocksCreateRequestStyleSurface) GetRadiusOk() (*int32, bool)`

GetRadiusOk returns a tuple with the Radius field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRadius

`func (o *BlocksCreateRequestStyleSurface) SetRadius(v int32)`

SetRadius sets Radius field to given value.

### HasRadius

`func (o *BlocksCreateRequestStyleSurface) HasRadius() bool`

HasRadius returns a boolean if a field has been set.

### GetText

`func (o *BlocksCreateRequestStyleSurface) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *BlocksCreateRequestStyleSurface) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *BlocksCreateRequestStyleSurface) SetText(v string)`

SetText sets Text field to given value.

### HasText

`func (o *BlocksCreateRequestStyleSurface) HasText() bool`

HasText returns a boolean if a field has been set.

### SetTextNil

`func (o *BlocksCreateRequestStyleSurface) SetTextNil(b bool)`

 SetTextNil sets the value for Text to be an explicit nil

### UnsetText
`func (o *BlocksCreateRequestStyleSurface) UnsetText()`

UnsetText ensures that no value is present for Text, not even an explicit nil
### GetHover

`func (o *BlocksCreateRequestStyleSurface) GetHover() string`

GetHover returns the Hover field if non-nil, zero value otherwise.

### GetHoverOk

`func (o *BlocksCreateRequestStyleSurface) GetHoverOk() (*string, bool)`

GetHoverOk returns a tuple with the Hover field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHover

`func (o *BlocksCreateRequestStyleSurface) SetHover(v string)`

SetHover sets Hover field to given value.

### HasHover

`func (o *BlocksCreateRequestStyleSurface) HasHover() bool`

HasHover returns a boolean if a field has been set.

### GetHoverMs

`func (o *BlocksCreateRequestStyleSurface) GetHoverMs() int32`

GetHoverMs returns the HoverMs field if non-nil, zero value otherwise.

### GetHoverMsOk

`func (o *BlocksCreateRequestStyleSurface) GetHoverMsOk() (*int32, bool)`

GetHoverMsOk returns a tuple with the HoverMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHoverMs

`func (o *BlocksCreateRequestStyleSurface) SetHoverMs(v int32)`

SetHoverMs sets HoverMs field to given value.

### HasHoverMs

`func (o *BlocksCreateRequestStyleSurface) HasHoverMs() bool`

HasHoverMs returns a boolean if a field has been set.

### GetAccent

`func (o *BlocksCreateRequestStyleSurface) GetAccent() string`

GetAccent returns the Accent field if non-nil, zero value otherwise.

### GetAccentOk

`func (o *BlocksCreateRequestStyleSurface) GetAccentOk() (*string, bool)`

GetAccentOk returns a tuple with the Accent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccent

`func (o *BlocksCreateRequestStyleSurface) SetAccent(v string)`

SetAccent sets Accent field to given value.

### HasAccent

`func (o *BlocksCreateRequestStyleSurface) HasAccent() bool`

HasAccent returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


