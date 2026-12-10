# BlocksAudienceRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Countries** | **[]string** | ISO 3166 two-letter codes. | 
**Devices** | **[]string** |  | 

## Methods

### NewBlocksAudienceRequest

`func NewBlocksAudienceRequest(countries []string, devices []string, ) *BlocksAudienceRequest`

NewBlocksAudienceRequest instantiates a new BlocksAudienceRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksAudienceRequestWithDefaults

`func NewBlocksAudienceRequestWithDefaults() *BlocksAudienceRequest`

NewBlocksAudienceRequestWithDefaults instantiates a new BlocksAudienceRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCountries

`func (o *BlocksAudienceRequest) GetCountries() []string`

GetCountries returns the Countries field if non-nil, zero value otherwise.

### GetCountriesOk

`func (o *BlocksAudienceRequest) GetCountriesOk() (*[]string, bool)`

GetCountriesOk returns a tuple with the Countries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountries

`func (o *BlocksAudienceRequest) SetCountries(v []string)`

SetCountries sets Countries field to given value.


### GetDevices

`func (o *BlocksAudienceRequest) GetDevices() []string`

GetDevices returns the Devices field if non-nil, zero value otherwise.

### GetDevicesOk

`func (o *BlocksAudienceRequest) GetDevicesOk() (*[]string, bool)`

GetDevicesOk returns a tuple with the Devices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevices

`func (o *BlocksAudienceRequest) SetDevices(v []string)`

SetDevices sets Devices field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


