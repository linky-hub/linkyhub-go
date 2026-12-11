# ThemesImportRequestDocumentBlocksInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Key** | Pointer to **NullableString** | Stable name from a page spec; unique per page. | [optional] 
**Type** | **string** |  | 
**Settings** | Pointer to **map[string]interface{}** |  | [optional] 
**Style** | Pointer to [**DraftsSaveRequestBlocksInnerStyle**](DraftsSaveRequestBlocksInnerStyle.md) |  | [optional] 
**Hidden** | Pointer to **bool** |  | [optional] 
**Locales** | Pointer to **map[string]map[string]interface{}** | By language: this block’s translation override (text, swapped media, list items, _hidden). Omitted keeps what the live page has. | [optional] 

## Methods

### NewThemesImportRequestDocumentBlocksInner

`func NewThemesImportRequestDocumentBlocksInner(type_ string, ) *ThemesImportRequestDocumentBlocksInner`

NewThemesImportRequestDocumentBlocksInner instantiates a new ThemesImportRequestDocumentBlocksInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewThemesImportRequestDocumentBlocksInnerWithDefaults

`func NewThemesImportRequestDocumentBlocksInnerWithDefaults() *ThemesImportRequestDocumentBlocksInner`

NewThemesImportRequestDocumentBlocksInnerWithDefaults instantiates a new ThemesImportRequestDocumentBlocksInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKey

`func (o *ThemesImportRequestDocumentBlocksInner) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *ThemesImportRequestDocumentBlocksInner) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *ThemesImportRequestDocumentBlocksInner) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *ThemesImportRequestDocumentBlocksInner) HasKey() bool`

HasKey returns a boolean if a field has been set.

### SetKeyNil

`func (o *ThemesImportRequestDocumentBlocksInner) SetKeyNil(b bool)`

 SetKeyNil sets the value for Key to be an explicit nil

### UnsetKey
`func (o *ThemesImportRequestDocumentBlocksInner) UnsetKey()`

UnsetKey ensures that no value is present for Key, not even an explicit nil
### GetType

`func (o *ThemesImportRequestDocumentBlocksInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ThemesImportRequestDocumentBlocksInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ThemesImportRequestDocumentBlocksInner) SetType(v string)`

SetType sets Type field to given value.


### GetSettings

`func (o *ThemesImportRequestDocumentBlocksInner) GetSettings() map[string]interface{}`

GetSettings returns the Settings field if non-nil, zero value otherwise.

### GetSettingsOk

`func (o *ThemesImportRequestDocumentBlocksInner) GetSettingsOk() (*map[string]interface{}, bool)`

GetSettingsOk returns a tuple with the Settings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSettings

`func (o *ThemesImportRequestDocumentBlocksInner) SetSettings(v map[string]interface{})`

SetSettings sets Settings field to given value.

### HasSettings

`func (o *ThemesImportRequestDocumentBlocksInner) HasSettings() bool`

HasSettings returns a boolean if a field has been set.

### GetStyle

`func (o *ThemesImportRequestDocumentBlocksInner) GetStyle() DraftsSaveRequestBlocksInnerStyle`

GetStyle returns the Style field if non-nil, zero value otherwise.

### GetStyleOk

`func (o *ThemesImportRequestDocumentBlocksInner) GetStyleOk() (*DraftsSaveRequestBlocksInnerStyle, bool)`

GetStyleOk returns a tuple with the Style field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStyle

`func (o *ThemesImportRequestDocumentBlocksInner) SetStyle(v DraftsSaveRequestBlocksInnerStyle)`

SetStyle sets Style field to given value.

### HasStyle

`func (o *ThemesImportRequestDocumentBlocksInner) HasStyle() bool`

HasStyle returns a boolean if a field has been set.

### GetHidden

`func (o *ThemesImportRequestDocumentBlocksInner) GetHidden() bool`

GetHidden returns the Hidden field if non-nil, zero value otherwise.

### GetHiddenOk

`func (o *ThemesImportRequestDocumentBlocksInner) GetHiddenOk() (*bool, bool)`

GetHiddenOk returns a tuple with the Hidden field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHidden

`func (o *ThemesImportRequestDocumentBlocksInner) SetHidden(v bool)`

SetHidden sets Hidden field to given value.

### HasHidden

`func (o *ThemesImportRequestDocumentBlocksInner) HasHidden() bool`

HasHidden returns a boolean if a field has been set.

### GetLocales

`func (o *ThemesImportRequestDocumentBlocksInner) GetLocales() map[string]map[string]interface{}`

GetLocales returns the Locales field if non-nil, zero value otherwise.

### GetLocalesOk

`func (o *ThemesImportRequestDocumentBlocksInner) GetLocalesOk() (*map[string]map[string]interface{}, bool)`

GetLocalesOk returns a tuple with the Locales field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocales

`func (o *ThemesImportRequestDocumentBlocksInner) SetLocales(v map[string]map[string]interface{})`

SetLocales sets Locales field to given value.

### HasLocales

`func (o *ThemesImportRequestDocumentBlocksInner) HasLocales() bool`

HasLocales returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


