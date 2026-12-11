# MailConnectRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Channel** | **string** |  | 
**Kind** | **string** | A provider kind from GET /mail/providers. | 
**Values** | **map[string]string** | The kind’s credentialFields; passed straight to the provider gateway and never stored. | 

## Methods

### NewMailConnectRequest

`func NewMailConnectRequest(channel string, kind string, values map[string]string, ) *MailConnectRequest`

NewMailConnectRequest instantiates a new MailConnectRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMailConnectRequestWithDefaults

`func NewMailConnectRequestWithDefaults() *MailConnectRequest`

NewMailConnectRequestWithDefaults instantiates a new MailConnectRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannel

`func (o *MailConnectRequest) GetChannel() string`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *MailConnectRequest) GetChannelOk() (*string, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *MailConnectRequest) SetChannel(v string)`

SetChannel sets Channel field to given value.


### GetKind

`func (o *MailConnectRequest) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *MailConnectRequest) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *MailConnectRequest) SetKind(v string)`

SetKind sets Kind field to given value.


### GetValues

`func (o *MailConnectRequest) GetValues() map[string]string`

GetValues returns the Values field if non-nil, zero value otherwise.

### GetValuesOk

`func (o *MailConnectRequest) GetValuesOk() (*map[string]string, bool)`

GetValuesOk returns a tuple with the Values field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValues

`func (o *MailConnectRequest) SetValues(v map[string]string)`

SetValues sets Values field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


