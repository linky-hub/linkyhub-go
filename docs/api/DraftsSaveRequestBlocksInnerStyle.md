# DraftsSaveRequestBlocksInnerStyle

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

### NewDraftsSaveRequestBlocksInnerStyle

`func NewDraftsSaveRequestBlocksInnerStyle() *DraftsSaveRequestBlocksInnerStyle`

NewDraftsSaveRequestBlocksInnerStyle instantiates a new DraftsSaveRequestBlocksInnerStyle object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDraftsSaveRequestBlocksInnerStyleWithDefaults

`func NewDraftsSaveRequestBlocksInnerStyleWithDefaults() *DraftsSaveRequestBlocksInnerStyle`

NewDraftsSaveRequestBlocksInnerStyleWithDefaults instantiates a new DraftsSaveRequestBlocksInnerStyle object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTextColor

`func (o *DraftsSaveRequestBlocksInnerStyle) GetTextColor() string`

GetTextColor returns the TextColor field if non-nil, zero value otherwise.

### GetTextColorOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetTextColorOk() (*string, bool)`

GetTextColorOk returns a tuple with the TextColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTextColor

`func (o *DraftsSaveRequestBlocksInnerStyle) SetTextColor(v string)`

SetTextColor sets TextColor field to given value.

### HasTextColor

`func (o *DraftsSaveRequestBlocksInnerStyle) HasTextColor() bool`

HasTextColor returns a boolean if a field has been set.

### GetBackgroundColor

`func (o *DraftsSaveRequestBlocksInnerStyle) GetBackgroundColor() string`

GetBackgroundColor returns the BackgroundColor field if non-nil, zero value otherwise.

### GetBackgroundColorOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetBackgroundColorOk() (*string, bool)`

GetBackgroundColorOk returns a tuple with the BackgroundColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundColor

`func (o *DraftsSaveRequestBlocksInnerStyle) SetBackgroundColor(v string)`

SetBackgroundColor sets BackgroundColor field to given value.

### HasBackgroundColor

`func (o *DraftsSaveRequestBlocksInnerStyle) HasBackgroundColor() bool`

HasBackgroundColor returns a boolean if a field has been set.

### GetButtonColor

`func (o *DraftsSaveRequestBlocksInnerStyle) GetButtonColor() string`

GetButtonColor returns the ButtonColor field if non-nil, zero value otherwise.

### GetButtonColorOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetButtonColorOk() (*string, bool)`

GetButtonColorOk returns a tuple with the ButtonColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetButtonColor

`func (o *DraftsSaveRequestBlocksInnerStyle) SetButtonColor(v string)`

SetButtonColor sets ButtonColor field to given value.

### HasButtonColor

`func (o *DraftsSaveRequestBlocksInnerStyle) HasButtonColor() bool`

HasButtonColor returns a boolean if a field has been set.

### GetAccentColor

`func (o *DraftsSaveRequestBlocksInnerStyle) GetAccentColor() string`

GetAccentColor returns the AccentColor field if non-nil, zero value otherwise.

### GetAccentColorOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetAccentColorOk() (*string, bool)`

GetAccentColorOk returns a tuple with the AccentColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccentColor

`func (o *DraftsSaveRequestBlocksInnerStyle) SetAccentColor(v string)`

SetAccentColor sets AccentColor field to given value.

### HasAccentColor

`func (o *DraftsSaveRequestBlocksInnerStyle) HasAccentColor() bool`

HasAccentColor returns a boolean if a field has been set.

### GetBorderColor

`func (o *DraftsSaveRequestBlocksInnerStyle) GetBorderColor() string`

GetBorderColor returns the BorderColor field if non-nil, zero value otherwise.

### GetBorderColorOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetBorderColorOk() (*string, bool)`

GetBorderColorOk returns a tuple with the BorderColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBorderColor

`func (o *DraftsSaveRequestBlocksInnerStyle) SetBorderColor(v string)`

SetBorderColor sets BorderColor field to given value.

### HasBorderColor

`func (o *DraftsSaveRequestBlocksInnerStyle) HasBorderColor() bool`

HasBorderColor returns a boolean if a field has been set.

### GetRadius

`func (o *DraftsSaveRequestBlocksInnerStyle) GetRadius() int32`

