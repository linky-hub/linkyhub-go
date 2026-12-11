# BlocksCreateRequestStyle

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

### NewBlocksCreateRequestStyle

`func NewBlocksCreateRequestStyle() *BlocksCreateRequestStyle`

NewBlocksCreateRequestStyle instantiates a new BlocksCreateRequestStyle object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksCreateRequestStyleWithDefaults

`func NewBlocksCreateRequestStyleWithDefaults() *BlocksCreateRequestStyle`

NewBlocksCreateRequestStyleWithDefaults instantiates a new BlocksCreateRequestStyle object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTextColor

`func (o *BlocksCreateRequestStyle) GetTextColor() string`

GetTextColor returns the TextColor field if non-nil, zero value otherwise.

### GetTextColorOk

`func (o *BlocksCreateRequestStyle) GetTextColorOk() (*string, bool)`

GetTextColorOk returns a tuple with the TextColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTextColor

`func (o *BlocksCreateRequestStyle) SetTextColor(v string)`

SetTextColor sets TextColor field to given value.

### HasTextColor

`func (o *BlocksCreateRequestStyle) HasTextColor() bool`

HasTextColor returns a boolean if a field has been set.

### GetBackgroundColor

`func (o *BlocksCreateRequestStyle) GetBackgroundColor() string`

GetBackgroundColor returns the BackgroundColor field if non-nil, zero value otherwise.

### GetBackgroundColorOk

`func (o *BlocksCreateRequestStyle) GetBackgroundColorOk() (*string, bool)`

GetBackgroundColorOk returns a tuple with the BackgroundColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundColor

`func (o *BlocksCreateRequestStyle) SetBackgroundColor(v string)`

SetBackgroundColor sets BackgroundColor field to given value.

### HasBackgroundColor

`func (o *BlocksCreateRequestStyle) HasBackgroundColor() bool`

HasBackgroundColor returns a boolean if a field has been set.

### GetButtonColor

`func (o *BlocksCreateRequestStyle) GetButtonColor() string`

GetButtonColor returns the ButtonColor field if non-nil, zero value otherwise.

### GetButtonColorOk

`func (o *BlocksCreateRequestStyle) GetButtonColorOk() (*string, bool)`

GetButtonColorOk returns a tuple with the ButtonColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetButtonColor

`func (o *BlocksCreateRequestStyle) SetButtonColor(v string)`

SetButtonColor sets ButtonColor field to given value.

### HasButtonColor

`func (o *BlocksCreateRequestStyle) HasButtonColor() bool`

HasButtonColor returns a boolean if a field has been set.

### GetAccentColor

`func (o *BlocksCreateRequestStyle) GetAccentColor() string`

GetAccentColor returns the AccentColor field if non-nil, zero value otherwise.

### GetAccentColorOk

`func (o *BlocksCreateRequestStyle) GetAccentColorOk() (*string, bool)`

GetAccentColorOk returns a tuple with the AccentColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccentColor

`func (o *BlocksCreateRequestStyle) SetAccentColor(v string)`

SetAccentColor sets AccentColor field to given value.

### HasAccentColor

`func (o *BlocksCreateRequestStyle) HasAccentColor() bool`

HasAccentColor returns a boolean if a field has been set.

### GetBorderColor

`func (o *BlocksCreateRequestStyle) GetBorderColor() string`

GetBorderColor returns the BorderColor field if non-nil, zero value otherwise.

### GetBorderColorOk

`func (o *BlocksCreateRequestStyle) GetBorderColorOk() (*string, bool)`

GetBorderColorOk returns a tuple with the BorderColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBorderColor

`func (o *BlocksCreateRequestStyle) SetBorderColor(v string)`

SetBorderColor sets BorderColor field to given value.

### HasBorderColor

`func (o *BlocksCreateRequestStyle) HasBorderColor() bool`

HasBorderColor returns a boolean if a field has been set.

### GetRadius

`func (o *BlocksCreateRequestStyle) GetRadius() int32`

GetRadius returns the Radius field if non-nil, zero value otherwise.

### GetRadiusOk

