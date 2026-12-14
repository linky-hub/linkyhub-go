# DraftsSaveRequestBlocksInnerStyle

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

### SetTextColorNil

`func (o *DraftsSaveRequestBlocksInnerStyle) SetTextColorNil(b bool)`

 SetTextColorNil sets the value for TextColor to be an explicit nil

### UnsetTextColor
`func (o *DraftsSaveRequestBlocksInnerStyle) UnsetTextColor()`

UnsetTextColor ensures that no value is present for TextColor, not even an explicit nil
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

### SetAccentColorNil

`func (o *DraftsSaveRequestBlocksInnerStyle) SetAccentColorNil(b bool)`

 SetAccentColorNil sets the value for AccentColor to be an explicit nil

### UnsetAccentColor
`func (o *DraftsSaveRequestBlocksInnerStyle) UnsetAccentColor()`

UnsetAccentColor ensures that no value is present for AccentColor, not even an explicit nil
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

### SetBorderColorNil

`func (o *DraftsSaveRequestBlocksInnerStyle) SetBorderColorNil(b bool)`

 SetBorderColorNil sets the value for BorderColor to be an explicit nil

### UnsetBorderColor
`func (o *DraftsSaveRequestBlocksInnerStyle) UnsetBorderColor()`

UnsetBorderColor ensures that no value is present for BorderColor, not even an explicit nil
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

### GetSpaceAbove

`func (o *DraftsSaveRequestBlocksInnerStyle) GetSpaceAbove() int32`

GetSpaceAbove returns the SpaceAbove field if non-nil, zero value otherwise.

### GetSpaceAboveOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetSpaceAboveOk() (*int32, bool)`

GetSpaceAboveOk returns a tuple with the SpaceAbove field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpaceAbove

`func (o *DraftsSaveRequestBlocksInnerStyle) SetSpaceAbove(v int32)`

SetSpaceAbove sets SpaceAbove field to given value.

### HasSpaceAbove

`func (o *DraftsSaveRequestBlocksInnerStyle) HasSpaceAbove() bool`

HasSpaceAbove returns a boolean if a field has been set.

### GetSpaceBelow

`func (o *DraftsSaveRequestBlocksInnerStyle) GetSpaceBelow() int32`

GetSpaceBelow returns the SpaceBelow field if non-nil, zero value otherwise.

### GetSpaceBelowOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetSpaceBelowOk() (*int32, bool)`

GetSpaceBelowOk returns a tuple with the SpaceBelow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpaceBelow

`func (o *DraftsSaveRequestBlocksInnerStyle) SetSpaceBelow(v int32)`

SetSpaceBelow sets SpaceBelow field to given value.

### HasSpaceBelow

`func (o *DraftsSaveRequestBlocksInnerStyle) HasSpaceBelow() bool`

HasSpaceBelow returns a boolean if a field has been set.

### GetFontFamily

`func (o *DraftsSaveRequestBlocksInnerStyle) GetFontFamily() BlocksCreateRequestStyleFontFamily`

GetFontFamily returns the FontFamily field if non-nil, zero value otherwise.

### GetFontFamilyOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetFontFamilyOk() (*BlocksCreateRequestStyleFontFamily, bool)`

GetFontFamilyOk returns a tuple with the FontFamily field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFontFamily

`func (o *DraftsSaveRequestBlocksInnerStyle) SetFontFamily(v BlocksCreateRequestStyleFontFamily)`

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

### GetLook

`func (o *DraftsSaveRequestBlocksInnerStyle) GetLook() BlocksCreateRequestStyleLook`

GetLook returns the Look field if non-nil, zero value otherwise.

### GetLookOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetLookOk() (*BlocksCreateRequestStyleLook, bool)`

GetLookOk returns a tuple with the Look field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLook

`func (o *DraftsSaveRequestBlocksInnerStyle) SetLook(v BlocksCreateRequestStyleLook)`

SetLook sets Look field to given value.

### HasLook

`func (o *DraftsSaveRequestBlocksInnerStyle) HasLook() bool`

HasLook returns a boolean if a field has been set.

### GetMediaLoad

`func (o *DraftsSaveRequestBlocksInnerStyle) GetMediaLoad() BlocksCreateRequestStyleMediaLoad`

GetMediaLoad returns the MediaLoad field if non-nil, zero value otherwise.

### GetMediaLoadOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetMediaLoadOk() (*BlocksCreateRequestStyleMediaLoad, bool)`

GetMediaLoadOk returns a tuple with the MediaLoad field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaLoad

`func (o *DraftsSaveRequestBlocksInnerStyle) SetMediaLoad(v BlocksCreateRequestStyleMediaLoad)`

SetMediaLoad sets MediaLoad field to given value.

### HasMediaLoad

`func (o *DraftsSaveRequestBlocksInnerStyle) HasMediaLoad() bool`

HasMediaLoad returns a boolean if a field has been set.

### GetSurface

`func (o *DraftsSaveRequestBlocksInnerStyle) GetSurface() BlocksUpdateRequestStyleSurface`

GetSurface returns the Surface field if non-nil, zero value otherwise.

### GetSurfaceOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetSurfaceOk() (*BlocksUpdateRequestStyleSurface, bool)`

GetSurfaceOk returns a tuple with the Surface field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSurface

`func (o *DraftsSaveRequestBlocksInnerStyle) SetSurface(v BlocksUpdateRequestStyleSurface)`

SetSurface sets Surface field to given value.

### HasSurface

