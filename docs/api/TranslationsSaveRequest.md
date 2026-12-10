# TranslationsSaveRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProfileOverrides** | Pointer to [**TranslationsSaveRequestProfileOverrides**](TranslationsSaveRequestProfileOverrides.md) |  | [optional] 
**BlockOverrides** | Pointer to **map[string]map[string]interface{}** | By block id: translated values for the keys translations.list names. | [optional] 
**SeoTitle** | Pointer to **NullableString** |  | [optional] 
**SeoDescription** | Pointer to **NullableString** |  | [optional] 
**IsPublished** | Pointer to **bool** |  | [optional] 

## Methods

### NewTranslationsSaveRequest

`func NewTranslationsSaveRequest() *TranslationsSaveRequest`

NewTranslationsSaveRequest instantiates a new TranslationsSaveRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTranslationsSaveRequestWithDefaults

`func NewTranslationsSaveRequestWithDefaults() *TranslationsSaveRequest`

NewTranslationsSaveRequestWithDefaults instantiates a new TranslationsSaveRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProfileOverrides

`func (o *TranslationsSaveRequest) GetProfileOverrides() TranslationsSaveRequestProfileOverrides`

GetProfileOverrides returns the ProfileOverrides field if non-nil, zero value otherwise.

### GetProfileOverridesOk

`func (o *TranslationsSaveRequest) GetProfileOverridesOk() (*TranslationsSaveRequestProfileOverrides, bool)`

GetProfileOverridesOk returns a tuple with the ProfileOverrides field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfileOverrides

`func (o *TranslationsSaveRequest) SetProfileOverrides(v TranslationsSaveRequestProfileOverrides)`

SetProfileOverrides sets ProfileOverrides field to given value.

### HasProfileOverrides

`func (o *TranslationsSaveRequest) HasProfileOverrides() bool`

HasProfileOverrides returns a boolean if a field has been set.

### GetBlockOverrides

`func (o *TranslationsSaveRequest) GetBlockOverrides() map[string]map[string]interface{}`

GetBlockOverrides returns the BlockOverrides field if non-nil, zero value otherwise.

### GetBlockOverridesOk

`func (o *TranslationsSaveRequest) GetBlockOverridesOk() (*map[string]map[string]interface{}, bool)`

GetBlockOverridesOk returns a tuple with the BlockOverrides field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockOverrides

`func (o *TranslationsSaveRequest) SetBlockOverrides(v map[string]map[string]interface{})`

SetBlockOverrides sets BlockOverrides field to given value.

### HasBlockOverrides

`func (o *TranslationsSaveRequest) HasBlockOverrides() bool`

HasBlockOverrides returns a boolean if a field has been set.

### GetSeoTitle

`func (o *TranslationsSaveRequest) GetSeoTitle() string`

GetSeoTitle returns the SeoTitle field if non-nil, zero value otherwise.

### GetSeoTitleOk

`func (o *TranslationsSaveRequest) GetSeoTitleOk() (*string, bool)`

GetSeoTitleOk returns a tuple with the SeoTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeoTitle

`func (o *TranslationsSaveRequest) SetSeoTitle(v string)`

SetSeoTitle sets SeoTitle field to given value.

### HasSeoTitle

`func (o *TranslationsSaveRequest) HasSeoTitle() bool`

HasSeoTitle returns a boolean if a field has been set.

### SetSeoTitleNil

`func (o *TranslationsSaveRequest) SetSeoTitleNil(b bool)`

 SetSeoTitleNil sets the value for SeoTitle to be an explicit nil

### UnsetSeoTitle
`func (o *TranslationsSaveRequest) UnsetSeoTitle()`

UnsetSeoTitle ensures that no value is present for SeoTitle, not even an explicit nil
### GetSeoDescription

`func (o *TranslationsSaveRequest) GetSeoDescription() string`

GetSeoDescription returns the SeoDescription field if non-nil, zero value otherwise.

### GetSeoDescriptionOk

`func (o *TranslationsSaveRequest) GetSeoDescriptionOk() (*string, bool)`

GetSeoDescriptionOk returns a tuple with the SeoDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeoDescription

`func (o *TranslationsSaveRequest) SetSeoDescription(v string)`

SetSeoDescription sets SeoDescription field to given value.

### HasSeoDescription

`func (o *TranslationsSaveRequest) HasSeoDescription() bool`

HasSeoDescription returns a boolean if a field has been set.

### SetSeoDescriptionNil

`func (o *TranslationsSaveRequest) SetSeoDescriptionNil(b bool)`

 SetSeoDescriptionNil sets the value for SeoDescription to be an explicit nil

### UnsetSeoDescription
`func (o *TranslationsSaveRequest) UnsetSeoDescription()`

UnsetSeoDescription ensures that no value is present for SeoDescription, not even an explicit nil
### GetIsPublished

`func (o *TranslationsSaveRequest) GetIsPublished() bool`

GetIsPublished returns the IsPublished field if non-nil, zero value otherwise.

### GetIsPublishedOk

`func (o *TranslationsSaveRequest) GetIsPublishedOk() (*bool, bool)`

GetIsPublishedOk returns a tuple with the IsPublished field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPublished

`func (o *TranslationsSaveRequest) SetIsPublished(v bool)`

SetIsPublished sets IsPublished field to given value.

### HasIsPublished

`func (o *TranslationsSaveRequest) HasIsPublished() bool`

HasIsPublished returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


