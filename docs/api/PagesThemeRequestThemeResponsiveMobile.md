# PagesThemeRequestThemeResponsiveMobile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BackgroundType** | Pointer to **string** |  | [optional] 
**BackgroundColor** | Pointer to **NullableString** | Use a colour like #4f46e5, #4f46e580 (with transparency), rgb(79 70 229 / 50%), hsl(243 75% 59%), oklch(0.51 0.23 277) or a name like white. | [optional] 
**BackgroundImageUrl** | Pointer to **NullableString** |  | [optional] 
**BackgroundVideoUrl** | Pointer to **NullableString** |  | [optional] 
**BackgroundConfig** | Pointer to **map[string]interface{}** |  | [optional] 
**Typography** | Pointer to [**PagesThemeRequestThemeResponsiveMobileTypography**](PagesThemeRequestThemeResponsiveMobileTypography.md) |  | [optional] 
**MaxWidth** | Pointer to **int32** | Content column width in px. | [optional] 
**Components** | Pointer to [**PagesThemeRequestThemeResponsiveMobileComponents**](PagesThemeRequestThemeResponsiveMobileComponents.md) |  | [optional] 

## Methods

### NewPagesThemeRequestThemeResponsiveMobile

`func NewPagesThemeRequestThemeResponsiveMobile() *PagesThemeRequestThemeResponsiveMobile`

NewPagesThemeRequestThemeResponsiveMobile instantiates a new PagesThemeRequestThemeResponsiveMobile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesThemeRequestThemeResponsiveMobileWithDefaults

`func NewPagesThemeRequestThemeResponsiveMobileWithDefaults() *PagesThemeRequestThemeResponsiveMobile`

NewPagesThemeRequestThemeResponsiveMobileWithDefaults instantiates a new PagesThemeRequestThemeResponsiveMobile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBackgroundType

`func (o *PagesThemeRequestThemeResponsiveMobile) GetBackgroundType() string`

GetBackgroundType returns the BackgroundType field if non-nil, zero value otherwise.

### GetBackgroundTypeOk

`func (o *PagesThemeRequestThemeResponsiveMobile) GetBackgroundTypeOk() (*string, bool)`

GetBackgroundTypeOk returns a tuple with the BackgroundType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundType

`func (o *PagesThemeRequestThemeResponsiveMobile) SetBackgroundType(v string)`

SetBackgroundType sets BackgroundType field to given value.

### HasBackgroundType

`func (o *PagesThemeRequestThemeResponsiveMobile) HasBackgroundType() bool`

HasBackgroundType returns a boolean if a field has been set.

### GetBackgroundColor

`func (o *PagesThemeRequestThemeResponsiveMobile) GetBackgroundColor() string`

GetBackgroundColor returns the BackgroundColor field if non-nil, zero value otherwise.

### GetBackgroundColorOk

`func (o *PagesThemeRequestThemeResponsiveMobile) GetBackgroundColorOk() (*string, bool)`

GetBackgroundColorOk returns a tuple with the BackgroundColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundColor

`func (o *PagesThemeRequestThemeResponsiveMobile) SetBackgroundColor(v string)`

SetBackgroundColor sets BackgroundColor field to given value.

### HasBackgroundColor

`func (o *PagesThemeRequestThemeResponsiveMobile) HasBackgroundColor() bool`

HasBackgroundColor returns a boolean if a field has been set.

### SetBackgroundColorNil

`func (o *PagesThemeRequestThemeResponsiveMobile) SetBackgroundColorNil(b bool)`

 SetBackgroundColorNil sets the value for BackgroundColor to be an explicit nil

### UnsetBackgroundColor
`func (o *PagesThemeRequestThemeResponsiveMobile) UnsetBackgroundColor()`

UnsetBackgroundColor ensures that no value is present for BackgroundColor, not even an explicit nil
### GetBackgroundImageUrl

`func (o *PagesThemeRequestThemeResponsiveMobile) GetBackgroundImageUrl() string`

GetBackgroundImageUrl returns the BackgroundImageUrl field if non-nil, zero value otherwise.

### GetBackgroundImageUrlOk

`func (o *PagesThemeRequestThemeResponsiveMobile) GetBackgroundImageUrlOk() (*string, bool)`

GetBackgroundImageUrlOk returns a tuple with the BackgroundImageUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundImageUrl

`func (o *PagesThemeRequestThemeResponsiveMobile) SetBackgroundImageUrl(v string)`

SetBackgroundImageUrl sets BackgroundImageUrl field to given value.

### HasBackgroundImageUrl

`func (o *PagesThemeRequestThemeResponsiveMobile) HasBackgroundImageUrl() bool`

HasBackgroundImageUrl returns a boolean if a field has been set.

### SetBackgroundImageUrlNil

`func (o *PagesThemeRequestThemeResponsiveMobile) SetBackgroundImageUrlNil(b bool)`

 SetBackgroundImageUrlNil sets the value for BackgroundImageUrl to be an explicit nil

