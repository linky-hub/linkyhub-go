# PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Layout** | Pointer to **string** | Card layout. Default left (avatar beside the name). | [optional] 
**AvatarShape** | Pointer to **string** | Default circle. | [optional] 
**ShowAvatar** | Pointer to **bool** | Default true. | [optional] 
**ShowTagline** | Pointer to **bool** | Default true. | [optional] 
**Tagline** | Pointer to **string** | Line under the name. Default: first line of the bio. | [optional] 
**TitleSize** | Pointer to **int32** | Name size in px. Default 68. | [optional] 
**Overlay** | Pointer to **float32** | Darkening over the background, 0–1. Default 0. | [optional] 
**CustomImage** | Pointer to **string** | An uploaded share image (Page.ogImageUrl): normalize re-renders it as a 1200×630 PNG so WhatsApp, LinkedIn and iMessage accept it; direct links the upload as is. Default normalize. | [optional] 
**ImageFit** | Pointer to **string** | normalize: crop to fill (cover) or fit inside on the page background (contain). Default cover. | [optional] 
**FocalX** | Pointer to **int32** | Horizontal focal point (%) kept when a picture is cropped to fill (uploaded share image, background, cover). Default 50. | [optional] 
**FocalY** | Pointer to **int32** | Vertical focal point (%). Default 50. | [optional] 
**Template** | Pointer to **string** | classic: avatar and name; cover: the background or avatar full bleed with the name over it; miniPage: a phone-style list of the first links; featured: the first product or link image beside the name. Default classic. | [optional] 
**Buttons** | Pointer to **int32** | Link pills drawn on the card (miniPage defaults to 3, others 0). | [optional] 
**TaglineLines** | Pointer to **int32** | Tagline lines before an ellipsis. Unset &#x3D; no limit. | [optional] 
**SafeArea** | Pointer to **int32** | Padding (px) around the content. Default 80. | [optional] 
**SquareSafe** | Pointer to **bool** | Keep content inside the central 630×630 so square crops (WhatsApp, iMessage) show all of it. Default false. | [optional] 
**SquareVariant** | Pointer to **bool** | Also link a 1200×1200 square image (first for the small X card). Default false. | [optional] 
**BlockPages** | Pointer to **string** | Share links per block (/{username}/s/{blockId}) with their own preview card. Default off. | [optional] 
**ShowPrice** | Pointer to **bool** | Block share cards show the product price. Default true. | [optional] 

## Methods

### NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard

`func NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard() *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard`

NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCardWithDefaults

`func NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCardWithDefaults() *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard`

NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCardWithDefaults instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLayout

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetLayout() string`

GetLayout returns the Layout field if non-nil, zero value otherwise.

### GetLayoutOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetLayoutOk() (*string, bool)`

GetLayoutOk returns a tuple with the Layout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayout

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetLayout(v string)`

SetLayout sets Layout field to given value.

### HasLayout

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasLayout() bool`

HasLayout returns a boolean if a field has been set.

### GetAvatarShape

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetAvatarShape() string`

GetAvatarShape returns the AvatarShape field if non-nil, zero value otherwise.

### GetAvatarShapeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetAvatarShapeOk() (*string, bool)`

GetAvatarShapeOk returns a tuple with the AvatarShape field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatarShape

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetAvatarShape(v string)`

SetAvatarShape sets AvatarShape field to given value.

### HasAvatarShape

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasAvatarShape() bool`

HasAvatarShape returns a boolean if a field has been set.

### GetShowAvatar

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetShowAvatar() bool`

GetShowAvatar returns the ShowAvatar field if non-nil, zero value otherwise.

### GetShowAvatarOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetShowAvatarOk() (*bool, bool)`

GetShowAvatarOk returns a tuple with the ShowAvatar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowAvatar

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetShowAvatar(v bool)`

SetShowAvatar sets ShowAvatar field to given value.

### HasShowAvatar

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasShowAvatar() bool`

HasShowAvatar returns a boolean if a field has been set.

### GetShowTagline

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetShowTagline() bool`

GetShowTagline returns the ShowTagline field if non-nil, zero value otherwise.

### GetShowTaglineOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetShowTaglineOk() (*bool, bool)`

GetShowTaglineOk returns a tuple with the ShowTagline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowTagline

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetShowTagline(v bool)`

SetShowTagline sets ShowTagline field to given value.

### HasShowTagline

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasShowTagline() bool`

HasShowTagline returns a boolean if a field has been set.

### GetTagline

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetTagline() string`

GetTagline returns the Tagline field if non-nil, zero value otherwise.

### GetTaglineOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetTaglineOk() (*string, bool)`

GetTaglineOk returns a tuple with the Tagline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagline

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetTagline(v string)`

SetTagline sets Tagline field to given value.

### HasTagline

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasTagline() bool`

HasTagline returns a boolean if a field has been set.

### GetTitleSize

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetTitleSize() int32`

GetTitleSize returns the TitleSize field if non-nil, zero value otherwise.

### GetTitleSizeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetTitleSizeOk() (*int32, bool)`

GetTitleSizeOk returns a tuple with the TitleSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitleSize

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetTitleSize(v int32)`

SetTitleSize sets TitleSize field to given value.

### HasTitleSize

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasTitleSize() bool`

HasTitleSize returns a boolean if a field has been set.

### GetOverlay

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetOverlay() float32`

GetOverlay returns the Overlay field if non-nil, zero value otherwise.

### GetOverlayOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetOverlayOk() (*float32, bool)`

GetOverlayOk returns a tuple with the Overlay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverlay

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetOverlay(v float32)`

SetOverlay sets Overlay field to given value.

### HasOverlay

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasOverlay() bool`

