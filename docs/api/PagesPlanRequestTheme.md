# PagesPlanRequestTheme

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BackgroundColor** | **NullableString** | Use a colour like #4f46e5, #4f46e580 (with transparency), rgb(79 70 229 / 50%), hsl(243 75% 59%), oklch(0.51 0.23 277) or a name like white. | 
**TextColor** | **NullableString** | Use a colour like #4f46e5, #4f46e580 (with transparency), rgb(79 70 229 / 50%), hsl(243 75% 59%), oklch(0.51 0.23 277) or a name like white. | 
**ButtonColor** | **NullableString** | Use a colour like #4f46e5, #4f46e580 (with transparency), rgb(79 70 229 / 50%), hsl(243 75% 59%), oklch(0.51 0.23 277) or a name like white. | 
**AccentColor** | **NullableString** | Use a colour like #4f46e5, #4f46e580 (with transparency), rgb(79 70 229 / 50%), hsl(243 75% 59%), oklch(0.51 0.23 277) or a name like white. | 
**SecondaryColor** | **NullableString** | Use a colour like #4f46e5, #4f46e580 (with transparency), rgb(79 70 229 / 50%), hsl(243 75% 59%), oklch(0.51 0.23 277) or a name like white. | 
**FontFamily** | **string** |  | 
**FontSource** | **string** |  | 
**Typography** | Pointer to [**PagesThemeRequestThemeTypography**](PagesThemeRequestThemeTypography.md) |  | [optional] 
**Layout** | **string** |  | 
**ButtonStyle** | **string** |  | 
**ButtonRadius** | **int32** |  | 
**BackgroundType** | **string** |  | 
**BackgroundImageUrl** | Pointer to **NullableString** |  | [optional] 
**BackgroundVideoUrl** | Pointer to **NullableString** |  | [optional] 
**BackgroundConfig** | Pointer to **map[string]interface{}** |  | [optional] 
**Motion** | Pointer to [**PagesThemeRequestThemeMotion**](PagesThemeRequestThemeMotion.md) |  | [optional] 
**Responsive** | Pointer to [**PagesThemeRequestThemeResponsive**](PagesThemeRequestThemeResponsive.md) |  | [optional] 
**Components** | Pointer to [**PagesThemeRequestThemeComponents**](PagesThemeRequestThemeComponents.md) |  | [optional] 

## Methods

### NewPagesPlanRequestTheme

`func NewPagesPlanRequestTheme(backgroundColor NullableString, textColor NullableString, buttonColor NullableString, accentColor NullableString, secondaryColor NullableString, fontFamily string, fontSource string, layout string, buttonStyle string, buttonRadius int32, backgroundType string, ) *PagesPlanRequestTheme`

NewPagesPlanRequestTheme instantiates a new PagesPlanRequestTheme object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesPlanRequestThemeWithDefaults

`func NewPagesPlanRequestThemeWithDefaults() *PagesPlanRequestTheme`

NewPagesPlanRequestThemeWithDefaults instantiates a new PagesPlanRequestTheme object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBackgroundColor

`func (o *PagesPlanRequestTheme) GetBackgroundColor() string`

GetBackgroundColor returns the BackgroundColor field if non-nil, zero value otherwise.

### GetBackgroundColorOk

`func (o *PagesPlanRequestTheme) GetBackgroundColorOk() (*string, bool)`

GetBackgroundColorOk returns a tuple with the BackgroundColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundColor

`func (o *PagesPlanRequestTheme) SetBackgroundColor(v string)`

SetBackgroundColor sets BackgroundColor field to given value.


### SetBackgroundColorNil

`func (o *PagesPlanRequestTheme) SetBackgroundColorNil(b bool)`

 SetBackgroundColorNil sets the value for BackgroundColor to be an explicit nil

### UnsetBackgroundColor
`func (o *PagesPlanRequestTheme) UnsetBackgroundColor()`

UnsetBackgroundColor ensures that no value is present for BackgroundColor, not even an explicit nil
### GetTextColor

`func (o *PagesPlanRequestTheme) GetTextColor() string`

GetTextColor returns the TextColor field if non-nil, zero value otherwise.

### GetTextColorOk

