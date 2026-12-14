# PagesThemeRequestThemeResponsiveMobileComponentsButtons

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PrimaryBg** | Pointer to **string** | Primary background | [optional] 
**PrimaryText** | Pointer to **string** | Primary text | [optional] 
**PrimaryBorder** | Pointer to **string** | Primary border | [optional] 
**BorderWidth** | Pointer to **int32** | Border width (px, 0 to 6) | [optional] 
**Radius** | Pointer to **int32** | Radius (px, 0 to 40) | [optional] 
**PaddingY** | Pointer to **int32** | Padding (vertical) (px, 0 to 32) | [optional] 
**PaddingX** | Pointer to **int32** | Padding (horizontal) (px, 0 to 48) | [optional] 
**LinkPadding** | Pointer to **string** | Link blocks use this padding | [optional] 
**Shadow** | Pointer to **string** | Shadow | [optional] 
**Weight** | Pointer to **string** | Weight | [optional] 
**TextCase** | Pointer to **string** | Text case | [optional] 
**SecondaryBg** | Pointer to **string** | Secondary background | [optional] 
**SecondaryText** | Pointer to **string** | Secondary text | [optional] 
**SecondaryBorder** | Pointer to **string** | Secondary border | [optional] 
**GhostText** | Pointer to **string** | Ghost text | [optional] 
**AutoText** | Pointer to **string** | Primary text auto-contrast (black or white, whichever reads best on the button colour; overrides Primary text) | [optional] 
**Hover** | Pointer to **string** | Hover | [optional] 
**HoverAmount** | Pointer to **int32** | Hover amount (%, 0 to 30) | [optional] 
**HoverBg** | Pointer to **string** | Primary background on hover | [optional] 
**HoverText** | Pointer to **string** | Primary text on hover | [optional] 
**LinkHover** | Pointer to **string** | Link blocks use this hover/press too | [optional] 
**FeedbackStyle** | Pointer to **string** | Link \&quot;Copied\&quot; feedback | [optional] 
**PressScale** | Pointer to **int32** | Size while pressed (%, 90 to 100) | [optional] 
**TransitionMs** | Pointer to **int32** | Hover/press transition (ms, 0 to 600) | [optional] 
**TransitionEase** | Pointer to **string** | Hover/press easing | [optional] 
**LoadingStyle** | Pointer to **string** | While submitting | [optional] 
**FontSize** | Pointer to **int32** | Text size (px, 11 to 22) | [optional] 
**Gap** | Pointer to **int32** | Gap between icon and text (px, 0 to 24) | [optional] 
**SecondaryBorderWidth** | Pointer to **int32** | Secondary border width (px, 0 to 6) | [optional] 
**GhostHoverTint** | Pointer to **int32** | Ghost hover tint (%, 0 to 30) | [optional] 

## Methods

### NewPagesThemeRequestThemeResponsiveMobileComponentsButtons

`func NewPagesThemeRequestThemeResponsiveMobileComponentsButtons() *PagesThemeRequestThemeResponsiveMobileComponentsButtons`

NewPagesThemeRequestThemeResponsiveMobileComponentsButtons instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsButtons object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesThemeRequestThemeResponsiveMobileComponentsButtonsWithDefaults

`func NewPagesThemeRequestThemeResponsiveMobileComponentsButtonsWithDefaults() *PagesThemeRequestThemeResponsiveMobileComponentsButtons`

NewPagesThemeRequestThemeResponsiveMobileComponentsButtonsWithDefaults instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsButtons object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPrimaryBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetPrimaryBg() string`

GetPrimaryBg returns the PrimaryBg field if non-nil, zero value otherwise.

### GetPrimaryBgOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetPrimaryBgOk() (*string, bool)`

GetPrimaryBgOk returns a tuple with the PrimaryBg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimaryBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetPrimaryBg(v string)`

SetPrimaryBg sets PrimaryBg field to given value.

### HasPrimaryBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasPrimaryBg() bool`

HasPrimaryBg returns a boolean if a field has been set.

### GetPrimaryText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetPrimaryText() string`

GetPrimaryText returns the PrimaryText field if non-nil, zero value otherwise.

### GetPrimaryTextOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetPrimaryTextOk() (*string, bool)`

GetPrimaryTextOk returns a tuple with the PrimaryText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimaryText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetPrimaryText(v string)`

SetPrimaryText sets PrimaryText field to given value.

### HasPrimaryText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasPrimaryText() bool`

