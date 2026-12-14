# BlocksCreateRequestStyleResponsiveStyleMobile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Padding** | Pointer to **int32** | Inner padding in px on this device. | [optional] 
**Align** | Pointer to **string** | Content alignment on this device. | [optional] 
**Radius** | Pointer to **int32** | Corner radius in px on this device. | [optional] 
**SpaceAbove** | Pointer to **int32** | Space above in px on this device; replaces the gap there. | [optional] 
**SpaceBelow** | Pointer to **int32** | Space below in px on this device; replaces the gap there. | [optional] 
**TextColor** | Pointer to **NullableString** | Use a colour like #4f46e5, #4f46e580 (with transparency), rgb(79 70 229 / 50%), hsl(243 75% 59%), oklch(0.51 0.23 277) or a name like white. | [optional] 
**BackgroundColor** | Pointer to **NullableString** | Use a colour like #4f46e5, #4f46e580 (with transparency), rgb(79 70 229 / 50%), hsl(243 75% 59%), oklch(0.51 0.23 277) or a name like white. | [optional] 

## Methods

### NewBlocksCreateRequestStyleResponsiveStyleMobile

`func NewBlocksCreateRequestStyleResponsiveStyleMobile() *BlocksCreateRequestStyleResponsiveStyleMobile`

NewBlocksCreateRequestStyleResponsiveStyleMobile instantiates a new BlocksCreateRequestStyleResponsiveStyleMobile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksCreateRequestStyleResponsiveStyleMobileWithDefaults

`func NewBlocksCreateRequestStyleResponsiveStyleMobileWithDefaults() *BlocksCreateRequestStyleResponsiveStyleMobile`

NewBlocksCreateRequestStyleResponsiveStyleMobileWithDefaults instantiates a new BlocksCreateRequestStyleResponsiveStyleMobile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPadding

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) GetPadding() int32`

GetPadding returns the Padding field if non-nil, zero value otherwise.

### GetPaddingOk

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) GetPaddingOk() (*int32, bool)`

GetPaddingOk returns a tuple with the Padding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPadding

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) SetPadding(v int32)`

SetPadding sets Padding field to given value.

### HasPadding

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) HasPadding() bool`

HasPadding returns a boolean if a field has been set.

### GetAlign

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) GetAlign() string`

GetAlign returns the Align field if non-nil, zero value otherwise.

### GetAlignOk

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) GetAlignOk() (*string, bool)`

GetAlignOk returns a tuple with the Align field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlign

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) SetAlign(v string)`

SetAlign sets Align field to given value.

### HasAlign

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) HasAlign() bool`

HasAlign returns a boolean if a field has been set.

### GetRadius

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) GetRadius() int32`

GetRadius returns the Radius field if non-nil, zero value otherwise.

### GetRadiusOk

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) GetRadiusOk() (*int32, bool)`

GetRadiusOk returns a tuple with the Radius field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRadius

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) SetRadius(v int32)`

SetRadius sets Radius field to given value.

### HasRadius

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) HasRadius() bool`

HasRadius returns a boolean if a field has been set.

### GetSpaceAbove

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) GetSpaceAbove() int32`

GetSpaceAbove returns the SpaceAbove field if non-nil, zero value otherwise.

### GetSpaceAboveOk

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) GetSpaceAboveOk() (*int32, bool)`

GetSpaceAboveOk returns a tuple with the SpaceAbove field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpaceAbove

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) SetSpaceAbove(v int32)`

SetSpaceAbove sets SpaceAbove field to given value.

### HasSpaceAbove

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) HasSpaceAbove() bool`

HasSpaceAbove returns a boolean if a field has been set.

### GetSpaceBelow

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) GetSpaceBelow() int32`

GetSpaceBelow returns the SpaceBelow field if non-nil, zero value otherwise.

### GetSpaceBelowOk

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) GetSpaceBelowOk() (*int32, bool)`

GetSpaceBelowOk returns a tuple with the SpaceBelow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpaceBelow

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) SetSpaceBelow(v int32)`

SetSpaceBelow sets SpaceBelow field to given value.

### HasSpaceBelow

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) HasSpaceBelow() bool`

HasSpaceBelow returns a boolean if a field has been set.

### GetTextColor

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) GetTextColor() string`

GetTextColor returns the TextColor field if non-nil, zero value otherwise.

### GetTextColorOk

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) GetTextColorOk() (*string, bool)`

GetTextColorOk returns a tuple with the TextColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTextColor

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) SetTextColor(v string)`

SetTextColor sets TextColor field to given value.

### HasTextColor

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) HasTextColor() bool`

HasTextColor returns a boolean if a field has been set.

### SetTextColorNil

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) SetTextColorNil(b bool)`

 SetTextColorNil sets the value for TextColor to be an explicit nil

### UnsetTextColor
`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) UnsetTextColor()`

UnsetTextColor ensures that no value is present for TextColor, not even an explicit nil
### GetBackgroundColor

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) GetBackgroundColor() string`

GetBackgroundColor returns the BackgroundColor field if non-nil, zero value otherwise.

### GetBackgroundColorOk

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) GetBackgroundColorOk() (*string, bool)`

GetBackgroundColorOk returns a tuple with the BackgroundColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundColor

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) SetBackgroundColor(v string)`

SetBackgroundColor sets BackgroundColor field to given value.

### HasBackgroundColor

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) HasBackgroundColor() bool`

HasBackgroundColor returns a boolean if a field has been set.

### SetBackgroundColorNil

`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) SetBackgroundColorNil(b bool)`

 SetBackgroundColorNil sets the value for BackgroundColor to be an explicit nil

### UnsetBackgroundColor
`func (o *BlocksCreateRequestStyleResponsiveStyleMobile) UnsetBackgroundColor()`

UnsetBackgroundColor ensures that no value is present for BackgroundColor, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