`func (o *PagesPlanRequestTheme) GetTextColorOk() (*string, bool)`

GetTextColorOk returns a tuple with the TextColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTextColor

`func (o *PagesPlanRequestTheme) SetTextColor(v string)`

SetTextColor sets TextColor field to given value.


### SetTextColorNil

`func (o *PagesPlanRequestTheme) SetTextColorNil(b bool)`

 SetTextColorNil sets the value for TextColor to be an explicit nil

### UnsetTextColor
`func (o *PagesPlanRequestTheme) UnsetTextColor()`

UnsetTextColor ensures that no value is present for TextColor, not even an explicit nil
### GetButtonColor

`func (o *PagesPlanRequestTheme) GetButtonColor() string`

GetButtonColor returns the ButtonColor field if non-nil, zero value otherwise.

### GetButtonColorOk

`func (o *PagesPlanRequestTheme) GetButtonColorOk() (*string, bool)`

GetButtonColorOk returns a tuple with the ButtonColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetButtonColor

`func (o *PagesPlanRequestTheme) SetButtonColor(v string)`

SetButtonColor sets ButtonColor field to given value.


### SetButtonColorNil

`func (o *PagesPlanRequestTheme) SetButtonColorNil(b bool)`

 SetButtonColorNil sets the value for ButtonColor to be an explicit nil

### UnsetButtonColor
`func (o *PagesPlanRequestTheme) UnsetButtonColor()`

UnsetButtonColor ensures that no value is present for ButtonColor, not even an explicit nil
### GetAccentColor

`func (o *PagesPlanRequestTheme) GetAccentColor() string`

GetAccentColor returns the AccentColor field if non-nil, zero value otherwise.

### GetAccentColorOk

`func (o *PagesPlanRequestTheme) GetAccentColorOk() (*string, bool)`

GetAccentColorOk returns a tuple with the AccentColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccentColor

`func (o *PagesPlanRequestTheme) SetAccentColor(v string)`

SetAccentColor sets AccentColor field to given value.


### SetAccentColorNil

`func (o *PagesPlanRequestTheme) SetAccentColorNil(b bool)`

 SetAccentColorNil sets the value for AccentColor to be an explicit nil

### UnsetAccentColor
`func (o *PagesPlanRequestTheme) UnsetAccentColor()`

UnsetAccentColor ensures that no value is present for AccentColor, not even an explicit nil
### GetSecondaryColor

`func (o *PagesPlanRequestTheme) GetSecondaryColor() string`

GetSecondaryColor returns the SecondaryColor field if non-nil, zero value otherwise.

### GetSecondaryColorOk

`func (o *PagesPlanRequestTheme) GetSecondaryColorOk() (*string, bool)`

GetSecondaryColorOk returns a tuple with the SecondaryColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondaryColor

`func (o *PagesPlanRequestTheme) SetSecondaryColor(v string)`

SetSecondaryColor sets SecondaryColor field to given value.


### SetSecondaryColorNil

`func (o *PagesPlanRequestTheme) SetSecondaryColorNil(b bool)`

 SetSecondaryColorNil sets the value for SecondaryColor to be an explicit nil

### UnsetSecondaryColor
`func (o *PagesPlanRequestTheme) UnsetSecondaryColor()`

UnsetSecondaryColor ensures that no value is present for SecondaryColor, not even an explicit nil
### GetFontFamily

`func (o *PagesPlanRequestTheme) GetFontFamily() string`

GetFontFamily returns the FontFamily field if non-nil, zero value otherwise.

### GetFontFamilyOk

`func (o *PagesPlanRequestTheme) GetFontFamilyOk() (*string, bool)`

GetFontFamilyOk returns a tuple with the FontFamily field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFontFamily

`func (o *PagesPlanRequestTheme) SetFontFamily(v string)`

SetFontFamily sets FontFamily field to given value.


### GetFontSource

`func (o *PagesPlanRequestTheme) GetFontSource() string`

GetFontSource returns the FontSource field if non-nil, zero value otherwise.

### GetFontSourceOk

`func (o *PagesPlanRequestTheme) GetFontSourceOk() (*string, bool)`

GetFontSourceOk returns a tuple with the FontSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFontSource

