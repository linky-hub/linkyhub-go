# BlocksUpdateRequestStyleSurface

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
**Border** | Pointer to [**BlocksUpdateRequestStyleSurfaceBorder**](BlocksUpdateRequestStyleSurfaceBorder.md) |  | [optional] 
**Shadow** | Pointer to [**BlocksCreateRequestStyleSurfaceShadow**](BlocksCreateRequestStyleSurfaceShadow.md) |  | [optional] 
**Padding** | Pointer to **string** | Density. | [optional] 
**Radius** | Pointer to **int32** | Corner radius in px (sets the card shape token). | [optional] 
**Text** | Pointer to **NullableString** | Use a colour like #4f46e5, #4f46e580 (with transparency), rgb(79 70 229 / 50%), hsl(243 75% 59%), oklch(0.51 0.23 277) or a name like white. | [optional] 
**Hover** | Pointer to **string** |  | [optional] 
**HoverMs** | Pointer to **int32** | Hover transition in ms (off under reduced motion). | [optional] 
**Accent** | Pointer to **string** | Accent for this surface: icon tile, accent borders, glow. | [optional] 

## Methods

### NewBlocksUpdateRequestStyleSurface

`func NewBlocksUpdateRequestStyleSurface() *BlocksUpdateRequestStyleSurface`

NewBlocksUpdateRequestStyleSurface instantiates a new BlocksUpdateRequestStyleSurface object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksUpdateRequestStyleSurfaceWithDefaults

`func NewBlocksUpdateRequestStyleSurfaceWithDefaults() *BlocksUpdateRequestStyleSurface`

NewBlocksUpdateRequestStyleSurfaceWithDefaults instantiates a new BlocksUpdateRequestStyleSurface object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPreset

`func (o *BlocksUpdateRequestStyleSurface) GetPreset() string`

GetPreset returns the Preset field if non-nil, zero value otherwise.

### GetPresetOk

`func (o *BlocksUpdateRequestStyleSurface) GetPresetOk() (*string, bool)`

GetPresetOk returns a tuple with the Preset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreset

`func (o *BlocksUpdateRequestStyleSurface) SetPreset(v string)`

SetPreset sets Preset field to given value.

### HasPreset

`func (o *BlocksUpdateRequestStyleSurface) HasPreset() bool`

HasPreset returns a boolean if a field has been set.

### GetFill

`func (o *BlocksUpdateRequestStyleSurface) GetFill() string`

GetFill returns the Fill field if non-nil, zero value otherwise.

### GetFillOk

`func (o *BlocksUpdateRequestStyleSurface) GetFillOk() (*string, bool)`

GetFillOk returns a tuple with the Fill field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFill

`func (o *BlocksUpdateRequestStyleSurface) SetFill(v string)`

SetFill sets Fill field to given value.

### HasFill

`func (o *BlocksUpdateRequestStyleSurface) HasFill() bool`

HasFill returns a boolean if a field has been set.

### GetColor

