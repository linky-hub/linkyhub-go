# BlocksUpdateRequestStyle

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TextColor** | Pointer to **string** |  | [optional] 
**BackgroundColor** | Pointer to **string** | Fills the block wrapper. | [optional] 
**ButtonColor** | Pointer to **string** | Overrides the theme button colour inside this block. | [optional] 
**AccentColor** | Pointer to **string** |  | [optional] 
**BorderColor** | Pointer to **string** |  | [optional] 
**Radius** | Pointer to **int32** | Corner radius in px, for the wrapper and the buttons in it. | [optional] 
**Padding** | Pointer to **int32** | Inner padding in px. | [optional] 
**FontFamily** | Pointer to **string** |  | [optional] 
**Align** | Pointer to **string** | Content alignment; overrides the theme default (components.spacing.align). | [optional] 
**Animation** | Pointer to **string** |  | [optional] 
**Device** | Pointer to **string** | Show the block only on this device (CSS, breakpoint 768px). Absent &#x3D; both. | [optional] 
**Responsive** | Pointer to [**BlocksCreateRequestStyleResponsive**](BlocksCreateRequestStyleResponsive.md) |  | [optional] 

## Methods

### NewBlocksUpdateRequestStyle

`func NewBlocksUpdateRequestStyle() *BlocksUpdateRequestStyle`

NewBlocksUpdateRequestStyle instantiates a new BlocksUpdateRequestStyle object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksUpdateRequestStyleWithDefaults

`func NewBlocksUpdateRequestStyleWithDefaults() *BlocksUpdateRequestStyle`

NewBlocksUpdateRequestStyleWithDefaults instantiates a new BlocksUpdateRequestStyle object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTextColor

`func (o *BlocksUpdateRequestStyle) GetTextColor() string`

GetTextColor returns the TextColor field if non-nil, zero value otherwise.

### GetTextColorOk

`func (o *BlocksUpdateRequestStyle) GetTextColorOk() (*string, bool)`

GetTextColorOk returns a tuple with the TextColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTextColor

`func (o *BlocksUpdateRequestStyle) SetTextColor(v string)`

SetTextColor sets TextColor field to given value.

### HasTextColor

`func (o *BlocksUpdateRequestStyle) HasTextColor() bool`

HasTextColor returns a boolean if a field has been set.

### GetBackgroundColor

`func (o *BlocksUpdateRequestStyle) GetBackgroundColor() string`

GetBackgroundColor returns the BackgroundColor field if non-nil, zero value otherwise.

### GetBackgroundColorOk

`func (o *BlocksUpdateRequestStyle) GetBackgroundColorOk() (*string, bool)`

GetBackgroundColorOk returns a tuple with the BackgroundColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundColor

`func (o *BlocksUpdateRequestStyle) SetBackgroundColor(v string)`

SetBackgroundColor sets BackgroundColor field to given value.

### HasBackgroundColor

`func (o *BlocksUpdateRequestStyle) HasBackgroundColor() bool`

HasBackgroundColor returns a boolean if a field has been set.

### GetButtonColor

`func (o *BlocksUpdateRequestStyle) GetButtonColor() string`

GetButtonColor returns the ButtonColor field if non-nil, zero value otherwise.

### GetButtonColorOk

`func (o *BlocksUpdateRequestStyle) GetButtonColorOk() (*string, bool)`

GetButtonColorOk returns a tuple with the ButtonColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetButtonColor

`func (o *BlocksUpdateRequestStyle) SetButtonColor(v string)`

SetButtonColor sets ButtonColor field to given value.

### HasButtonColor

`func (o *BlocksUpdateRequestStyle) HasButtonColor() bool`

HasButtonColor returns a boolean if a field has been set.

### GetAccentColor

`func (o *BlocksUpdateRequestStyle) GetAccentColor() string`

GetAccentColor returns the AccentColor field if non-nil, zero value otherwise.

### GetAccentColorOk

`func (o *BlocksUpdateRequestStyle) GetAccentColorOk() (*string, bool)`

GetAccentColorOk returns a tuple with the AccentColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccentColor

`func (o *BlocksUpdateRequestStyle) SetAccentColor(v string)`

SetAccentColor sets AccentColor field to given value.

### HasAccentColor

`func (o *BlocksUpdateRequestStyle) HasAccentColor() bool`

HasAccentColor returns a boolean if a field has been set.

### GetBorderColor

`func (o *BlocksUpdateRequestStyle) GetBorderColor() string`

GetBorderColor returns the BorderColor field if non-nil, zero value otherwise.

### GetBorderColorOk

`func (o *BlocksUpdateRequestStyle) GetBorderColorOk() (*string, bool)`

GetBorderColorOk returns a tuple with the BorderColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBorderColor

