# PixelsSetRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PixelId** | **string** |  | 
**Extra** | Pointer to **map[string]string** | Provider fields (see pixels.list &#x60;fields&#x60;) and &#x60;category&#x60;: analytics | marketing. | [optional] 

## Methods

### NewPixelsSetRequest

`func NewPixelsSetRequest(pixelId string, ) *PixelsSetRequest`

NewPixelsSetRequest instantiates a new PixelsSetRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPixelsSetRequestWithDefaults

`func NewPixelsSetRequestWithDefaults() *PixelsSetRequest`

NewPixelsSetRequestWithDefaults instantiates a new PixelsSetRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPixelId

`func (o *PixelsSetRequest) GetPixelId() string`

GetPixelId returns the PixelId field if non-nil, zero value otherwise.

### GetPixelIdOk

`func (o *PixelsSetRequest) GetPixelIdOk() (*string, bool)`

GetPixelIdOk returns a tuple with the PixelId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPixelId

`func (o *PixelsSetRequest) SetPixelId(v string)`

SetPixelId sets PixelId field to given value.


### GetExtra

`func (o *PixelsSetRequest) GetExtra() map[string]string`

GetExtra returns the Extra field if non-nil, zero value otherwise.

### GetExtraOk

`func (o *PixelsSetRequest) GetExtraOk() (*map[string]string, bool)`

GetExtraOk returns a tuple with the Extra field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtra

`func (o *PixelsSetRequest) SetExtra(v map[string]string)`

SetExtra sets Extra field to given value.

### HasExtra

`func (o *PixelsSetRequest) HasExtra() bool`

HasExtra returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