`func (o *BlocksUpdateRequestStyleSurface) GetColor() string`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *BlocksUpdateRequestStyleSurface) GetColorOk() (*string, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *BlocksUpdateRequestStyleSurface) SetColor(v string)`

SetColor sets Color field to given value.

### HasColor

`func (o *BlocksUpdateRequestStyleSurface) HasColor() bool`

HasColor returns a boolean if a field has been set.

### GetGradient

`func (o *BlocksUpdateRequestStyleSurface) GetGradient() BlocksCreateRequestStyleSurfaceGradient`

GetGradient returns the Gradient field if non-nil, zero value otherwise.

### GetGradientOk

`func (o *BlocksUpdateRequestStyleSurface) GetGradientOk() (*BlocksCreateRequestStyleSurfaceGradient, bool)`

GetGradientOk returns a tuple with the Gradient field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGradient

`func (o *BlocksUpdateRequestStyleSurface) SetGradient(v BlocksCreateRequestStyleSurfaceGradient)`

SetGradient sets Gradient field to given value.

### HasGradient

`func (o *BlocksUpdateRequestStyleSurface) HasGradient() bool`

HasGradient returns a boolean if a field has been set.

### GetImage

`func (o *BlocksUpdateRequestStyleSurface) GetImage() BlocksCreateRequestStyleSurfaceImage`

GetImage returns the Image field if non-nil, zero value otherwise.

### GetImageOk

`func (o *BlocksUpdateRequestStyleSurface) GetImageOk() (*BlocksCreateRequestStyleSurfaceImage, bool)`

GetImageOk returns a tuple with the Image field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImage

`func (o *BlocksUpdateRequestStyleSurface) SetImage(v BlocksCreateRequestStyleSurfaceImage)`

SetImage sets Image field to given value.

### HasImage

`func (o *BlocksUpdateRequestStyleSurface) HasImage() bool`

HasImage returns a boolean if a field has been set.

### GetGlass

`func (o *BlocksUpdateRequestStyleSurface) GetGlass() BlocksCreateRequestStyleSurfaceGlass`

GetGlass returns the Glass field if non-nil, zero value otherwise.

### GetGlassOk

`func (o *BlocksUpdateRequestStyleSurface) GetGlassOk() (*BlocksCreateRequestStyleSurfaceGlass, bool)`

GetGlassOk returns a tuple with the Glass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlass

`func (o *BlocksUpdateRequestStyleSurface) SetGlass(v BlocksCreateRequestStyleSurfaceGlass)`

SetGlass sets Glass field to given value.

### HasGlass

`func (o *BlocksUpdateRequestStyleSurface) HasGlass() bool`

HasGlass returns a boolean if a field has been set.

### GetTint

`func (o *BlocksUpdateRequestStyleSurface) GetTint() BlocksCreateRequestStyleSurfaceTint`

GetTint returns the Tint field if non-nil, zero value otherwise.

### GetTintOk

`func (o *BlocksUpdateRequestStyleSurface) GetTintOk() (*BlocksCreateRequestStyleSurfaceTint, bool)`

GetTintOk returns a tuple with the Tint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTint

`func (o *BlocksUpdateRequestStyleSurface) SetTint(v BlocksCreateRequestStyleSurfaceTint)`

SetTint sets Tint field to given value.

### HasTint

`func (o *BlocksUpdateRequestStyleSurface) HasTint() bool`

HasTint returns a boolean if a field has been set.

### GetBorder

`func (o *BlocksUpdateRequestStyleSurface) GetBorder() BlocksUpdateRequestStyleSurfaceBorder`

GetBorder returns the Border field if non-nil, zero value otherwise.

### GetBorderOk

`func (o *BlocksUpdateRequestStyleSurface) GetBorderOk() (*BlocksUpdateRequestStyleSurfaceBorder, bool)`

GetBorderOk returns a tuple with the Border field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBorder

`func (o *BlocksUpdateRequestStyleSurface) SetBorder(v BlocksUpdateRequestStyleSurfaceBorder)`

SetBorder sets Border field to given value.

### HasBorder

`func (o *BlocksUpdateRequestStyleSurface) HasBorder() bool`

HasBorder returns a boolean if a field has been set.

### GetShadow

`func (o *BlocksUpdateRequestStyleSurface) GetShadow() BlocksCreateRequestStyleSurfaceShadow`

GetShadow returns the Shadow field if non-nil, zero value otherwise.

### GetShadowOk

`func (o *BlocksUpdateRequestStyleSurface) GetShadowOk() (*BlocksCreateRequestStyleSurfaceShadow, bool)`

GetShadowOk returns a tuple with the Shadow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShadow

`func (o *BlocksUpdateRequestStyleSurface) SetShadow(v BlocksCreateRequestStyleSurfaceShadow)`

SetShadow sets Shadow field to given value.

### HasShadow

`func (o *BlocksUpdateRequestStyleSurface) HasShadow() bool`

HasShadow returns a boolean if a field has been set.

### GetPadding

`func (o *BlocksUpdateRequestStyleSurface) GetPadding() string`

GetPadding returns the Padding field if non-nil, zero value otherwise.

### GetPaddingOk

`func (o *BlocksUpdateRequestStyleSurface) GetPaddingOk() (*string, bool)`

GetPaddingOk returns a tuple with the Padding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPadding

`func (o *BlocksUpdateRequestStyleSurface) SetPadding(v string)`

SetPadding sets Padding field to given value.

### HasPadding

`func (o *BlocksUpdateRequestStyleSurface) HasPadding() bool`

HasPadding returns a boolean if a field has been set.

### GetRadius

`func (o *BlocksUpdateRequestStyleSurface) GetRadius() int32`

GetRadius returns the Radius field if non-nil, zero value otherwise.

### GetRadiusOk

`func (o *BlocksUpdateRequestStyleSurface) GetRadiusOk() (*int32, bool)`

GetRadiusOk returns a tuple with the Radius field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRadius

`func (o *BlocksUpdateRequestStyleSurface) SetRadius(v int32)`

SetRadius sets Radius field to given value.

### HasRadius

`func (o *BlocksUpdateRequestStyleSurface) HasRadius() bool`

HasRadius returns a boolean if a field has been set.

### GetText

`func (o *BlocksUpdateRequestStyleSurface) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *BlocksUpdateRequestStyleSurface) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *BlocksUpdateRequestStyleSurface) SetText(v string)`

SetText sets Text field to given value.

### HasText

`func (o *BlocksUpdateRequestStyleSurface) HasText() bool`

HasText returns a boolean if a field has been set.

### SetTextNil

`func (o *BlocksUpdateRequestStyleSurface) SetTextNil(b bool)`

 SetTextNil sets the value for Text to be an explicit nil

### UnsetText
`func (o *BlocksUpdateRequestStyleSurface) UnsetText()`

UnsetText ensures that no value is present for Text, not even an explicit nil
### GetHover

`func (o *BlocksUpdateRequestStyleSurface) GetHover() string`

GetHover returns the Hover field if non-nil, zero value otherwise.

### GetHoverOk

`func (o *BlocksUpdateRequestStyleSurface) GetHoverOk() (*string, bool)`

GetHoverOk returns a tuple with the Hover field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHover

`func (o *BlocksUpdateRequestStyleSurface) SetHover(v string)`

SetHover sets Hover field to given value.

### HasHover

`func (o *BlocksUpdateRequestStyleSurface) HasHover() bool`

HasHover returns a boolean if a field has been set.

### GetHoverMs

`func (o *BlocksUpdateRequestStyleSurface) GetHoverMs() int32`

GetHoverMs returns the HoverMs field if non-nil, zero value otherwise.

### GetHoverMsOk

`func (o *BlocksUpdateRequestStyleSurface) GetHoverMsOk() (*int32, bool)`

GetHoverMsOk returns a tuple with the HoverMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHoverMs

`func (o *BlocksUpdateRequestStyleSurface) SetHoverMs(v int32)`

SetHoverMs sets HoverMs field to given value.

### HasHoverMs

`func (o *BlocksUpdateRequestStyleSurface) HasHoverMs() bool`

HasHoverMs returns a boolean if a field has been set.

### GetAccent

`func (o *BlocksUpdateRequestStyleSurface) GetAccent() string`

GetAccent returns the Accent field if non-nil, zero value otherwise.

### GetAccentOk

`func (o *BlocksUpdateRequestStyleSurface) GetAccentOk() (*string, bool)`

GetAccentOk returns a tuple with the Accent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccent

`func (o *BlocksUpdateRequestStyleSurface) SetAccent(v string)`

SetAccent sets Accent field to given value.

### HasAccent

`func (o *BlocksUpdateRequestStyleSurface) HasAccent() bool`

HasAccent returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