`func (o *PagesPlanRequestTheme) SetFontSource(v string)`

SetFontSource sets FontSource field to given value.


### GetTypography

`func (o *PagesPlanRequestTheme) GetTypography() PagesThemeRequestThemeTypography`

GetTypography returns the Typography field if non-nil, zero value otherwise.

### GetTypographyOk

`func (o *PagesPlanRequestTheme) GetTypographyOk() (*PagesThemeRequestThemeTypography, bool)`

GetTypographyOk returns a tuple with the Typography field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTypography

`func (o *PagesPlanRequestTheme) SetTypography(v PagesThemeRequestThemeTypography)`

SetTypography sets Typography field to given value.

### HasTypography

`func (o *PagesPlanRequestTheme) HasTypography() bool`

HasTypography returns a boolean if a field has been set.

### GetLayout

`func (o *PagesPlanRequestTheme) GetLayout() string`

GetLayout returns the Layout field if non-nil, zero value otherwise.

### GetLayoutOk

`func (o *PagesPlanRequestTheme) GetLayoutOk() (*string, bool)`

GetLayoutOk returns a tuple with the Layout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayout

`func (o *PagesPlanRequestTheme) SetLayout(v string)`

SetLayout sets Layout field to given value.


### GetButtonStyle

`func (o *PagesPlanRequestTheme) GetButtonStyle() string`

GetButtonStyle returns the ButtonStyle field if non-nil, zero value otherwise.

### GetButtonStyleOk

`func (o *PagesPlanRequestTheme) GetButtonStyleOk() (*string, bool)`

GetButtonStyleOk returns a tuple with the ButtonStyle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetButtonStyle

`func (o *PagesPlanRequestTheme) SetButtonStyle(v string)`

SetButtonStyle sets ButtonStyle field to given value.


### GetButtonRadius

`func (o *PagesPlanRequestTheme) GetButtonRadius() int32`

GetButtonRadius returns the ButtonRadius field if non-nil, zero value otherwise.

### GetButtonRadiusOk

`func (o *PagesPlanRequestTheme) GetButtonRadiusOk() (*int32, bool)`

GetButtonRadiusOk returns a tuple with the ButtonRadius field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetButtonRadius

`func (o *PagesPlanRequestTheme) SetButtonRadius(v int32)`

SetButtonRadius sets ButtonRadius field to given value.


### GetBackgroundType

`func (o *PagesPlanRequestTheme) GetBackgroundType() string`

GetBackgroundType returns the BackgroundType field if non-nil, zero value otherwise.

### GetBackgroundTypeOk

`func (o *PagesPlanRequestTheme) GetBackgroundTypeOk() (*string, bool)`

GetBackgroundTypeOk returns a tuple with the BackgroundType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundType

`func (o *PagesPlanRequestTheme) SetBackgroundType(v string)`

SetBackgroundType sets BackgroundType field to given value.


### GetBackgroundImageUrl

`func (o *PagesPlanRequestTheme) GetBackgroundImageUrl() string`

GetBackgroundImageUrl returns the BackgroundImageUrl field if non-nil, zero value otherwise.

### GetBackgroundImageUrlOk

`func (o *PagesPlanRequestTheme) GetBackgroundImageUrlOk() (*string, bool)`

GetBackgroundImageUrlOk returns a tuple with the BackgroundImageUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundImageUrl

`func (o *PagesPlanRequestTheme) SetBackgroundImageUrl(v string)`

SetBackgroundImageUrl sets BackgroundImageUrl field to given value.

### HasBackgroundImageUrl

`func (o *PagesPlanRequestTheme) HasBackgroundImageUrl() bool`

HasBackgroundImageUrl returns a boolean if a field has been set.

### SetBackgroundImageUrlNil

`func (o *PagesPlanRequestTheme) SetBackgroundImageUrlNil(b bool)`

 SetBackgroundImageUrlNil sets the value for BackgroundImageUrl to be an explicit nil

### UnsetBackgroundImageUrl
`func (o *PagesPlanRequestTheme) UnsetBackgroundImageUrl()`

UnsetBackgroundImageUrl ensures that no value is present for BackgroundImageUrl, not even an explicit nil
### GetBackgroundVideoUrl