HasPrimaryText returns a boolean if a field has been set.

### GetPrimaryBorder

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetPrimaryBorder() string`

GetPrimaryBorder returns the PrimaryBorder field if non-nil, zero value otherwise.

### GetPrimaryBorderOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetPrimaryBorderOk() (*string, bool)`

GetPrimaryBorderOk returns a tuple with the PrimaryBorder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimaryBorder

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetPrimaryBorder(v string)`

SetPrimaryBorder sets PrimaryBorder field to given value.

### HasPrimaryBorder

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasPrimaryBorder() bool`

HasPrimaryBorder returns a boolean if a field has been set.

### GetBorderWidth

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetBorderWidth() int32`

GetBorderWidth returns the BorderWidth field if non-nil, zero value otherwise.

### GetBorderWidthOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetBorderWidthOk() (*int32, bool)`

GetBorderWidthOk returns a tuple with the BorderWidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBorderWidth

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetBorderWidth(v int32)`

SetBorderWidth sets BorderWidth field to given value.

### HasBorderWidth

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasBorderWidth() bool`

HasBorderWidth returns a boolean if a field has been set.

### GetRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetRadius() int32`

GetRadius returns the Radius field if non-nil, zero value otherwise.

### GetRadiusOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetRadiusOk() (*int32, bool)`

GetRadiusOk returns a tuple with the Radius field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetRadius(v int32)`

SetRadius sets Radius field to given value.

### HasRadius

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasRadius() bool`

HasRadius returns a boolean if a field has been set.

### GetPaddingY

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetPaddingY() int32`

GetPaddingY returns the PaddingY field if non-nil, zero value otherwise.

### GetPaddingYOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetPaddingYOk() (*int32, bool)`

GetPaddingYOk returns a tuple with the PaddingY field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaddingY

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetPaddingY(v int32)`

SetPaddingY sets PaddingY field to given value.

### HasPaddingY

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasPaddingY() bool`

HasPaddingY returns a boolean if a field has been set.

### GetPaddingX

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetPaddingX() int32`

GetPaddingX returns the PaddingX field if non-nil, zero value otherwise.

### GetPaddingXOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetPaddingXOk() (*int32, bool)`

GetPaddingXOk returns a tuple with the PaddingX field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaddingX

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetPaddingX(v int32)`

SetPaddingX sets PaddingX field to given value.

### HasPaddingX

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasPaddingX() bool`

HasPaddingX returns a boolean if a field has been set.

### GetLinkPadding

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetLinkPadding() string`

GetLinkPadding returns the LinkPadding field if non-nil, zero value otherwise.

### GetLinkPaddingOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetLinkPaddingOk() (*string, bool)`

GetLinkPaddingOk returns a tuple with the LinkPadding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkPadding

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetLinkPadding(v string)`

SetLinkPadding sets LinkPadding field to given value.

### HasLinkPadding

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasLinkPadding() bool`

HasLinkPadding returns a boolean if a field has been set.

### GetShadow

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetShadow() string`

GetShadow returns the Shadow field if non-nil, zero value otherwise.

### GetShadowOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetShadowOk() (*string, bool)`

GetShadowOk returns a tuple with the Shadow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShadow

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetShadow(v string)`

SetShadow sets Shadow field to given value.

### HasShadow

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasShadow() bool`

HasShadow returns a boolean if a field has been set.

### GetWeight

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetWeight() string`

GetWeight returns the Weight field if non-nil, zero value otherwise.

### GetWeightOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetWeightOk() (*string, bool)`

GetWeightOk returns a tuple with the Weight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWeight

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetWeight(v string)`

SetWeight sets Weight field to given value.

### HasWeight

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasWeight() bool`

HasWeight returns a boolean if a field has been set.

### GetTextCase

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetTextCase() string`

GetTextCase returns the TextCase field if non-nil, zero value otherwise.

### GetTextCaseOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetTextCaseOk() (*string, bool)`

GetTextCaseOk returns a tuple with the TextCase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTextCase

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetTextCase(v string)`

SetTextCase sets TextCase field to given value.

### HasTextCase

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasTextCase() bool`

HasTextCase returns a boolean if a field has been set.

### GetSecondaryBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetSecondaryBg() string`

GetSecondaryBg returns the SecondaryBg field if non-nil, zero value otherwise.

### GetSecondaryBgOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetSecondaryBgOk() (*string, bool)`