`func (o *DraftsSaveRequestBlocksInnerStyle) HasSurface() bool`

HasSurface returns a boolean if a field has been set.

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

### GetAnimationOptions

`func (o *DraftsSaveRequestBlocksInnerStyle) GetAnimationOptions() BlocksCreateRequestStyleAnimationOptions`

GetAnimationOptions returns the AnimationOptions field if non-nil, zero value otherwise.

### GetAnimationOptionsOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetAnimationOptionsOk() (*BlocksCreateRequestStyleAnimationOptions, bool)`

GetAnimationOptionsOk returns a tuple with the AnimationOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnimationOptions

`func (o *DraftsSaveRequestBlocksInnerStyle) SetAnimationOptions(v BlocksCreateRequestStyleAnimationOptions)`

SetAnimationOptions sets AnimationOptions field to given value.

### HasAnimationOptions

`func (o *DraftsSaveRequestBlocksInnerStyle) HasAnimationOptions() bool`

HasAnimationOptions returns a boolean if a field has been set.

### GetReveal

`func (o *DraftsSaveRequestBlocksInnerStyle) GetReveal() string`

GetReveal returns the Reveal field if non-nil, zero value otherwise.

### GetRevealOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetRevealOk() (*string, bool)`

GetRevealOk returns a tuple with the Reveal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReveal

`func (o *DraftsSaveRequestBlocksInnerStyle) SetReveal(v string)`

SetReveal sets Reveal field to given value.

### HasReveal

`func (o *DraftsSaveRequestBlocksInnerStyle) HasReveal() bool`

HasReveal returns a boolean if a field has been set.

### GetItemStagger

`func (o *DraftsSaveRequestBlocksInnerStyle) GetItemStagger() int32`

GetItemStagger returns the ItemStagger field if non-nil, zero value otherwise.

### GetItemStaggerOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetItemStaggerOk() (*int32, bool)`

GetItemStaggerOk returns a tuple with the ItemStagger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItemStagger

`func (o *DraftsSaveRequestBlocksInnerStyle) SetItemStagger(v int32)`

SetItemStagger sets ItemStagger field to given value.

### HasItemStagger

`func (o *DraftsSaveRequestBlocksInnerStyle) HasItemStagger() bool`

HasItemStagger returns a boolean if a field has been set.

### GetEffects

`func (o *DraftsSaveRequestBlocksInnerStyle) GetEffects() BlocksCreateRequestStyleEffects`

GetEffects returns the Effects field if non-nil, zero value otherwise.

### GetEffectsOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetEffectsOk() (*BlocksCreateRequestStyleEffects, bool)`

GetEffectsOk returns a tuple with the Effects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffects

`func (o *DraftsSaveRequestBlocksInnerStyle) SetEffects(v BlocksCreateRequestStyleEffects)`

SetEffects sets Effects field to given value.

### HasEffects

`func (o *DraftsSaveRequestBlocksInnerStyle) HasEffects() bool`

HasEffects returns a boolean if a field has been set.

### GetItemEffects

`func (o *DraftsSaveRequestBlocksInnerStyle) GetItemEffects() []BlocksCreateRequestStyleItemEffectsInner`

GetItemEffects returns the ItemEffects field if non-nil, zero value otherwise.

### GetItemEffectsOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetItemEffectsOk() (*[]BlocksCreateRequestStyleItemEffectsInner, bool)`

GetItemEffectsOk returns a tuple with the ItemEffects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItemEffects

`func (o *DraftsSaveRequestBlocksInnerStyle) SetItemEffects(v []BlocksCreateRequestStyleItemEffectsInner)`

SetItemEffects sets ItemEffects field to given value.

### HasItemEffects

`func (o *DraftsSaveRequestBlocksInnerStyle) HasItemEffects() bool`

HasItemEffects returns a boolean if a field has been set.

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

### GetResponsiveStyle

`func (o *DraftsSaveRequestBlocksInnerStyle) GetResponsiveStyle() BlocksCreateRequestStyleResponsiveStyle`

GetResponsiveStyle returns the ResponsiveStyle field if non-nil, zero value otherwise.

### GetResponsiveStyleOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetResponsiveStyleOk() (*BlocksCreateRequestStyleResponsiveStyle, bool)`

GetResponsiveStyleOk returns a tuple with the ResponsiveStyle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponsiveStyle

`func (o *DraftsSaveRequestBlocksInnerStyle) SetResponsiveStyle(v BlocksCreateRequestStyleResponsiveStyle)`

SetResponsiveStyle sets ResponsiveStyle field to given value.

### HasResponsiveStyle

`func (o *DraftsSaveRequestBlocksInnerStyle) HasResponsiveStyle() bool`

HasResponsiveStyle returns a boolean if a field has been set.

### GetOrder

`func (o *DraftsSaveRequestBlocksInnerStyle) GetOrder() BlocksCreateRequestStyleOrder`

GetOrder returns the Order field if non-nil, zero value otherwise.

### GetOrderOk

`func (o *DraftsSaveRequestBlocksInnerStyle) GetOrderOk() (*BlocksCreateRequestStyleOrder, bool)`

GetOrderOk returns a tuple with the Order field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrder

`func (o *DraftsSaveRequestBlocksInnerStyle) SetOrder(v BlocksCreateRequestStyleOrder)`

SetOrder sets Order field to given value.

### HasOrder

`func (o *DraftsSaveRequestBlocksInnerStyle) HasOrder() bool`

HasOrder returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


