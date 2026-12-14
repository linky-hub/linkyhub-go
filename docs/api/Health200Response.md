# Health200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | **string** |  | 
**ApiVersion** | Pointer to **string** |  | [optional] 
**UptimeSeconds** | Pointer to **float32** |  | [optional] 
**Checks** | Pointer to **map[string]interface{}** |  | [optional] 

## Methods

### NewHealth200Response

`func NewHealth200Response(status string, ) *Health200Response`

NewHealth200Response instantiates a new Health200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHealth200ResponseWithDefaults

`func NewHealth200ResponseWithDefaults() *Health200Response`

NewHealth200ResponseWithDefaults instantiates a new Health200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *Health200Response) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *Health200Response) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *Health200Response) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetApiVersion

`func (o *Health200Response) GetApiVersion() string`

GetApiVersion returns the ApiVersion field if non-nil, zero value otherwise.

### GetApiVersionOk

`func (o *Health200Response) GetApiVersionOk() (*string, bool)`

GetApiVersionOk returns a tuple with the ApiVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiVersion

`func (o *Health200Response) SetApiVersion(v string)`

SetApiVersion sets ApiVersion field to given value.

### HasApiVersion

`func (o *Health200Response) HasApiVersion() bool`

HasApiVersion returns a boolean if a field has been set.

### GetUptimeSeconds

`func (o *Health200Response) GetUptimeSeconds() float32`

GetUptimeSeconds returns the UptimeSeconds field if non-nil, zero value otherwise.

### GetUptimeSecondsOk

`func (o *Health200Response) GetUptimeSecondsOk() (*float32, bool)`

GetUptimeSecondsOk returns a tuple with the UptimeSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUptimeSeconds

`func (o *Health200Response) SetUptimeSeconds(v float32)`

SetUptimeSeconds sets UptimeSeconds field to given value.

### HasUptimeSeconds

`func (o *Health200Response) HasUptimeSeconds() bool`

HasUptimeSeconds returns a boolean if a field has been set.

### GetChecks

`func (o *Health200Response) GetChecks() map[string]interface{}`

GetChecks returns the Checks field if non-nil, zero value otherwise.

### GetChecksOk

`func (o *Health200Response) GetChecksOk() (*map[string]interface{}, bool)`

GetChecksOk returns a tuple with the Checks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChecks

`func (o *Health200Response) SetChecks(v map[string]interface{})`

SetChecks sets Checks field to given value.

### HasChecks

`func (o *Health200Response) HasChecks() bool`

HasChecks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