`func (o *PagesPlanRequestTheme) GetBackgroundVideoUrl() string`

GetBackgroundVideoUrl returns the BackgroundVideoUrl field if non-nil, zero value otherwise.

### GetBackgroundVideoUrlOk

`func (o *PagesPlanRequestTheme) GetBackgroundVideoUrlOk() (*string, bool)`

GetBackgroundVideoUrlOk returns a tuple with the BackgroundVideoUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundVideoUrl

`func (o *PagesPlanRequestTheme) SetBackgroundVideoUrl(v string)`

SetBackgroundVideoUrl sets BackgroundVideoUrl field to given value.

### HasBackgroundVideoUrl

`func (o *PagesPlanRequestTheme) HasBackgroundVideoUrl() bool`

HasBackgroundVideoUrl returns a boolean if a field has been set.

### SetBackgroundVideoUrlNil

`func (o *PagesPlanRequestTheme) SetBackgroundVideoUrlNil(b bool)`

 SetBackgroundVideoUrlNil sets the value for BackgroundVideoUrl to be an explicit nil

### UnsetBackgroundVideoUrl
`func (o *PagesPlanRequestTheme) UnsetBackgroundVideoUrl()`

UnsetBackgroundVideoUrl ensures that no value is present for BackgroundVideoUrl, not even an explicit nil
### GetBackgroundConfig

`func (o *PagesPlanRequestTheme) GetBackgroundConfig() map[string]interface{}`

GetBackgroundConfig returns the BackgroundConfig field if non-nil, zero value otherwise.

### GetBackgroundConfigOk

`func (o *PagesPlanRequestTheme) GetBackgroundConfigOk() (*map[string]interface{}, bool)`

GetBackgroundConfigOk returns a tuple with the BackgroundConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundConfig

`func (o *PagesPlanRequestTheme) SetBackgroundConfig(v map[string]interface{})`

SetBackgroundConfig sets BackgroundConfig field to given value.

### HasBackgroundConfig

`func (o *PagesPlanRequestTheme) HasBackgroundConfig() bool`

HasBackgroundConfig returns a boolean if a field has been set.

### GetMotion

`func (o *PagesPlanRequestTheme) GetMotion() PagesThemeRequestThemeMotion`

GetMotion returns the Motion field if non-nil, zero value otherwise.

### GetMotionOk

`func (o *PagesPlanRequestTheme) GetMotionOk() (*PagesThemeRequestThemeMotion, bool)`

GetMotionOk returns a tuple with the Motion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMotion

`func (o *PagesPlanRequestTheme) SetMotion(v PagesThemeRequestThemeMotion)`

SetMotion sets Motion field to given value.

### HasMotion

`func (o *PagesPlanRequestTheme) HasMotion() bool`

HasMotion returns a boolean if a field has been set.

### GetResponsive

`func (o *PagesPlanRequestTheme) GetResponsive() PagesThemeRequestThemeResponsive`

GetResponsive returns the Responsive field if non-nil, zero value otherwise.

### GetResponsiveOk

`func (o *PagesPlanRequestTheme) GetResponsiveOk() (*PagesThemeRequestThemeResponsive, bool)`

GetResponsiveOk returns a tuple with the Responsive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponsive

`func (o *PagesPlanRequestTheme) SetResponsive(v PagesThemeRequestThemeResponsive)`

SetResponsive sets Responsive field to given value.

### HasResponsive

`func (o *PagesPlanRequestTheme) HasResponsive() bool`

HasResponsive returns a boolean if a field has been set.

### GetComponents

`func (o *PagesPlanRequestTheme) GetComponents() PagesThemeRequestThemeComponents`

GetComponents returns the Components field if non-nil, zero value otherwise.

### GetComponentsOk

`func (o *PagesPlanRequestTheme) GetComponentsOk() (*PagesThemeRequestThemeComponents, bool)`

GetComponentsOk returns a tuple with the Components field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponents

`func (o *PagesPlanRequestTheme) SetComponents(v PagesThemeRequestThemeComponents)`

SetComponents sets Components field to given value.

### HasComponents

`func (o *PagesPlanRequestTheme) HasComponents() bool`

HasComponents returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


