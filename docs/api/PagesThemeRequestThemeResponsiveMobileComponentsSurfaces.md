# PagesThemeRequestThemeResponsiveMobileComponentsSurfaces

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Corners** | Pointer to **string** | Corners | [optional] 
**Roundness** | Pointer to **int32** | Corner roundness (px, 0 to 48) | [optional] 
**CardBg** | Pointer to **string** | Card background | [optional] 
**CardBorder** | Pointer to **string** | Card border | [optional] 
**CardBorderWidth** | Pointer to **int32** | Card border width (px, 0 to 8) | [optional] 
**CardRadius** | Pointer to **int32** | Card radius (px, 0 to 48) | [optional] 
**CardShadow** | Pointer to **string** | Card shadow | [optional] 
**CardBlur** | Pointer to **int32** | Card glass blur (px, 0 to 40) | [optional] 
**OutlineColor** | Pointer to **string** | Outline base colour (cards, tiles, chips; default the text colour) | [optional] 
**OutlineStrength** | Pointer to **string** | Outline strength (% of built-in; keeps weak/normal/hover steps) | [optional] 
**TintBg** | Pointer to **string** | Tint base colour (tiles, rows, placeholders; default the text colour) | [optional] 
**TintStrength** | Pointer to **string** | Tint strength (% of built-in; keeps the steps) | [optional] 
**FloatShadow** | Pointer to **string** | Floating element shadow (buttons, popovers) | [optional] 
**ShadowColor** | Pointer to **string** | Shadow colour (every shadow preset) | [optional] 
**ShadowStrength** | Pointer to **int32** | Shadow strength (%, 0 to 200) | [optional] 
**ScrimBg** | Pointer to **string** | Scrim on media (labels, overlays) | [optional] 
**ScrimText** | Pointer to **string** | Text on scrim | [optional] 
**MediaBg** | Pointer to **string** | Media letterbox background | [optional] 
**DividerColor** | Pointer to **string** | Divider colour | [optional] 
**DividerWidth** | Pointer to **int32** | Divider width (px, 0 to 8) | [optional] 
**DividerStyle** | Pointer to **string** | Divider style | [optional] 
**ChipBg** | Pointer to **string** | Badge/chip background | [optional] 
**ChipText** | Pointer to **string** | Badge/chip text | [optional] 
**ChipActiveBg** | Pointer to **string** | Selected chip background | [optional] 
**ChipActiveText** | Pointer to **string** | Selected chip text | [optional] 
**ChipRadius** | Pointer to **int32** | Chip radius (px, 0 to 40) | [optional] 
**TooltipBg** | Pointer to **string** | Tooltip background | [optional] 
**TooltipText** | Pointer to **string** | Tooltip text | [optional] 
**TooltipRadius** | Pointer to **int32** | Tooltip radius (px, 0 to 24) | [optional] 
**Overlay** | Pointer to **string** | Modal overlay | [optional] 
**OverlayBlur** | Pointer to **int32** | Modal overlay blur (px, 0 to 40) | [optional] 
**LightboxBg** | Pointer to **string** | Full-screen image backdrop (unset &#x3D; modal overlay) | [optional] 
**LightboxBlur** | Pointer to **int32** | Full-screen image backdrop blur (px, 0 to 24) | [optional] 
**ModalBg** | Pointer to **string** | Modal background | [optional] 
**ModalText** | Pointer to **string** | Modal text | [optional] 
**ModalRadius** | Pointer to **int32** | Modal radius (px, 0 to 48) | [optional] 
**ModalAnimation** | Pointer to **string** | Modal entrance | [optional] 
**ModalMs** | Pointer to **int32** | Modal entrance duration (ms, 0 to 800) | [optional] 
**ToastBg** | Pointer to **string** | Toast background | [optional] 
**ToastText** | Pointer to **string** | Toast text | [optional] 
**ToastRadius** | Pointer to **int32** | Toast radius (px, 0 to 32) | [optional] 
**ToastPosition** | Pointer to **string** | Toast position | [optional] 
**ToastOffset** | Pointer to **int32** | Toast distance from the screen edge (px, 0 to 96) | [optional] 
**ToastDurationMs** | Pointer to **int32** | Toast shows for (ms, 1000 to 15000) | [optional] 
**ToastErrorBg** | Pointer to **string** | Error toast background (unset &#x3D; the error colour) | [optional] 
**ToastErrorText** | Pointer to **string** | Error toast text | [optional] 
**SkeletonBase** | Pointer to **string** | Loading shimmer base | [optional] 
**SkeletonShine** | Pointer to **string** | Loading shimmer shine | [optional] 
**SkeletonRadius** | Pointer to **int32** | Loading shimmer radius (px, 0 to 32) | [optional] 
**SkeletonStyle** | Pointer to **string** | Loading placeholder animation | [optional] 
**SkeletonMs** | Pointer to **int32** | Loading placeholder cycle (ms, 600 to 4000) | [optional] 
**CardHover** | Pointer to **string** | Card hover | [optional] 

## Methods

### NewPagesThemeRequestThemeResponsiveMobileComponentsSurfaces

`func NewPagesThemeRequestThemeResponsiveMobileComponentsSurfaces() *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces`

NewPagesThemeRequestThemeResponsiveMobileComponentsSurfaces instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsSurfaces object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesThemeRequestThemeResponsiveMobileComponentsSurfacesWithDefaults

`func NewPagesThemeRequestThemeResponsiveMobileComponentsSurfacesWithDefaults() *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces`

NewPagesThemeRequestThemeResponsiveMobileComponentsSurfacesWithDefaults instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsSurfaces object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCorners

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCorners() string`

GetCorners returns the Corners field if non-nil, zero value otherwise.

### GetCornersOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCornersOk() (*string, bool)`

GetCornersOk returns a tuple with the Corners field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCorners

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetCorners(v string)`

SetCorners sets Corners field to given value.

### HasCorners

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasCorners() bool`

HasCorners returns a boolean if a field has been set.

### GetRoundness

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetRoundness() int32`

GetRoundness returns the Roundness field if non-nil, zero value otherwise.

### GetRoundnessOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetRoundnessOk() (*int32, bool)`

GetRoundnessOk returns a tuple with the Roundness field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundness

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetRoundness(v int32)`

SetRoundness sets Roundness field to given value.

### HasRoundness

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasRoundness() bool`

HasRoundness returns a boolean if a field has been set.

### GetCardBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCardBg() string`

GetCardBg returns the CardBg field if non-nil, zero value otherwise.

### GetCardBgOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCardBgOk() (*string, bool)`

GetCardBgOk returns a tuple with the CardBg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetCardBg(v string)`

SetCardBg sets CardBg field to given value.

### HasCardBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasCardBg() bool`

HasCardBg returns a boolean if a field has been set.

### GetCardBorder

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCardBorder() string`

GetCardBorder returns the CardBorder field if non-nil, zero value otherwise.

### GetCardBorderOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCardBorderOk() (*string, bool)`

GetCardBorderOk returns a tuple with the CardBorder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardBorder

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetCardBorder(v string)`

SetCardBorder sets CardBorder field to given value.

### HasCardBorder

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasCardBorder() bool`

HasCardBorder returns a boolean if a field has been set.

### GetCardBorderWidth

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCardBorderWidth() int32`

GetCardBorderWidth returns the CardBorderWidth field if non-nil, zero value otherwise.

### GetCardBorderWidthOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCardBorderWidthOk() (*int32, bool)`

GetCardBorderWidthOk returns a tuple with the CardBorderWidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardBorderWidth

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetCardBorderWidth(v int32)`

SetCardBorderWidth sets CardBorderWidth field to given value.

### HasCardBorderWidth

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasCardBorderWidth() bool`

HasCardBorderWidth returns a boolean if a field has been set.

### GetCardRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCardRadius() int32`

GetCardRadius returns the CardRadius field if non-nil, zero value otherwise.

### GetCardRadiusOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCardRadiusOk() (*int32, bool)`

GetCardRadiusOk returns a tuple with the CardRadius field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetCardRadius(v int32)`

SetCardRadius sets CardRadius field to given value.

### HasCardRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasCardRadius() bool`

HasCardRadius returns a boolean if a field has been set.

### GetCardShadow

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCardShadow() string`

GetCardShadow returns the CardShadow field if non-nil, zero value otherwise.

### GetCardShadowOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCardShadowOk() (*string, bool)`

GetCardShadowOk returns a tuple with the CardShadow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardShadow

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetCardShadow(v string)`

SetCardShadow sets CardShadow field to given value.

### HasCardShadow

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasCardShadow() bool`

HasCardShadow returns a boolean if a field has been set.

### GetCardBlur

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCardBlur() int32`

GetCardBlur returns the CardBlur field if non-nil, zero value otherwise.

### GetCardBlurOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCardBlurOk() (*int32, bool)`

GetCardBlurOk returns a tuple with the CardBlur field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardBlur

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetCardBlur(v int32)`

SetCardBlur sets CardBlur field to given value.

### HasCardBlur

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasCardBlur() bool`

HasCardBlur returns a boolean if a field has been set.

### GetOutlineColor

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetOutlineColor() string`

GetOutlineColor returns the OutlineColor field if non-nil, zero value otherwise.

### GetOutlineColorOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetOutlineColorOk() (*string, bool)`

GetOutlineColorOk returns a tuple with the OutlineColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutlineColor

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetOutlineColor(v string)`

SetOutlineColor sets OutlineColor field to given value.

### HasOutlineColor

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasOutlineColor() bool`

HasOutlineColor returns a boolean if a field has been set.

### GetOutlineStrength

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetOutlineStrength() string`

GetOutlineStrength returns the OutlineStrength field if non-nil, zero value otherwise.

### GetOutlineStrengthOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetOutlineStrengthOk() (*string, bool)`

GetOutlineStrengthOk returns a tuple with the OutlineStrength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutlineStrength

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetOutlineStrength(v string)`

SetOutlineStrength sets OutlineStrength field to given value.

### HasOutlineStrength

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasOutlineStrength() bool`

HasOutlineStrength returns a boolean if a field has been set.

### GetTintBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetTintBg() string`

GetTintBg returns the TintBg field if non-nil, zero value otherwise.

### GetTintBgOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetTintBgOk() (*string, bool)`

GetTintBgOk returns a tuple with the TintBg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTintBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetTintBg(v string)`

SetTintBg sets TintBg field to given value.

### HasTintBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasTintBg() bool`

HasTintBg returns a boolean if a field has been set.

### GetTintStrength

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetTintStrength() string`

GetTintStrength returns the TintStrength field if non-nil, zero value otherwise.

### GetTintStrengthOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetTintStrengthOk() (*string, bool)`

GetTintStrengthOk returns a tuple with the TintStrength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTintStrength

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetTintStrength(v string)`

SetTintStrength sets TintStrength field to given value.

### HasTintStrength

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasTintStrength() bool`

HasTintStrength returns a boolean if a field has been set.

### GetFloatShadow

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetFloatShadow() string`

GetFloatShadow returns the FloatShadow field if non-nil, zero value otherwise.

### GetFloatShadowOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetFloatShadowOk() (*string, bool)`

GetFloatShadowOk returns a tuple with the FloatShadow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFloatShadow

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetFloatShadow(v string)`

SetFloatShadow sets FloatShadow field to given value.

### HasFloatShadow

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasFloatShadow() bool`

HasFloatShadow returns a boolean if a field has been set.

### GetShadowColor

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetShadowColor() string`

GetShadowColor returns the ShadowColor field if non-nil, zero value otherwise.

### GetShadowColorOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetShadowColorOk() (*string, bool)`

GetShadowColorOk returns a tuple with the ShadowColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShadowColor

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetShadowColor(v string)`

SetShadowColor sets ShadowColor field to given value.

### HasShadowColor

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasShadowColor() bool`

HasShadowColor returns a boolean if a field has been set.

### GetShadowStrength

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetShadowStrength() int32`

GetShadowStrength returns the ShadowStrength field if non-nil, zero value otherwise.

### GetShadowStrengthOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetShadowStrengthOk() (*int32, bool)`

GetShadowStrengthOk returns a tuple with the ShadowStrength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShadowStrength

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetShadowStrength(v int32)`

SetShadowStrength sets ShadowStrength field to given value.

### HasShadowStrength

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasShadowStrength() bool`

HasShadowStrength returns a boolean if a field has been set.

### GetScrimBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetScrimBg() string`

GetScrimBg returns the ScrimBg field if non-nil, zero value otherwise.

### GetScrimBgOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetScrimBgOk() (*string, bool)`

GetScrimBgOk returns a tuple with the ScrimBg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScrimBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetScrimBg(v string)`

SetScrimBg sets ScrimBg field to given value.

### HasScrimBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasScrimBg() bool`

HasScrimBg returns a boolean if a field has been set.

### GetScrimText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetScrimText() string`

GetScrimText returns the ScrimText field if non-nil, zero value otherwise.

### GetScrimTextOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetScrimTextOk() (*string, bool)`

GetScrimTextOk returns a tuple with the ScrimText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScrimText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetScrimText(v string)`

SetScrimText sets ScrimText field to given value.

### HasScrimText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasScrimText() bool`

HasScrimText returns a boolean if a field has been set.

### GetMediaBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetMediaBg() string`

GetMediaBg returns the MediaBg field if non-nil, zero value otherwise.

### GetMediaBgOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetMediaBgOk() (*string, bool)`

GetMediaBgOk returns a tuple with the MediaBg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetMediaBg(v string)`

SetMediaBg sets MediaBg field to given value.

### HasMediaBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasMediaBg() bool`

HasMediaBg returns a boolean if a field has been set.

### GetDividerColor

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetDividerColor() string`

GetDividerColor returns the DividerColor field if non-nil, zero value otherwise.

### GetDividerColorOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetDividerColorOk() (*string, bool)`

GetDividerColorOk returns a tuple with the DividerColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDividerColor

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetDividerColor(v string)`

SetDividerColor sets DividerColor field to given value.

### HasDividerColor

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasDividerColor() bool`

HasDividerColor returns a boolean if a field has been set.

### GetDividerWidth

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetDividerWidth() int32`

GetDividerWidth returns the DividerWidth field if non-nil, zero value otherwise.

### GetDividerWidthOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetDividerWidthOk() (*int32, bool)`

GetDividerWidthOk returns a tuple with the DividerWidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDividerWidth

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetDividerWidth(v int32)`

SetDividerWidth sets DividerWidth field to given value.

### HasDividerWidth

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasDividerWidth() bool`

HasDividerWidth returns a boolean if a field has been set.

### GetDividerStyle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetDividerStyle() string`

GetDividerStyle returns the DividerStyle field if non-nil, zero value otherwise.

### GetDividerStyleOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetDividerStyleOk() (*string, bool)`

GetDividerStyleOk returns a tuple with the DividerStyle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDividerStyle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetDividerStyle(v string)`

SetDividerStyle sets DividerStyle field to given value.

### HasDividerStyle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasDividerStyle() bool`

HasDividerStyle returns a boolean if a field has been set.

### GetChipBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetChipBg() string`

GetChipBg returns the ChipBg field if non-nil, zero value otherwise.

### GetChipBgOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetChipBgOk() (*string, bool)`

GetChipBgOk returns a tuple with the ChipBg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChipBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetChipBg(v string)`

SetChipBg sets ChipBg field to given value.

### HasChipBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasChipBg() bool`

HasChipBg returns a boolean if a field has been set.

### GetChipText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetChipText() string`

GetChipText returns the ChipText field if non-nil, zero value otherwise.

### GetChipTextOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetChipTextOk() (*string, bool)`

GetChipTextOk returns a tuple with the ChipText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChipText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetChipText(v string)`

SetChipText sets ChipText field to given value.

### HasChipText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasChipText() bool`

HasChipText returns a boolean if a field has been set.

### GetChipActiveBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetChipActiveBg() string`

GetChipActiveBg returns the ChipActiveBg field if non-nil, zero value otherwise.

### GetChipActiveBgOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetChipActiveBgOk() (*string, bool)`

GetChipActiveBgOk returns a tuple with the ChipActiveBg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChipActiveBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetChipActiveBg(v string)`

SetChipActiveBg sets ChipActiveBg field to given value.

### HasChipActiveBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasChipActiveBg() bool`

HasChipActiveBg returns a boolean if a field has been set.

### GetChipActiveText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetChipActiveText() string`

GetChipActiveText returns the ChipActiveText field if non-nil, zero value otherwise.

### GetChipActiveTextOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetChipActiveTextOk() (*string, bool)`

GetChipActiveTextOk returns a tuple with the ChipActiveText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChipActiveText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetChipActiveText(v string)`

SetChipActiveText sets ChipActiveText field to given value.

### HasChipActiveText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasChipActiveText() bool`

HasChipActiveText returns a boolean if a field has been set.

### GetChipRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetChipRadius() int32`

GetChipRadius returns the ChipRadius field if non-nil, zero value otherwise.

### GetChipRadiusOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetChipRadiusOk() (*int32, bool)`

GetChipRadiusOk returns a tuple with the ChipRadius field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChipRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetChipRadius(v int32)`

SetChipRadius sets ChipRadius field to given value.

### HasChipRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasChipRadius() bool`

HasChipRadius returns a boolean if a field has been set.

### GetTooltipBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetTooltipBg() string`

GetTooltipBg returns the TooltipBg field if non-nil, zero value otherwise.

### GetTooltipBgOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetTooltipBgOk() (*string, bool)`

GetTooltipBgOk returns a tuple with the TooltipBg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTooltipBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetTooltipBg(v string)`

SetTooltipBg sets TooltipBg field to given value.

### HasTooltipBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasTooltipBg() bool`

HasTooltipBg returns a boolean if a field has been set.

### GetTooltipText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetTooltipText() string`

GetTooltipText returns the TooltipText field if non-nil, zero value otherwise.

### GetTooltipTextOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetTooltipTextOk() (*string, bool)`

GetTooltipTextOk returns a tuple with the TooltipText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTooltipText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetTooltipText(v string)`

SetTooltipText sets TooltipText field to given value.

### HasTooltipText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasTooltipText() bool`

HasTooltipText returns a boolean if a field has been set.

### GetTooltipRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetTooltipRadius() int32`

GetTooltipRadius returns the TooltipRadius field if non-nil, zero value otherwise.

### GetTooltipRadiusOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetTooltipRadiusOk() (*int32, bool)`

GetTooltipRadiusOk returns a tuple with the TooltipRadius field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTooltipRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetTooltipRadius(v int32)`

SetTooltipRadius sets TooltipRadius field to given value.

### HasTooltipRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasTooltipRadius() bool`

HasTooltipRadius returns a boolean if a field has been set.

### GetOverlay

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetOverlay() string`

GetOverlay returns the Overlay field if non-nil, zero value otherwise.

### GetOverlayOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetOverlayOk() (*string, bool)`

GetOverlayOk returns a tuple with the Overlay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverlay

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetOverlay(v string)`

SetOverlay sets Overlay field to given value.

### HasOverlay

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasOverlay() bool`

HasOverlay returns a boolean if a field has been set.

### GetOverlayBlur

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetOverlayBlur() int32`

GetOverlayBlur returns the OverlayBlur field if non-nil, zero value otherwise.

### GetOverlayBlurOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetOverlayBlurOk() (*int32, bool)`

GetOverlayBlurOk returns a tuple with the OverlayBlur field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverlayBlur

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetOverlayBlur(v int32)`

SetOverlayBlur sets OverlayBlur field to given value.

### HasOverlayBlur

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasOverlayBlur() bool`

HasOverlayBlur returns a boolean if a field has been set.

### GetLightboxBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetLightboxBg() string`

GetLightboxBg returns the LightboxBg field if non-nil, zero value otherwise.

### GetLightboxBgOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetLightboxBgOk() (*string, bool)`

GetLightboxBgOk returns a tuple with the LightboxBg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLightboxBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetLightboxBg(v string)`

SetLightboxBg sets LightboxBg field to given value.

### HasLightboxBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasLightboxBg() bool`

HasLightboxBg returns a boolean if a field has been set.

### GetLightboxBlur

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetLightboxBlur() int32`

GetLightboxBlur returns the LightboxBlur field if non-nil, zero value otherwise.

### GetLightboxBlurOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetLightboxBlurOk() (*int32, bool)`

GetLightboxBlurOk returns a tuple with the LightboxBlur field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLightboxBlur

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetLightboxBlur(v int32)`

SetLightboxBlur sets LightboxBlur field to given value.

### HasLightboxBlur

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasLightboxBlur() bool`

HasLightboxBlur returns a boolean if a field has been set.

### GetModalBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetModalBg() string`

GetModalBg returns the ModalBg field if non-nil, zero value otherwise.

### GetModalBgOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetModalBgOk() (*string, bool)`

GetModalBgOk returns a tuple with the ModalBg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModalBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetModalBg(v string)`

SetModalBg sets ModalBg field to given value.

### HasModalBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasModalBg() bool`

HasModalBg returns a boolean if a field has been set.

### GetModalText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetModalText() string`

GetModalText returns the ModalText field if non-nil, zero value otherwise.

### GetModalTextOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetModalTextOk() (*string, bool)`

GetModalTextOk returns a tuple with the ModalText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModalText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetModalText(v string)`

SetModalText sets ModalText field to given value.

### HasModalText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasModalText() bool`

HasModalText returns a boolean if a field has been set.

### GetModalRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetModalRadius() int32`

GetModalRadius returns the ModalRadius field if non-nil, zero value otherwise.

### GetModalRadiusOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetModalRadiusOk() (*int32, bool)`

GetModalRadiusOk returns a tuple with the ModalRadius field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModalRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetModalRadius(v int32)`

SetModalRadius sets ModalRadius field to given value.

### HasModalRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasModalRadius() bool`

HasModalRadius returns a boolean if a field has been set.

### GetModalAnimation

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetModalAnimation() string`

GetModalAnimation returns the ModalAnimation field if non-nil, zero value otherwise.

### GetModalAnimationOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetModalAnimationOk() (*string, bool)`

GetModalAnimationOk returns a tuple with the ModalAnimation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModalAnimation

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetModalAnimation(v string)`

SetModalAnimation sets ModalAnimation field to given value.

### HasModalAnimation

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasModalAnimation() bool`

HasModalAnimation returns a boolean if a field has been set.

### GetModalMs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetModalMs() int32`

GetModalMs returns the ModalMs field if non-nil, zero value otherwise.

### GetModalMsOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetModalMsOk() (*int32, bool)`

GetModalMsOk returns a tuple with the ModalMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModalMs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetModalMs(v int32)`

SetModalMs sets ModalMs field to given value.

### HasModalMs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasModalMs() bool`

HasModalMs returns a boolean if a field has been set.

### GetToastBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastBg() string`

GetToastBg returns the ToastBg field if non-nil, zero value otherwise.

### GetToastBgOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastBgOk() (*string, bool)`

GetToastBgOk returns a tuple with the ToastBg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToastBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetToastBg(v string)`

SetToastBg sets ToastBg field to given value.

### HasToastBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasToastBg() bool`

HasToastBg returns a boolean if a field has been set.

### GetToastText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastText() string`

GetToastText returns the ToastText field if non-nil, zero value otherwise.

### GetToastTextOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastTextOk() (*string, bool)`

GetToastTextOk returns a tuple with the ToastText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToastText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetToastText(v string)`

SetToastText sets ToastText field to given value.

### HasToastText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasToastText() bool`

HasToastText returns a boolean if a field has been set.

### GetToastRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastRadius() int32`

GetToastRadius returns the ToastRadius field if non-nil, zero value otherwise.

### GetToastRadiusOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastRadiusOk() (*int32, bool)`

GetToastRadiusOk returns a tuple with the ToastRadius field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToastRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetToastRadius(v int32)`

SetToastRadius sets ToastRadius field to given value.

### HasToastRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasToastRadius() bool`

HasToastRadius returns a boolean if a field has been set.

### GetToastPosition

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastPosition() string`

GetToastPosition returns the ToastPosition field if non-nil, zero value otherwise.

### GetToastPositionOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastPositionOk() (*string, bool)`

GetToastPositionOk returns a tuple with the ToastPosition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToastPosition

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetToastPosition(v string)`

SetToastPosition sets ToastPosition field to given value.

### HasToastPosition

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasToastPosition() bool`

HasToastPosition returns a boolean if a field has been set.

### GetToastOffset

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastOffset() int32`

GetToastOffset returns the ToastOffset field if non-nil, zero value otherwise.

### GetToastOffsetOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastOffsetOk() (*int32, bool)`

GetToastOffsetOk returns a tuple with the ToastOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToastOffset

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetToastOffset(v int32)`

SetToastOffset sets ToastOffset field to given value.

### HasToastOffset

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasToastOffset() bool`

HasToastOffset returns a boolean if a field has been set.

### GetToastDurationMs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastDurationMs() int32`

GetToastDurationMs returns the ToastDurationMs field if non-nil, zero value otherwise.

### GetToastDurationMsOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastDurationMsOk() (*int32, bool)`

GetToastDurationMsOk returns a tuple with the ToastDurationMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToastDurationMs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetToastDurationMs(v int32)`

SetToastDurationMs sets ToastDurationMs field to given value.

### HasToastDurationMs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasToastDurationMs() bool`

HasToastDurationMs returns a boolean if a field has been set.

### GetToastErrorBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastErrorBg() string`

GetToastErrorBg returns the ToastErrorBg field if non-nil, zero value otherwise.

### GetToastErrorBgOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastErrorBgOk() (*string, bool)`

GetToastErrorBgOk returns a tuple with the ToastErrorBg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToastErrorBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetToastErrorBg(v string)`

SetToastErrorBg sets ToastErrorBg field to given value.

### HasToastErrorBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasToastErrorBg() bool`

HasToastErrorBg returns a boolean if a field has been set.

### GetToastErrorText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastErrorText() string`

GetToastErrorText returns the ToastErrorText field if non-nil, zero value otherwise.

### GetToastErrorTextOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetToastErrorTextOk() (*string, bool)`

GetToastErrorTextOk returns a tuple with the ToastErrorText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToastErrorText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetToastErrorText(v string)`

SetToastErrorText sets ToastErrorText field to given value.

### HasToastErrorText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasToastErrorText() bool`

HasToastErrorText returns a boolean if a field has been set.

### GetSkeletonBase

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetSkeletonBase() string`

GetSkeletonBase returns the SkeletonBase field if non-nil, zero value otherwise.

### GetSkeletonBaseOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetSkeletonBaseOk() (*string, bool)`

GetSkeletonBaseOk returns a tuple with the SkeletonBase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkeletonBase

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetSkeletonBase(v string)`

SetSkeletonBase sets SkeletonBase field to given value.

### HasSkeletonBase

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasSkeletonBase() bool`

HasSkeletonBase returns a boolean if a field has been set.

### GetSkeletonShine

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetSkeletonShine() string`

GetSkeletonShine returns the SkeletonShine field if non-nil, zero value otherwise.

### GetSkeletonShineOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetSkeletonShineOk() (*string, bool)`

GetSkeletonShineOk returns a tuple with the SkeletonShine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkeletonShine

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetSkeletonShine(v string)`

SetSkeletonShine sets SkeletonShine field to given value.

### HasSkeletonShine

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasSkeletonShine() bool`

HasSkeletonShine returns a boolean if a field has been set.

### GetSkeletonRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetSkeletonRadius() int32`

GetSkeletonRadius returns the SkeletonRadius field if non-nil, zero value otherwise.

### GetSkeletonRadiusOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetSkeletonRadiusOk() (*int32, bool)`

GetSkeletonRadiusOk returns a tuple with the SkeletonRadius field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkeletonRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetSkeletonRadius(v int32)`

SetSkeletonRadius sets SkeletonRadius field to given value.

### HasSkeletonRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasSkeletonRadius() bool`

HasSkeletonRadius returns a boolean if a field has been set.

### GetSkeletonStyle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetSkeletonStyle() string`

GetSkeletonStyle returns the SkeletonStyle field if non-nil, zero value otherwise.

### GetSkeletonStyleOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetSkeletonStyleOk() (*string, bool)`

GetSkeletonStyleOk returns a tuple with the SkeletonStyle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkeletonStyle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetSkeletonStyle(v string)`

SetSkeletonStyle sets SkeletonStyle field to given value.

### HasSkeletonStyle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasSkeletonStyle() bool`

HasSkeletonStyle returns a boolean if a field has been set.

### GetSkeletonMs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetSkeletonMs() int32`

GetSkeletonMs returns the SkeletonMs field if non-nil, zero value otherwise.

### GetSkeletonMsOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetSkeletonMsOk() (*int32, bool)`

GetSkeletonMsOk returns a tuple with the SkeletonMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkeletonMs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetSkeletonMs(v int32)`

SetSkeletonMs sets SkeletonMs field to given value.

### HasSkeletonMs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasSkeletonMs() bool`

HasSkeletonMs returns a boolean if a field has been set.

### GetCardHover

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCardHover() string`

GetCardHover returns the CardHover field if non-nil, zero value otherwise.

### GetCardHoverOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) GetCardHoverOk() (*string, bool)`

GetCardHoverOk returns a tuple with the CardHover field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardHover

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) SetCardHover(v string)`

SetCardHover sets CardHover field to given value.

### HasCardHover

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsSurfaces) HasCardHover() bool`

HasCardHover returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