`func (o *BlocksUpdateRequestStyle) SetBorderColor(v string)`

SetBorderColor sets BorderColor field to given value.

### HasBorderColor

`func (o *BlocksUpdateRequestStyle) HasBorderColor() bool`

HasBorderColor returns a boolean if a field has been set.

### GetRadius

`func (o *BlocksUpdateRequestStyle) GetRadius() int32`

GetRadius returns the Radius field if non-nil, zero value otherwise.

### GetRadiusOk

`func (o *BlocksUpdateRequestStyle) GetRadiusOk() (*int32, bool)`

GetRadiusOk returns a tuple with the Radius field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRadius

`func (o *BlocksUpdateRequestStyle) SetRadius(v int32)`

SetRadius sets Radius field to given value.

### HasRadius

`func (o *BlocksUpdateRequestStyle) HasRadius() bool`

HasRadius returns a boolean if a field has been set.

### GetPadding

`func (o *BlocksUpdateRequestStyle) GetPadding() int32`

GetPadding returns the Padding field if non-nil, zero value otherwise.

### GetPaddingOk

`func (o *BlocksUpdateRequestStyle) GetPaddingOk() (*int32, bool)`

GetPaddingOk returns a tuple with the Padding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPadding

`func (o *BlocksUpdateRequestStyle) SetPadding(v int32)`

SetPadding sets Padding field to given value.

### HasPadding

`func (o *BlocksUpdateRequestStyle) HasPadding() bool`

HasPadding returns a boolean if a field has been set.

### GetFontFamily

`func (o *BlocksUpdateRequestStyle) GetFontFamily() string`

GetFontFamily returns the FontFamily field if non-nil, zero value otherwise.

### GetFontFamilyOk

`func (o *BlocksUpdateRequestStyle) GetFontFamilyOk() (*string, bool)`

GetFontFamilyOk returns a tuple with the FontFamily field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFontFamily

`func (o *BlocksUpdateRequestStyle) SetFontFamily(v string)`

SetFontFamily sets FontFamily field to given value.

### HasFontFamily

`func (o *BlocksUpdateRequestStyle) HasFontFamily() bool`

HasFontFamily returns a boolean if a field has been set.

### GetAlign

`func (o *BlocksUpdateRequestStyle) GetAlign() string`

GetAlign returns the Align field if non-nil, zero value otherwise.

### GetAlignOk

`func (o *BlocksUpdateRequestStyle) GetAlignOk() (*string, bool)`

GetAlignOk returns a tuple with the Align field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlign

`func (o *BlocksUpdateRequestStyle) SetAlign(v string)`

SetAlign sets Align field to given value.

### HasAlign

`func (o *BlocksUpdateRequestStyle) HasAlign() bool`

HasAlign returns a boolean if a field has been set.

### GetAnimation

`func (o *BlocksUpdateRequestStyle) GetAnimation() string`

GetAnimation returns the Animation field if non-nil, zero value otherwise.

### GetAnimationOk

`func (o *BlocksUpdateRequestStyle) GetAnimationOk() (*string, bool)`

GetAnimationOk returns a tuple with the Animation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnimation

`func (o *BlocksUpdateRequestStyle) SetAnimation(v string)`

SetAnimation sets Animation field to given value.

### HasAnimation

`func (o *BlocksUpdateRequestStyle) HasAnimation() bool`

HasAnimation returns a boolean if a field has been set.

### GetDevice

`func (o *BlocksUpdateRequestStyle) GetDevice() string`

GetDevice returns the Device field if non-nil, zero value otherwise.

### GetDeviceOk

`func (o *BlocksUpdateRequestStyle) GetDeviceOk() (*string, bool)`

GetDeviceOk returns a tuple with the Device field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevice

`func (o *BlocksUpdateRequestStyle) SetDevice(v string)`

SetDevice sets Device field to given value.

### HasDevice

`func (o *BlocksUpdateRequestStyle) HasDevice() bool`

HasDevice returns a boolean if a field has been set.

### GetResponsive

`func (o *BlocksUpdateRequestStyle) GetResponsive() BlocksCreateRequestStyleResponsive`

GetResponsive returns the Responsive field if non-nil, zero value otherwise.

### GetResponsiveOk

`func (o *BlocksUpdateRequestStyle) GetResponsiveOk() (*BlocksCreateRequestStyleResponsive, bool)`

GetResponsiveOk returns a tuple with the Responsive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponsive

`func (o *BlocksUpdateRequestStyle) SetResponsive(v BlocksCreateRequestStyleResponsive)`

SetResponsive sets Responsive field to given value.

### HasResponsive

`func (o *BlocksUpdateRequestStyle) HasResponsive() bool`

HasResponsive returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


