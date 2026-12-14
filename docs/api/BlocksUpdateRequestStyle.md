# BlocksUpdateRequestStyle

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TextColor** | Pointer to **NullableString** | Use a colour like #4f46e5, #4f46e580 (with transparency), rgb(79 70 229 / 50%), hsl(243 75% 59%), oklch(0.51 0.23 277) or a name like white. | [optional] 
**BackgroundColor** | Pointer to **string** | Fills the block wrapper. | [optional] 
**ButtonColor** | Pointer to **string** | Overrides the theme button colour inside this block. | [optional] 
**AccentColor** | Pointer to **NullableString** | Use a colour like #4f46e5, #4f46e580 (with transparency), rgb(79 70 229 / 50%), hsl(243 75% 59%), oklch(0.51 0.23 277) or a name like white. | [optional] 
**BorderColor** | Pointer to **NullableString** | Use a colour like #4f46e5, #4f46e580 (with transparency), rgb(79 70 229 / 50%), hsl(243 75% 59%), oklch(0.51 0.23 277) or a name like white. | [optional] 
**Radius** | Pointer to **int32** | Corner radius in px for this block: its wrapper, buttons and every surface in it (cards, tiles, chips, inputs, media). Overrides the theme corners. | [optional] 
**Padding** | Pointer to **int32** | Inner padding in px. | [optional] 
**SpaceAbove** | Pointer to **int32** | Space above this block in px (-32 to 160); replaces the theme gap between blocks there. Unset &#x3D; the theme gap. | [optional] 
**SpaceBelow** | Pointer to **int32** | Space below this block in px (-32 to 160); replaces the theme gap between blocks there. Unset &#x3D; the theme gap. | [optional] 
**FontFamily** | Pointer to [**BlocksCreateRequestStyleFontFamily**](BlocksCreateRequestStyleFontFamily.md) |  | [optional] 
**Align** | Pointer to **string** | Content alignment; overrides the theme default (components.spacing.align). | [optional] 
**Look** | Pointer to [**BlocksCreateRequestStyleLook**](BlocksCreateRequestStyleLook.md) |  | [optional] 
**MediaLoad** | Pointer to [**BlocksCreateRequestStyleMediaLoad**](BlocksCreateRequestStyleMediaLoad.md) |  | [optional] 
**Surface** | Pointer to [**BlocksUpdateRequestStyleSurface**](BlocksUpdateRequestStyleSurface.md) |  | [optional] 
**Animation** | Pointer to **string** |  | [optional] 
**AnimationOptions** | Pointer to [**BlocksCreateRequestStyleAnimationOptions**](BlocksCreateRequestStyleAnimationOptions.md) |  | [optional] 
**Reveal** | Pointer to **string** | How this block enters with the page&#39;s reveal on scroll (theme motion.reveal); none opts it out. Absent &#x3D; the page&#39;s style. | [optional] 
**ItemStagger** | Pointer to **int32** | Items of this block (cards, stats, images…) enter one after another, this many ms apart (0 to 400), when the block appears. Off for reduced motion. Absent/0 &#x3D; together. | [optional] 
**Effects** | Pointer to [**BlocksCreateRequestStyleEffects**](BlocksCreateRequestStyleEffects.md) |  | [optional] 
**ItemEffects** | Pointer to [**[]BlocksCreateRequestStyleItemEffectsInner**](BlocksCreateRequestStyleItemEffectsInner.md) | Effects on one item only (the Nth link, card, image…): [{ item: 2, effects: [{ kind: \&quot;glow\&quot; }] }]. Wins over the item effects above. | [optional] 
**Device** | Pointer to **string** | Show the block only on this device (CSS, breakpoint 768px). Absent &#x3D; both. | [optional] 
**Responsive** | Pointer to [**BlocksCreateRequestStyleResponsive**](BlocksCreateRequestStyleResponsive.md) |  | [optional] 
**ResponsiveStyle** | Pointer to [**BlocksCreateRequestStyleResponsiveStyle**](BlocksCreateRequestStyleResponsiveStyle.md) |  | [optional] 
**Order** | Pointer to [**BlocksCreateRequestStyleOrder**](BlocksCreateRequestStyleOrder.md) |  | [optional] 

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

### SetTextColorNil

`func (o *BlocksUpdateRequestStyle) SetTextColorNil(b bool)`

 SetTextColorNil sets the value for TextColor to be an explicit nil

### UnsetTextColor
`func (o *BlocksUpdateRequestStyle) UnsetTextColor()`

UnsetTextColor ensures that no value is present for TextColor, not even an explicit nil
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

### SetAccentColorNil

`func (o *BlocksUpdateRequestStyle) SetAccentColorNil(b bool)`

 SetAccentColorNil sets the value for AccentColor to be an explicit nil

### UnsetAccentColor
`func (o *BlocksUpdateRequestStyle) UnsetAccentColor()`

UnsetAccentColor ensures that no value is present for AccentColor, not even an explicit nil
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

### SetBorderColorNil

