# DraftsSaveRequestBlocksInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | An existing block id to keep (with its clicks and product); omit for a new block. | [optional] 
**Key** | Pointer to **NullableString** | Stable name from a page spec; unique per page. | [optional] 
**Type** | **string** |  | 
**Settings** | Pointer to **map[string]interface{}** |  | [optional] 
**Style** | Pointer to [**DraftsSaveRequestBlocksInnerStyle**](DraftsSaveRequestBlocksInnerStyle.md) |  | [optional] 
**Hidden** | Pointer to **bool** |  | [optional] 
**Locales** | Pointer to **map[string]map[string]interface{}** | By language: this block’s translation override (text, swapped media, list items, _hidden). Omitted keeps what the live page has. | [optional] 

## Methods

### NewDraftsSaveRequestBlocksInner

`func NewDraftsSaveRequestBlocksInner(type_ string, ) *DraftsSaveRequestBlocksInner`

NewDraftsSaveRequestBlocksInner instantiates a new DraftsSaveRequestBlocksInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDraftsSaveRequestBlocksInnerWithDefaults

`func NewDraftsSaveRequestBlocksInnerWithDefaults() *DraftsSaveRequestBlocksInner`

NewDraftsSaveRequestBlocksInnerWithDefaults instantiates a new DraftsSaveRequestBlocksInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DraftsSaveRequestBlocksInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DraftsSaveRequestBlocksInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DraftsSaveRequestBlocksInner) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DraftsSaveRequestBlocksInner) HasId() bool`

HasId returns a boolean if a field has been set.

### GetKey

`func (o *DraftsSaveRequestBlocksInner) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *DraftsSaveRequestBlocksInner) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *DraftsSaveRequestBlocksInner) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *DraftsSaveRequestBlocksInner) HasKey() bool`

HasKey returns a boolean if a field has been set.

### SetKeyNil

`func (o *DraftsSaveRequestBlocksInner) SetKeyNil(b bool)`

 SetKeyNil sets the value for Key to be an explicit nil

### UnsetKey
`func (o *DraftsSaveRequestBlocksInner) UnsetKey()`

UnsetKey ensures that no value is present for Key, not even an explicit nil
### GetType

`func (o *DraftsSaveRequestBlocksInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DraftsSaveRequestBlocksInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DraftsSaveRequestBlocksInner) SetType(v string)`

SetType sets Type field to given value.


### GetSettings

`func (o *DraftsSaveRequestBlocksInner) GetSettings() map[string]interface{}`

GetSettings returns the Settings field if non-nil, zero value otherwise.

### GetSettingsOk

`func (o *DraftsSaveRequestBlocksInner) GetSettingsOk() (*map[string]interface{}, bool)`

GetSettingsOk returns a tuple with the Settings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSettings

`func (o *DraftsSaveRequestBlocksInner) SetSettings(v map[string]interface{})`

SetSettings sets Settings field to given value.

### HasSettings

`func (o *DraftsSaveRequestBlocksInner) HasSettings() bool`

HasSettings returns a boolean if a field has been set.

### GetStyle

`func (o *DraftsSaveRequestBlocksInner) GetStyle() DraftsSaveRequestBlocksInnerStyle`

GetStyle returns the Style field if non-nil, zero value otherwise.

### GetStyleOk

`func (o *DraftsSaveRequestBlocksInner) GetStyleOk() (*DraftsSaveRequestBlocksInnerStyle, bool)`

GetStyleOk returns a tuple with the Style field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStyle

`func (o *DraftsSaveRequestBlocksInner) SetStyle(v DraftsSaveRequestBlocksInnerStyle)`

SetStyle sets Style field to given value.

### HasStyle

`func (o *DraftsSaveRequestBlocksInner) HasStyle() bool`

HasStyle returns a boolean if a field has been set.

### GetHidden

`func (o *DraftsSaveRequestBlocksInner) GetHidden() bool`

GetHidden returns the Hidden field if non-nil, zero value otherwise.

### GetHiddenOk

`func (o *DraftsSaveRequestBlocksInner) GetHiddenOk() (*bool, bool)`

GetHiddenOk returns a tuple with the Hidden field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHidden

`func (o *DraftsSaveRequestBlocksInner) SetHidden(v bool)`

SetHidden sets Hidden field to given value.

### HasHidden

`func (o *DraftsSaveRequestBlocksInner) HasHidden() bool`

HasHidden returns a boolean if a field has been set.

### GetLocales

`func (o *DraftsSaveRequestBlocksInner) GetLocales() map[string]map[string]interface{}`

GetLocales returns the Locales field if non-nil, zero value otherwise.

### GetLocalesOk

`func (o *DraftsSaveRequestBlocksInner) GetLocalesOk() (*map[string]map[string]interface{}, bool)`

GetLocalesOk returns a tuple with the Locales field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocales

`func (o *DraftsSaveRequestBlocksInner) SetLocales(v map[string]map[string]interface{})`

SetLocales sets Locales field to given value.

### HasLocales

`func (o *DraftsSaveRequestBlocksInner) HasLocales() bool`

HasLocales returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