`func (o *BlocksCreateRequestStyle) GetRadiusOk() (*int32, bool)`

GetRadiusOk returns a tuple with the Radius field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRadius

`func (o *BlocksCreateRequestStyle) SetRadius(v int32)`

SetRadius sets Radius field to given value.

### HasRadius

`func (o *BlocksCreateRequestStyle) HasRadius() bool`

HasRadius returns a boolean if a field has been set.

### GetPadding

`func (o *BlocksCreateRequestStyle) GetPadding() int32`

GetPadding returns the Padding field if non-nil, zero value otherwise.

### GetPaddingOk

`func (o *BlocksCreateRequestStyle) GetPaddingOk() (*int32, bool)`

GetPaddingOk returns a tuple with the Padding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPadding

`func (o *BlocksCreateRequestStyle) SetPadding(v int32)`

SetPadding sets Padding field to given value.

### HasPadding

`func (o *BlocksCreateRequestStyle) HasPadding() bool`

HasPadding returns a boolean if a field has been set.

### GetFontFamily

`func (o *BlocksCreateRequestStyle) GetFontFamily() string`

GetFontFamily returns the FontFamily field if non-nil, zero value otherwise.

### GetFontFamilyOk

`func (o *BlocksCreateRequestStyle) GetFontFamilyOk() (*string, bool)`

GetFontFamilyOk returns a tuple with the FontFamily field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFontFamily

`func (o *BlocksCreateRequestStyle) SetFontFamily(v string)`

SetFontFamily sets FontFamily field to given value.

### HasFontFamily

`func (o *BlocksCreateRequestStyle) HasFontFamily() bool`

HasFontFamily returns a boolean if a field has been set.

### GetAlign

`func (o *BlocksCreateRequestStyle) GetAlign() string`

GetAlign returns the Align field if non-nil, zero value otherwise.

### GetAlignOk

`func (o *BlocksCreateRequestStyle) GetAlignOk() (*string, bool)`

GetAlignOk returns a tuple with the Align field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlign

`func (o *BlocksCreateRequestStyle) SetAlign(v string)`

SetAlign sets Align field to given value.

### HasAlign

`func (o *BlocksCreateRequestStyle) HasAlign() bool`

HasAlign returns a boolean if a field has been set.

### GetAnimation

`func (o *BlocksCreateRequestStyle) GetAnimation() string`

GetAnimation returns the Animation field if non-nil, zero value otherwise.

### GetAnimationOk

`func (o *BlocksCreateRequestStyle) GetAnimationOk() (*string, bool)`

GetAnimationOk returns a tuple with the Animation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnimation

`func (o *BlocksCreateRequestStyle) SetAnimation(v string)`

SetAnimation sets Animation field to given value.

### HasAnimation

`func (o *BlocksCreateRequestStyle) HasAnimation() bool`

HasAnimation returns a boolean if a field has been set.

### GetDevice

`func (o *BlocksCreateRequestStyle) GetDevice() string`

GetDevice returns the Device field if non-nil, zero value otherwise.

### GetDeviceOk

`func (o *BlocksCreateRequestStyle) GetDeviceOk() (*string, bool)`

GetDeviceOk returns a tuple with the Device field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevice

`func (o *BlocksCreateRequestStyle) SetDevice(v string)`

SetDevice sets Device field to given value.

### HasDevice

`func (o *BlocksCreateRequestStyle) HasDevice() bool`

HasDevice returns a boolean if a field has been set.

### GetResponsive

`func (o *BlocksCreateRequestStyle) GetResponsive() BlocksCreateRequestStyleResponsive`

GetResponsive returns the Responsive field if non-nil, zero value otherwise.

### GetResponsiveOk

`func (o *BlocksCreateRequestStyle) GetResponsiveOk() (*BlocksCreateRequestStyleResponsive, bool)`

GetResponsiveOk returns a tuple with the Responsive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponsive

`func (o *BlocksCreateRequestStyle) SetResponsive(v BlocksCreateRequestStyleResponsive)`

SetResponsive sets Responsive field to given value.

### HasResponsive

`func (o *BlocksCreateRequestStyle) HasResponsive() bool`

HasResponsive returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