`func (o *BlocksUpdateRequestStyle) SetBorderColorNil(b bool)`

 SetBorderColorNil sets the value for BorderColor to be an explicit nil

### UnsetBorderColor
`func (o *BlocksUpdateRequestStyle) UnsetBorderColor()`

UnsetBorderColor ensures that no value is present for BorderColor, not even an explicit nil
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

### GetSpaceAbove

`func (o *BlocksUpdateRequestStyle) GetSpaceAbove() int32`

GetSpaceAbove returns the SpaceAbove field if non-nil, zero value otherwise.

### GetSpaceAboveOk

`func (o *BlocksUpdateRequestStyle) GetSpaceAboveOk() (*int32, bool)`

GetSpaceAboveOk returns a tuple with the SpaceAbove field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpaceAbove

`func (o *BlocksUpdateRequestStyle) SetSpaceAbove(v int32)`

SetSpaceAbove sets SpaceAbove field to given value.

### HasSpaceAbove

`func (o *BlocksUpdateRequestStyle) HasSpaceAbove() bool`

HasSpaceAbove returns a boolean if a field has been set.

### GetSpaceBelow

`func (o *BlocksUpdateRequestStyle) GetSpaceBelow() int32`

GetSpaceBelow returns the SpaceBelow field if non-nil, zero value otherwise.

### GetSpaceBelowOk

`func (o *BlocksUpdateRequestStyle) GetSpaceBelowOk() (*int32, bool)`

GetSpaceBelowOk returns a tuple with the SpaceBelow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpaceBelow

`func (o *BlocksUpdateRequestStyle) SetSpaceBelow(v int32)`

SetSpaceBelow sets SpaceBelow field to given value.

### HasSpaceBelow

`func (o *BlocksUpdateRequestStyle) HasSpaceBelow() bool`

HasSpaceBelow returns a boolean if a field has been set.

### GetFontFamily

`func (o *BlocksUpdateRequestStyle) GetFontFamily() BlocksCreateRequestStyleFontFamily`

GetFontFamily returns the FontFamily field if non-nil, zero value otherwise.

### GetFontFamilyOk

`func (o *BlocksUpdateRequestStyle) GetFontFamilyOk() (*BlocksCreateRequestStyleFontFamily, bool)`

GetFontFamilyOk returns a tuple with the FontFamily field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFontFamily

`func (o *BlocksUpdateRequestStyle) SetFontFamily(v BlocksCreateRequestStyleFontFamily)`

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

### GetLook

`func (o *BlocksUpdateRequestStyle) GetLook() BlocksCreateRequestStyleLook`

GetLook returns the Look field if non-nil, zero value otherwise.

### GetLookOk

`func (o *BlocksUpdateRequestStyle) GetLookOk() (*BlocksCreateRequestStyleLook, bool)`

GetLookOk returns a tuple with the Look field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLook

`func (o *BlocksUpdateRequestStyle) SetLook(v BlocksCreateRequestStyleLook)`

SetLook sets Look field to given value.

### HasLook

`func (o *BlocksUpdateRequestStyle) HasLook() bool`

HasLook returns a boolean if a field has been set.

### GetMediaLoad

`func (o *BlocksUpdateRequestStyle) GetMediaLoad() BlocksCreateRequestStyleMediaLoad`

GetMediaLoad returns the MediaLoad field if non-nil, zero value otherwise.

### GetMediaLoadOk

`func (o *BlocksUpdateRequestStyle) GetMediaLoadOk() (*BlocksCreateRequestStyleMediaLoad, bool)`

GetMediaLoadOk returns a tuple with the MediaLoad field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaLoad

`func (o *BlocksUpdateRequestStyle) SetMediaLoad(v BlocksCreateRequestStyleMediaLoad)`

SetMediaLoad sets MediaLoad field to given value.

### HasMediaLoad

`func (o *BlocksUpdateRequestStyle) HasMediaLoad() bool`

HasMediaLoad returns a boolean if a field has been set.

### GetSurface

`func (o *BlocksUpdateRequestStyle) GetSurface() BlocksUpdateRequestStyleSurface`

GetSurface returns the Surface field if non-nil, zero value otherwise.

### GetSurfaceOk

`func (o *BlocksUpdateRequestStyle) GetSurfaceOk() (*BlocksUpdateRequestStyleSurface, bool)`

GetSurfaceOk returns a tuple with the Surface field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSurface

`func (o *BlocksUpdateRequestStyle) SetSurface(v BlocksUpdateRequestStyleSurface)`

SetSurface sets Surface field to given value.

### HasSurface

`func (o *BlocksUpdateRequestStyle) HasSurface() bool`

HasSurface returns a boolean if a field has been set.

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

### GetAnimationOptions

`func (o *BlocksUpdateRequestStyle) GetAnimationOptions() BlocksCreateRequestStyleAnimationOptions`

GetAnimationOptions returns the AnimationOptions field if non-nil, zero value otherwise.

### GetAnimationOptionsOk