HasOverlay returns a boolean if a field has been set.

### GetCustomImage

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetCustomImage() string`

GetCustomImage returns the CustomImage field if non-nil, zero value otherwise.

### GetCustomImageOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetCustomImageOk() (*string, bool)`

GetCustomImageOk returns a tuple with the CustomImage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomImage

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetCustomImage(v string)`

SetCustomImage sets CustomImage field to given value.

### HasCustomImage

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasCustomImage() bool`

HasCustomImage returns a boolean if a field has been set.

### GetImageFit

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetImageFit() string`

GetImageFit returns the ImageFit field if non-nil, zero value otherwise.

### GetImageFitOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetImageFitOk() (*string, bool)`

GetImageFitOk returns a tuple with the ImageFit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageFit

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetImageFit(v string)`

SetImageFit sets ImageFit field to given value.

### HasImageFit

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasImageFit() bool`

HasImageFit returns a boolean if a field has been set.

### GetFocalX

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetFocalX() int32`

GetFocalX returns the FocalX field if non-nil, zero value otherwise.

### GetFocalXOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetFocalXOk() (*int32, bool)`

GetFocalXOk returns a tuple with the FocalX field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFocalX

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetFocalX(v int32)`

SetFocalX sets FocalX field to given value.

### HasFocalX

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasFocalX() bool`

HasFocalX returns a boolean if a field has been set.

### GetFocalY

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetFocalY() int32`

GetFocalY returns the FocalY field if non-nil, zero value otherwise.

### GetFocalYOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetFocalYOk() (*int32, bool)`

GetFocalYOk returns a tuple with the FocalY field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFocalY

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetFocalY(v int32)`

SetFocalY sets FocalY field to given value.

### HasFocalY

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasFocalY() bool`

HasFocalY returns a boolean if a field has been set.

### GetTemplate

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetTemplate() string`

GetTemplate returns the Template field if non-nil, zero value otherwise.

### GetTemplateOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetTemplateOk() (*string, bool)`

GetTemplateOk returns a tuple with the Template field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplate

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetTemplate(v string)`

SetTemplate sets Template field to given value.

### HasTemplate

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasTemplate() bool`

HasTemplate returns a boolean if a field has been set.

### GetButtons

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetButtons() int32`

GetButtons returns the Buttons field if non-nil, zero value otherwise.

### GetButtonsOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetButtonsOk() (*int32, bool)`

GetButtonsOk returns a tuple with the Buttons field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetButtons

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetButtons(v int32)`

SetButtons sets Buttons field to given value.

### HasButtons

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasButtons() bool`

HasButtons returns a boolean if a field has been set.

### GetTaglineLines

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetTaglineLines() int32`

GetTaglineLines returns the TaglineLines field if non-nil, zero value otherwise.

### GetTaglineLinesOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetTaglineLinesOk() (*int32, bool)`

GetTaglineLinesOk returns a tuple with the TaglineLines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaglineLines

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetTaglineLines(v int32)`

SetTaglineLines sets TaglineLines field to given value.

### HasTaglineLines

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasTaglineLines() bool`

HasTaglineLines returns a boolean if a field has been set.

### GetSafeArea

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetSafeArea() int32`

GetSafeArea returns the SafeArea field if non-nil, zero value otherwise.

### GetSafeAreaOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetSafeAreaOk() (*int32, bool)`

GetSafeAreaOk returns a tuple with the SafeArea field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSafeArea

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetSafeArea(v int32)`

SetSafeArea sets SafeArea field to given value.

### HasSafeArea

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasSafeArea() bool`

HasSafeArea returns a boolean if a field has been set.

### GetSquareSafe

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetSquareSafe() bool`

GetSquareSafe returns the SquareSafe field if non-nil, zero value otherwise.

### GetSquareSafeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetSquareSafeOk() (*bool, bool)`

GetSquareSafeOk returns a tuple with the SquareSafe field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSquareSafe

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetSquareSafe(v bool)`

SetSquareSafe sets SquareSafe field to given value.

### HasSquareSafe

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasSquareSafe() bool`

HasSquareSafe returns a boolean if a field has been set.

### GetSquareVariant

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetSquareVariant() bool`

GetSquareVariant returns the SquareVariant field if non-nil, zero value otherwise.

### GetSquareVariantOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetSquareVariantOk() (*bool, bool)`

GetSquareVariantOk returns a tuple with the SquareVariant field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSquareVariant

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetSquareVariant(v bool)`

SetSquareVariant sets SquareVariant field to given value.

### HasSquareVariant

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasSquareVariant() bool`

HasSquareVariant returns a boolean if a field has been set.

### GetBlockPages

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetBlockPages() string`

GetBlockPages returns the BlockPages field if non-nil, zero value otherwise.

### GetBlockPagesOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetBlockPagesOk() (*string, bool)`

GetBlockPagesOk returns a tuple with the BlockPages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockPages

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetBlockPages(v string)`

SetBlockPages sets BlockPages field to given value.

### HasBlockPages

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasBlockPages() bool`

HasBlockPages returns a boolean if a field has been set.

### GetShowPrice

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetShowPrice() bool`

GetShowPrice returns the ShowPrice field if non-nil, zero value otherwise.

### GetShowPriceOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) GetShowPriceOk() (*bool, bool)`

GetShowPriceOk returns a tuple with the ShowPrice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowPrice

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) SetShowPrice(v bool)`

SetShowPrice sets ShowPrice field to given value.

### HasShowPrice

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsShareCard) HasShowPrice() bool`

HasShowPrice returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