### UnsetBackgroundImageUrl
`func (o *PagesThemeRequestThemeResponsiveMobile) UnsetBackgroundImageUrl()`

UnsetBackgroundImageUrl ensures that no value is present for BackgroundImageUrl, not even an explicit nil
### GetBackgroundVideoUrl

`func (o *PagesThemeRequestThemeResponsiveMobile) GetBackgroundVideoUrl() string`

GetBackgroundVideoUrl returns the BackgroundVideoUrl field if non-nil, zero value otherwise.

### GetBackgroundVideoUrlOk

`func (o *PagesThemeRequestThemeResponsiveMobile) GetBackgroundVideoUrlOk() (*string, bool)`

GetBackgroundVideoUrlOk returns a tuple with the BackgroundVideoUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundVideoUrl

`func (o *PagesThemeRequestThemeResponsiveMobile) SetBackgroundVideoUrl(v string)`

SetBackgroundVideoUrl sets BackgroundVideoUrl field to given value.

### HasBackgroundVideoUrl

`func (o *PagesThemeRequestThemeResponsiveMobile) HasBackgroundVideoUrl() bool`

HasBackgroundVideoUrl returns a boolean if a field has been set.

### SetBackgroundVideoUrlNil

`func (o *PagesThemeRequestThemeResponsiveMobile) SetBackgroundVideoUrlNil(b bool)`

 SetBackgroundVideoUrlNil sets the value for BackgroundVideoUrl to be an explicit nil

### UnsetBackgroundVideoUrl
`func (o *PagesThemeRequestThemeResponsiveMobile) UnsetBackgroundVideoUrl()`

UnsetBackgroundVideoUrl ensures that no value is present for BackgroundVideoUrl, not even an explicit nil
### GetBackgroundConfig

`func (o *PagesThemeRequestThemeResponsiveMobile) GetBackgroundConfig() map[string]interface{}`

GetBackgroundConfig returns the BackgroundConfig field if non-nil, zero value otherwise.

### GetBackgroundConfigOk

`func (o *PagesThemeRequestThemeResponsiveMobile) GetBackgroundConfigOk() (*map[string]interface{}, bool)`

GetBackgroundConfigOk returns a tuple with the BackgroundConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundConfig

`func (o *PagesThemeRequestThemeResponsiveMobile) SetBackgroundConfig(v map[string]interface{})`

SetBackgroundConfig sets BackgroundConfig field to given value.

### HasBackgroundConfig

`func (o *PagesThemeRequestThemeResponsiveMobile) HasBackgroundConfig() bool`

HasBackgroundConfig returns a boolean if a field has been set.

### GetTypography

`func (o *PagesThemeRequestThemeResponsiveMobile) GetTypography() PagesThemeRequestThemeResponsiveMobileTypography`

GetTypography returns the Typography field if non-nil, zero value otherwise.

### GetTypographyOk

`func (o *PagesThemeRequestThemeResponsiveMobile) GetTypographyOk() (*PagesThemeRequestThemeResponsiveMobileTypography, bool)`

GetTypographyOk returns a tuple with the Typography field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTypography

`func (o *PagesThemeRequestThemeResponsiveMobile) SetTypography(v PagesThemeRequestThemeResponsiveMobileTypography)`

SetTypography sets Typography field to given value.

### HasTypography

`func (o *PagesThemeRequestThemeResponsiveMobile) HasTypography() bool`

HasTypography returns a boolean if a field has been set.

### GetMaxWidth

`func (o *PagesThemeRequestThemeResponsiveMobile) GetMaxWidth() int32`

GetMaxWidth returns the MaxWidth field if non-nil, zero value otherwise.

### GetMaxWidthOk

`func (o *PagesThemeRequestThemeResponsiveMobile) GetMaxWidthOk() (*int32, bool)`

GetMaxWidthOk returns a tuple with the MaxWidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxWidth

`func (o *PagesThemeRequestThemeResponsiveMobile) SetMaxWidth(v int32)`

SetMaxWidth sets MaxWidth field to given value.

### HasMaxWidth

`func (o *PagesThemeRequestThemeResponsiveMobile) HasMaxWidth() bool`

HasMaxWidth returns a boolean if a field has been set.

### GetComponents

`func (o *PagesThemeRequestThemeResponsiveMobile) GetComponents() PagesThemeRequestThemeResponsiveMobileComponents`

GetComponents returns the Components field if non-nil, zero value otherwise.

### GetComponentsOk

`func (o *PagesThemeRequestThemeResponsiveMobile) GetComponentsOk() (*PagesThemeRequestThemeResponsiveMobileComponents, bool)`

GetComponentsOk returns a tuple with the Components field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponents

`func (o *PagesThemeRequestThemeResponsiveMobile) SetComponents(v PagesThemeRequestThemeResponsiveMobileComponents)`

SetComponents sets Components field to given value.

### HasComponents

`func (o *PagesThemeRequestThemeResponsiveMobile) HasComponents() bool`

HasComponents returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


