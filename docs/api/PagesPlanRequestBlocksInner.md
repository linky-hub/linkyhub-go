# PagesPlanRequestBlocksInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Key** | **string** | Stable name, unique on the page; how apply matches blocks. | 
**Type** | **string** | A block type, e.g. LINK; GET /block-types lists them. | 
**Settings** | Pointer to **map[string]interface{}** | The type’s settings. Omitted keeps an existing block’s settings (defaults for a new one); a setting set to null is cleared (back to its default). | [optional] 
**Style** | Pointer to [**PagesPlanRequestBlocksInnerStyle**](PagesPlanRequestBlocksInnerStyle.md) |  | [optional] 
**Visible** | Pointer to **bool** | Default true for a new block; omitted keeps an existing block’s visibility. | [optional] 
**Responsive** | Pointer to [**PagesPlanRequestBlocksInnerResponsive**](PagesPlanRequestBlocksInnerResponsive.md) |  | [optional] 
**Translations** | Pointer to **map[string]map[string]interface{}** | By language: this block’s translation override. Omitted keeps the stored translations. | [optional] 

## Methods

### NewPagesPlanRequestBlocksInner

`func NewPagesPlanRequestBlocksInner(key string, type_ string, ) *PagesPlanRequestBlocksInner`

NewPagesPlanRequestBlocksInner instantiates a new PagesPlanRequestBlocksInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesPlanRequestBlocksInnerWithDefaults

`func NewPagesPlanRequestBlocksInnerWithDefaults() *PagesPlanRequestBlocksInner`

NewPagesPlanRequestBlocksInnerWithDefaults instantiates a new PagesPlanRequestBlocksInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKey

`func (o *PagesPlanRequestBlocksInner) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *PagesPlanRequestBlocksInner) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *PagesPlanRequestBlocksInner) SetKey(v string)`

SetKey sets Key field to given value.


### GetType

`func (o *PagesPlanRequestBlocksInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PagesPlanRequestBlocksInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PagesPlanRequestBlocksInner) SetType(v string)`

SetType sets Type field to given value.


### GetSettings

`func (o *PagesPlanRequestBlocksInner) GetSettings() map[string]interface{}`

GetSettings returns the Settings field if non-nil, zero value otherwise.

### GetSettingsOk

`func (o *PagesPlanRequestBlocksInner) GetSettingsOk() (*map[string]interface{}, bool)`

GetSettingsOk returns a tuple with the Settings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSettings

`func (o *PagesPlanRequestBlocksInner) SetSettings(v map[string]interface{})`

SetSettings sets Settings field to given value.

### HasSettings

`func (o *PagesPlanRequestBlocksInner) HasSettings() bool`

HasSettings returns a boolean if a field has been set.

### GetStyle

`func (o *PagesPlanRequestBlocksInner) GetStyle() PagesPlanRequestBlocksInnerStyle`

GetStyle returns the Style field if non-nil, zero value otherwise.

### GetStyleOk

`func (o *PagesPlanRequestBlocksInner) GetStyleOk() (*PagesPlanRequestBlocksInnerStyle, bool)`

GetStyleOk returns a tuple with the Style field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStyle

`func (o *PagesPlanRequestBlocksInner) SetStyle(v PagesPlanRequestBlocksInnerStyle)`

SetStyle sets Style field to given value.

### HasStyle

`func (o *PagesPlanRequestBlocksInner) HasStyle() bool`

HasStyle returns a boolean if a field has been set.

### GetVisible

`func (o *PagesPlanRequestBlocksInner) GetVisible() bool`

GetVisible returns the Visible field if non-nil, zero value otherwise.

### GetVisibleOk

`func (o *PagesPlanRequestBlocksInner) GetVisibleOk() (*bool, bool)`

GetVisibleOk returns a tuple with the Visible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisible

`func (o *PagesPlanRequestBlocksInner) SetVisible(v bool)`

SetVisible sets Visible field to given value.

### HasVisible

`func (o *PagesPlanRequestBlocksInner) HasVisible() bool`

HasVisible returns a boolean if a field has been set.

### GetResponsive

`func (o *PagesPlanRequestBlocksInner) GetResponsive() PagesPlanRequestBlocksInnerResponsive`

GetResponsive returns the Responsive field if non-nil, zero value otherwise.

### GetResponsiveOk

`func (o *PagesPlanRequestBlocksInner) GetResponsiveOk() (*PagesPlanRequestBlocksInnerResponsive, bool)`

GetResponsiveOk returns a tuple with the Responsive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponsive

`func (o *PagesPlanRequestBlocksInner) SetResponsive(v PagesPlanRequestBlocksInnerResponsive)`

SetResponsive sets Responsive field to given value.

### HasResponsive

`func (o *PagesPlanRequestBlocksInner) HasResponsive() bool`

HasResponsive returns a boolean if a field has been set.

### GetTranslations

`func (o *PagesPlanRequestBlocksInner) GetTranslations() map[string]map[string]interface{}`

GetTranslations returns the Translations field if non-nil, zero value otherwise.

### GetTranslationsOk

`func (o *PagesPlanRequestBlocksInner) GetTranslationsOk() (*map[string]map[string]interface{}, bool)`

GetTranslationsOk returns a tuple with the Translations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranslations

`func (o *PagesPlanRequestBlocksInner) SetTranslations(v map[string]map[string]interface{})`

SetTranslations sets Translations field to given value.

### HasTranslations

`func (o *PagesPlanRequestBlocksInner) HasTranslations() bool`

HasTranslations returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


