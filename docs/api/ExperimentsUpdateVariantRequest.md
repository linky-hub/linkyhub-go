# ExperimentsUpdateVariantRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Settings** | **map[string]interface{}** | The full block settings; checked against the block type’s schema. | 
**Weight** | **int32** |  | 

## Methods

### NewExperimentsUpdateVariantRequest

`func NewExperimentsUpdateVariantRequest(settings map[string]interface{}, weight int32, ) *ExperimentsUpdateVariantRequest`

NewExperimentsUpdateVariantRequest instantiates a new ExperimentsUpdateVariantRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExperimentsUpdateVariantRequestWithDefaults

`func NewExperimentsUpdateVariantRequestWithDefaults() *ExperimentsUpdateVariantRequest`

NewExperimentsUpdateVariantRequestWithDefaults instantiates a new ExperimentsUpdateVariantRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSettings

`func (o *ExperimentsUpdateVariantRequest) GetSettings() map[string]interface{}`

GetSettings returns the Settings field if non-nil, zero value otherwise.

### GetSettingsOk

`func (o *ExperimentsUpdateVariantRequest) GetSettingsOk() (*map[string]interface{}, bool)`

GetSettingsOk returns a tuple with the Settings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSettings

`func (o *ExperimentsUpdateVariantRequest) SetSettings(v map[string]interface{})`

SetSettings sets Settings field to given value.


### GetWeight

`func (o *ExperimentsUpdateVariantRequest) GetWeight() int32`

GetWeight returns the Weight field if non-nil, zero value otherwise.

### GetWeightOk

`func (o *ExperimentsUpdateVariantRequest) GetWeightOk() (*int32, bool)`

GetWeightOk returns a tuple with the Weight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWeight

`func (o *ExperimentsUpdateVariantRequest) SetWeight(v int32)`

SetWeight sets Weight field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


