# ThemesImportRequestDocument

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Format** | **interface{}** |  | 
**Version** | **interface{}** |  | 
**Name** | Pointer to **string** |  | [optional] 
**ExportedAt** | Pointer to **time.Time** |  | [optional] 
**Theme** | [**PagesThemeRequestTheme**](PagesThemeRequestTheme.md) |  | 
**Blocks** | Pointer to [**[]ThemesImportRequestDocumentBlocksInner**](ThemesImportRequestDocumentBlocksInner.md) |  | [optional] 
**Translations** | Pointer to [**[]DraftsSaveRequestTranslationsInner**](DraftsSaveRequestTranslationsInner.md) | Name, bio and SEO per language; block text travels on each block’s locales. | [optional] 

## Methods

### NewThemesImportRequestDocument

`func NewThemesImportRequestDocument(format interface{}, version interface{}, theme PagesThemeRequestTheme, ) *ThemesImportRequestDocument`

NewThemesImportRequestDocument instantiates a new ThemesImportRequestDocument object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewThemesImportRequestDocumentWithDefaults

`func NewThemesImportRequestDocumentWithDefaults() *ThemesImportRequestDocument`

NewThemesImportRequestDocumentWithDefaults instantiates a new ThemesImportRequestDocument object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFormat

`func (o *ThemesImportRequestDocument) GetFormat() interface{}`

GetFormat returns the Format field if non-nil, zero value otherwise.

### GetFormatOk

`func (o *ThemesImportRequestDocument) GetFormatOk() (*interface{}, bool)`

GetFormatOk returns a tuple with the Format field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormat

`func (o *ThemesImportRequestDocument) SetFormat(v interface{})`

SetFormat sets Format field to given value.


### SetFormatNil

`func (o *ThemesImportRequestDocument) SetFormatNil(b bool)`

 SetFormatNil sets the value for Format to be an explicit nil

### UnsetFormat
`func (o *ThemesImportRequestDocument) UnsetFormat()`

UnsetFormat ensures that no value is present for Format, not even an explicit nil
### GetVersion

`func (o *ThemesImportRequestDocument) GetVersion() interface{}`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *ThemesImportRequestDocument) GetVersionOk() (*interface{}, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *ThemesImportRequestDocument) SetVersion(v interface{})`

SetVersion sets Version field to given value.


### SetVersionNil

`func (o *ThemesImportRequestDocument) SetVersionNil(b bool)`

 SetVersionNil sets the value for Version to be an explicit nil

### UnsetVersion
`func (o *ThemesImportRequestDocument) UnsetVersion()`

UnsetVersion ensures that no value is present for Version, not even an explicit nil
### GetName

`func (o *ThemesImportRequestDocument) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ThemesImportRequestDocument) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ThemesImportRequestDocument) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ThemesImportRequestDocument) HasName() bool`

HasName returns a boolean if a field has been set.

### GetExportedAt

`func (o *ThemesImportRequestDocument) GetExportedAt() time.Time`

GetExportedAt returns the ExportedAt field if non-nil, zero value otherwise.

### GetExportedAtOk

`func (o *ThemesImportRequestDocument) GetExportedAtOk() (*time.Time, bool)`

GetExportedAtOk returns a tuple with the ExportedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExportedAt

`func (o *ThemesImportRequestDocument) SetExportedAt(v time.Time)`

SetExportedAt sets ExportedAt field to given value.

### HasExportedAt

`func (o *ThemesImportRequestDocument) HasExportedAt() bool`

HasExportedAt returns a boolean if a field has been set.

### GetTheme

`func (o *ThemesImportRequestDocument) GetTheme() PagesThemeRequestTheme`

GetTheme returns the Theme field if non-nil, zero value otherwise.

### GetThemeOk

`func (o *ThemesImportRequestDocument) GetThemeOk() (*PagesThemeRequestTheme, bool)`

GetThemeOk returns a tuple with the Theme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTheme

`func (o *ThemesImportRequestDocument) SetTheme(v PagesThemeRequestTheme)`

SetTheme sets Theme field to given value.


### GetBlocks

`func (o *ThemesImportRequestDocument) GetBlocks() []ThemesImportRequestDocumentBlocksInner`

GetBlocks returns the Blocks field if non-nil, zero value otherwise.

### GetBlocksOk

`func (o *ThemesImportRequestDocument) GetBlocksOk() (*[]ThemesImportRequestDocumentBlocksInner, bool)`

GetBlocksOk returns a tuple with the Blocks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlocks

`func (o *ThemesImportRequestDocument) SetBlocks(v []ThemesImportRequestDocumentBlocksInner)`

SetBlocks sets Blocks field to given value.

### HasBlocks

`func (o *ThemesImportRequestDocument) HasBlocks() bool`

HasBlocks returns a boolean if a field has been set.

### GetTranslations

`func (o *ThemesImportRequestDocument) GetTranslations() []DraftsSaveRequestTranslationsInner`

GetTranslations returns the Translations field if non-nil, zero value otherwise.

### GetTranslationsOk

`func (o *ThemesImportRequestDocument) GetTranslationsOk() (*[]DraftsSaveRequestTranslationsInner, bool)`

GetTranslationsOk returns a tuple with the Translations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranslations

`func (o *ThemesImportRequestDocument) SetTranslations(v []DraftsSaveRequestTranslationsInner)`

SetTranslations sets Translations field to given value.

### HasTranslations

`func (o *ThemesImportRequestDocument) HasTranslations() bool`

HasTranslations returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