GetSecondaryBgOk returns a tuple with the SecondaryBg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondaryBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetSecondaryBg(v string)`

SetSecondaryBg sets SecondaryBg field to given value.

### HasSecondaryBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasSecondaryBg() bool`

HasSecondaryBg returns a boolean if a field has been set.

### GetSecondaryText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetSecondaryText() string`

GetSecondaryText returns the SecondaryText field if non-nil, zero value otherwise.

### GetSecondaryTextOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetSecondaryTextOk() (*string, bool)`

GetSecondaryTextOk returns a tuple with the SecondaryText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondaryText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetSecondaryText(v string)`

SetSecondaryText sets SecondaryText field to given value.

### HasSecondaryText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasSecondaryText() bool`

HasSecondaryText returns a boolean if a field has been set.

### GetSecondaryBorder

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetSecondaryBorder() string`

GetSecondaryBorder returns the SecondaryBorder field if non-nil, zero value otherwise.

### GetSecondaryBorderOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetSecondaryBorderOk() (*string, bool)`

GetSecondaryBorderOk returns a tuple with the SecondaryBorder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondaryBorder

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetSecondaryBorder(v string)`

SetSecondaryBorder sets SecondaryBorder field to given value.

### HasSecondaryBorder

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasSecondaryBorder() bool`

HasSecondaryBorder returns a boolean if a field has been set.

### GetGhostText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetGhostText() string`

GetGhostText returns the GhostText field if non-nil, zero value otherwise.

### GetGhostTextOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetGhostTextOk() (*string, bool)`

GetGhostTextOk returns a tuple with the GhostText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGhostText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetGhostText(v string)`

SetGhostText sets GhostText field to given value.

### HasGhostText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasGhostText() bool`

HasGhostText returns a boolean if a field has been set.

### GetAutoText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetAutoText() string`

GetAutoText returns the AutoText field if non-nil, zero value otherwise.

### GetAutoTextOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetAutoTextOk() (*string, bool)`

GetAutoTextOk returns a tuple with the AutoText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetAutoText(v string)`

SetAutoText sets AutoText field to given value.

### HasAutoText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasAutoText() bool`

HasAutoText returns a boolean if a field has been set.

### GetHover

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetHover() string`

GetHover returns the Hover field if non-nil, zero value otherwise.

### GetHoverOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetHoverOk() (*string, bool)`

GetHoverOk returns a tuple with the Hover field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHover

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetHover(v string)`

SetHover sets Hover field to given value.

### HasHover

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasHover() bool`

HasHover returns a boolean if a field has been set.

### GetHoverAmount

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetHoverAmount() int32`

GetHoverAmount returns the HoverAmount field if non-nil, zero value otherwise.

### GetHoverAmountOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetHoverAmountOk() (*int32, bool)`

GetHoverAmountOk returns a tuple with the HoverAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHoverAmount

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetHoverAmount(v int32)`

SetHoverAmount sets HoverAmount field to given value.

### HasHoverAmount

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasHoverAmount() bool`

HasHoverAmount returns a boolean if a field has been set.

### GetHoverBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetHoverBg() string`

GetHoverBg returns the HoverBg field if non-nil, zero value otherwise.

### GetHoverBgOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetHoverBgOk() (*string, bool)`

GetHoverBgOk returns a tuple with the HoverBg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHoverBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetHoverBg(v string)`

SetHoverBg sets HoverBg field to given value.

### HasHoverBg

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasHoverBg() bool`

HasHoverBg returns a boolean if a field has been set.

### GetHoverText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetHoverText() string`

GetHoverText returns the HoverText field if non-nil, zero value otherwise.

### GetHoverTextOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetHoverTextOk() (*string, bool)`

GetHoverTextOk returns a tuple with the HoverText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHoverText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetHoverText(v string)`

SetHoverText sets HoverText field to given value.

### HasHoverText

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasHoverText() bool`

HasHoverText returns a boolean if a field has been set.

### GetLinkHover

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetLinkHover() string`

GetLinkHover returns the LinkHover field if non-nil, zero value otherwise.

### GetLinkHoverOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetLinkHoverOk() (*string, bool)`

GetLinkHoverOk returns a tuple with the LinkHover field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkHover

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetLinkHover(v string)`

SetLinkHover sets LinkHover field to given value.

### HasLinkHover

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasLinkHover() bool`

HasLinkHover returns a boolean if a field has been set.

### GetFeedbackStyle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetFeedbackStyle() string`

GetFeedbackStyle returns the FeedbackStyle field if non-nil, zero value otherwise.

### GetFeedbackStyleOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetFeedbackStyleOk() (*string, bool)`

GetFeedbackStyleOk returns a tuple with the FeedbackStyle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeedbackStyle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetFeedbackStyle(v string)`

SetFeedbackStyle sets FeedbackStyle field to given value.

### HasFeedbackStyle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasFeedbackStyle() bool`

HasFeedbackStyle returns a boolean if a field has been set.

### GetPressScale

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetPressScale() int32`

GetPressScale returns the PressScale field if non-nil, zero value otherwise.

### GetPressScaleOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetPressScaleOk() (*int32, bool)`

GetPressScaleOk returns a tuple with the PressScale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPressScale

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetPressScale(v int32)`

SetPressScale sets PressScale field to given value.

### HasPressScale

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasPressScale() bool`

HasPressScale returns a boolean if a field has been set.

### GetTransitionMs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetTransitionMs() int32`

GetTransitionMs returns the TransitionMs field if non-nil, zero value otherwise.

### GetTransitionMsOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetTransitionMsOk() (*int32, bool)`

GetTransitionMsOk returns a tuple with the TransitionMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransitionMs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetTransitionMs(v int32)`

SetTransitionMs sets TransitionMs field to given value.

### HasTransitionMs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasTransitionMs() bool`

HasTransitionMs returns a boolean if a field has been set.

### GetTransitionEase

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetTransitionEase() string`

GetTransitionEase returns the TransitionEase field if non-nil, zero value otherwise.

### GetTransitionEaseOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetTransitionEaseOk() (*string, bool)`

GetTransitionEaseOk returns a tuple with the TransitionEase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransitionEase

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetTransitionEase(v string)`

SetTransitionEase sets TransitionEase field to given value.

### HasTransitionEase

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasTransitionEase() bool`

HasTransitionEase returns a boolean if a field has been set.

### GetLoadingStyle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetLoadingStyle() string`

GetLoadingStyle returns the LoadingStyle field if non-nil, zero value otherwise.

### GetLoadingStyleOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetLoadingStyleOk() (*string, bool)`

GetLoadingStyleOk returns a tuple with the LoadingStyle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoadingStyle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetLoadingStyle(v string)`

SetLoadingStyle sets LoadingStyle field to given value.

### HasLoadingStyle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasLoadingStyle() bool`

HasLoadingStyle returns a boolean if a field has been set.

### GetFontSize

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetFontSize() int32`

GetFontSize returns the FontSize field if non-nil, zero value otherwise.

### GetFontSizeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetFontSizeOk() (*int32, bool)`

GetFontSizeOk returns a tuple with the FontSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFontSize

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetFontSize(v int32)`

SetFontSize sets FontSize field to given value.

### HasFontSize

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasFontSize() bool`

HasFontSize returns a boolean if a field has been set.

### GetGap

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetGap() int32`

GetGap returns the Gap field if non-nil, zero value otherwise.

### GetGapOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetGapOk() (*int32, bool)`

GetGapOk returns a tuple with the Gap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGap

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetGap(v int32)`

SetGap sets Gap field to given value.

### HasGap

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasGap() bool`

HasGap returns a boolean if a field has been set.

### GetSecondaryBorderWidth

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetSecondaryBorderWidth() int32`

GetSecondaryBorderWidth returns the SecondaryBorderWidth field if non-nil, zero value otherwise.

### GetSecondaryBorderWidthOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetSecondaryBorderWidthOk() (*int32, bool)`

GetSecondaryBorderWidthOk returns a tuple with the SecondaryBorderWidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondaryBorderWidth

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetSecondaryBorderWidth(v int32)`

SetSecondaryBorderWidth sets SecondaryBorderWidth field to given value.

### HasSecondaryBorderWidth

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasSecondaryBorderWidth() bool`

HasSecondaryBorderWidth returns a boolean if a field has been set.

### GetGhostHoverTint

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetGhostHoverTint() int32`

GetGhostHoverTint returns the GhostHoverTint field if non-nil, zero value otherwise.

### GetGhostHoverTintOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) GetGhostHoverTintOk() (*int32, bool)`

GetGhostHoverTintOk returns a tuple with the GhostHoverTint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGhostHoverTint

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) SetGhostHoverTint(v int32)`

SetGhostHoverTint sets GhostHoverTint field to given value.

### HasGhostHoverTint

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsButtons) HasGhostHoverTint() bool`

HasGhostHoverTint returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