`func (o *BlocksUpdateRequestStyle) GetAnimationOptionsOk() (*BlocksCreateRequestStyleAnimationOptions, bool)`

GetAnimationOptionsOk returns a tuple with the AnimationOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnimationOptions

`func (o *BlocksUpdateRequestStyle) SetAnimationOptions(v BlocksCreateRequestStyleAnimationOptions)`

SetAnimationOptions sets AnimationOptions field to given value.

### HasAnimationOptions

`func (o *BlocksUpdateRequestStyle) HasAnimationOptions() bool`

HasAnimationOptions returns a boolean if a field has been set.

### GetReveal

`func (o *BlocksUpdateRequestStyle) GetReveal() string`

GetReveal returns the Reveal field if non-nil, zero value otherwise.

### GetRevealOk

`func (o *BlocksUpdateRequestStyle) GetRevealOk() (*string, bool)`

GetRevealOk returns a tuple with the Reveal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReveal

`func (o *BlocksUpdateRequestStyle) SetReveal(v string)`

SetReveal sets Reveal field to given value.

### HasReveal

`func (o *BlocksUpdateRequestStyle) HasReveal() bool`

HasReveal returns a boolean if a field has been set.

### GetItemStagger

`func (o *BlocksUpdateRequestStyle) GetItemStagger() int32`

GetItemStagger returns the ItemStagger field if non-nil, zero value otherwise.

### GetItemStaggerOk

`func (o *BlocksUpdateRequestStyle) GetItemStaggerOk() (*int32, bool)`

GetItemStaggerOk returns a tuple with the ItemStagger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItemStagger

`func (o *BlocksUpdateRequestStyle) SetItemStagger(v int32)`

SetItemStagger sets ItemStagger field to given value.

### HasItemStagger

`func (o *BlocksUpdateRequestStyle) HasItemStagger() bool`

HasItemStagger returns a boolean if a field has been set.

### GetEffects

`func (o *BlocksUpdateRequestStyle) GetEffects() BlocksCreateRequestStyleEffects`

GetEffects returns the Effects field if non-nil, zero value otherwise.

### GetEffectsOk

`func (o *BlocksUpdateRequestStyle) GetEffectsOk() (*BlocksCreateRequestStyleEffects, bool)`

GetEffectsOk returns a tuple with the Effects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffects

`func (o *BlocksUpdateRequestStyle) SetEffects(v BlocksCreateRequestStyleEffects)`

SetEffects sets Effects field to given value.

### HasEffects

`func (o *BlocksUpdateRequestStyle) HasEffects() bool`

HasEffects returns a boolean if a field has been set.

### GetItemEffects

`func (o *BlocksUpdateRequestStyle) GetItemEffects() []BlocksCreateRequestStyleItemEffectsInner`

GetItemEffects returns the ItemEffects field if non-nil, zero value otherwise.

### GetItemEffectsOk

`func (o *BlocksUpdateRequestStyle) GetItemEffectsOk() (*[]BlocksCreateRequestStyleItemEffectsInner, bool)`

GetItemEffectsOk returns a tuple with the ItemEffects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItemEffects

`func (o *BlocksUpdateRequestStyle) SetItemEffects(v []BlocksCreateRequestStyleItemEffectsInner)`

SetItemEffects sets ItemEffects field to given value.

### HasItemEffects

`func (o *BlocksUpdateRequestStyle) HasItemEffects() bool`

HasItemEffects returns a boolean if a field has been set.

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

### GetResponsiveStyle

`func (o *BlocksUpdateRequestStyle) GetResponsiveStyle() BlocksCreateRequestStyleResponsiveStyle`

GetResponsiveStyle returns the ResponsiveStyle field if non-nil, zero value otherwise.

### GetResponsiveStyleOk

`func (o *BlocksUpdateRequestStyle) GetResponsiveStyleOk() (*BlocksCreateRequestStyleResponsiveStyle, bool)`

GetResponsiveStyleOk returns a tuple with the ResponsiveStyle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponsiveStyle

`func (o *BlocksUpdateRequestStyle) SetResponsiveStyle(v BlocksCreateRequestStyleResponsiveStyle)`

SetResponsiveStyle sets ResponsiveStyle field to given value.

### HasResponsiveStyle

`func (o *BlocksUpdateRequestStyle) HasResponsiveStyle() bool`

HasResponsiveStyle returns a boolean if a field has been set.

### GetOrder

`func (o *BlocksUpdateRequestStyle) GetOrder() BlocksCreateRequestStyleOrder`

GetOrder returns the Order field if non-nil, zero value otherwise.

### GetOrderOk

`func (o *BlocksUpdateRequestStyle) GetOrderOk() (*BlocksCreateRequestStyleOrder, bool)`

GetOrderOk returns a tuple with the Order field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrder

`func (o *BlocksUpdateRequestStyle) SetOrder(v BlocksCreateRequestStyleOrder)`

SetOrder sets Order field to given value.

### HasOrder

`func (o *BlocksUpdateRequestStyle) HasOrder() bool`

HasOrder returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


