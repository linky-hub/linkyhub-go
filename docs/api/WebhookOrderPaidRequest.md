# WebhookOrderPaidRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Also the webhook-id header; the same on every retry. | 
**Type** | **interface{}** |  | 
**Timestamp** | Pointer to **float32** |  | [optional] 
**Creator** | [**WebhookOrderPaidRequestCreator**](WebhookOrderPaidRequestCreator.md) |  | 
**Data** | **map[string]interface{}** |  | 

## Methods

### NewWebhookOrderPaidRequest

`func NewWebhookOrderPaidRequest(id string, type_ interface{}, creator WebhookOrderPaidRequestCreator, data map[string]interface{}, ) *WebhookOrderPaidRequest`

NewWebhookOrderPaidRequest instantiates a new WebhookOrderPaidRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWebhookOrderPaidRequestWithDefaults

`func NewWebhookOrderPaidRequestWithDefaults() *WebhookOrderPaidRequest`

NewWebhookOrderPaidRequestWithDefaults instantiates a new WebhookOrderPaidRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *WebhookOrderPaidRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *WebhookOrderPaidRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *WebhookOrderPaidRequest) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *WebhookOrderPaidRequest) GetType() interface{}`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *WebhookOrderPaidRequest) GetTypeOk() (*interface{}, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *WebhookOrderPaidRequest) SetType(v interface{})`

SetType sets Type field to given value.


### SetTypeNil

`func (o *WebhookOrderPaidRequest) SetTypeNil(b bool)`

 SetTypeNil sets the value for Type to be an explicit nil

### UnsetType
`func (o *WebhookOrderPaidRequest) UnsetType()`

UnsetType ensures that no value is present for Type, not even an explicit nil
### GetTimestamp

`func (o *WebhookOrderPaidRequest) GetTimestamp() float32`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *WebhookOrderPaidRequest) GetTimestampOk() (*float32, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *WebhookOrderPaidRequest) SetTimestamp(v float32)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *WebhookOrderPaidRequest) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.

### GetCreator

`func (o *WebhookOrderPaidRequest) GetCreator() WebhookOrderPaidRequestCreator`

GetCreator returns the Creator field if non-nil, zero value otherwise.

### GetCreatorOk

`func (o *WebhookOrderPaidRequest) GetCreatorOk() (*WebhookOrderPaidRequestCreator, bool)`

GetCreatorOk returns a tuple with the Creator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreator

`func (o *WebhookOrderPaidRequest) SetCreator(v WebhookOrderPaidRequestCreator)`

SetCreator sets Creator field to given value.


### GetData

`func (o *WebhookOrderPaidRequest) GetData() map[string]interface{}`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *WebhookOrderPaidRequest) GetDataOk() (*map[string]interface{}, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *WebhookOrderPaidRequest) SetData(v map[string]interface{})`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