GetRadius returns the Radius field if non-nil, zero value otherwise.

### GetRadiusOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetRadiusOk() (*int32, bool)`

GetRadiusOk returns a tuple with the Radius field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRadius

`func (o *DraftsSaveRequestBlocksInnerStyle) SetRadius(v int32)`

SetRadius sets Radius field to given value.

### HasRadius

`func (o *DraftsSaveRequestBlocksInnerStyle) HasRadius() bool`

HasRadius returns a boolean if a field has been set.

### GetPadding

`func (o *DraftsSaveRequestBlocksInnerStyle) GetPadding() int32`

GetPadding returns the Padding field if non-nil, zero value otherwise.

### GetPaddingOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetPaddingOk() (*int32, bool)`

GetPaddingOk returns a tuple with the Padding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPadding

`func (o *DraftsSaveRequestBlocksInnerStyle) SetPadding(v int32)`

SetPadding sets Padding field to given value.

### HasPadding

`func (o *DraftsSaveRequestBlocksInnerStyle) HasPadding() bool`

HasPadding returns a boolean if a field has been set.

### GetFontFamily

`func (o *DraftsSaveRequestBlocksInnerStyle) GetFontFamily() string`

GetFontFamily returns the FontFamily field if non-nil, zero value otherwise.

### GetFontFamilyOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetFontFamilyOk() (*string, bool)`

GetFontFamilyOk returns a tuple with the FontFamily field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFontFamily

`func (o *DraftsSaveRequestBlocksInnerStyle) SetFontFamily(v string)`

SetFontFamily sets FontFamily field to given value.

### HasFontFamily

`func (o *DraftsSaveRequestBlocksInnerStyle) HasFontFamily() bool`

HasFontFamily returns a boolean if a field has been set.

### GetAlign

`func (o *DraftsSaveRequestBlocksInnerStyle) GetAlign() string`

GetAlign returns the Align field if non-nil, zero value otherwise.

### GetAlignOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetAlignOk() (*string, bool)`

GetAlignOk returns a tuple with the Align field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlign

`func (o *DraftsSaveRequestBlocksInnerStyle) SetAlign(v string)`

SetAlign sets Align field to given value.

### HasAlign

`func (o *DraftsSaveRequestBlocksInnerStyle) HasAlign() bool`

HasAlign returns a boolean if a field has been set.

### GetAnimation

`func (o *DraftsSaveRequestBlocksInnerStyle) GetAnimation() string`

GetAnimation returns the Animation field if non-nil, zero value otherwise.

### GetAnimationOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetAnimationOk() (*string, bool)`

GetAnimationOk returns a tuple with the Animation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnimation

`func (o *DraftsSaveRequestBlocksInnerStyle) SetAnimation(v string)`

SetAnimation sets Animation field to given value.

### HasAnimation

`func (o *DraftsSaveRequestBlocksInnerStyle) HasAnimation() bool`

HasAnimation returns a boolean if a field has been set.

### GetDevice

`func (o *DraftsSaveRequestBlocksInnerStyle) GetDevice() string`

GetDevice returns the Device field if non-nil, zero value otherwise.

### GetDeviceOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetDeviceOk() (*string, bool)`

GetDeviceOk returns a tuple with the Device field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevice

`func (o *DraftsSaveRequestBlocksInnerStyle) SetDevice(v string)`

SetDevice sets Device field to given value.

### HasDevice

`func (o *DraftsSaveRequestBlocksInnerStyle) HasDevice() bool`

HasDevice returns a boolean if a field has been set.

### GetResponsive

`func (o *DraftsSaveRequestBlocksInnerStyle) GetResponsive() BlocksCreateRequestStyleResponsive`

GetResponsive returns the Responsive field if non-nil, zero value otherwise.

### GetResponsiveOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetResponsiveOk() (*BlocksCreateRequestStyleResponsive, bool)`

GetResponsiveOk returns a tuple with the Responsive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponsive

`func (o *DraftsSaveRequestBlocksInnerStyle) SetResponsive(v BlocksCreateRequestStyleResponsive)`

SetResponsive sets Responsive field to given value.

### HasResponsive

`func (o *DraftsSaveRequestBlocksInnerStyle) HasResponsive() bool`

HasResponsive returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


