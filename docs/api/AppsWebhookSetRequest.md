# AppsWebhookSetRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** | https, on a public host. | 
**Events** | **[]string** |  | 

## Methods

### NewAppsWebhookSetRequest

`func NewAppsWebhookSetRequest(url string, events []string, ) *AppsWebhookSetRequest`

NewAppsWebhookSetRequest instantiates a new AppsWebhookSetRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAppsWebhookSetRequestWithDefaults

`func NewAppsWebhookSetRequestWithDefaults() *AppsWebhookSetRequest`

NewAppsWebhookSetRequestWithDefaults instantiates a new AppsWebhookSetRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *AppsWebhookSetRequest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *AppsWebhookSetRequest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *AppsWebhookSetRequest) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetEvents

`func (o *AppsWebhookSetRequest) GetEvents() []string`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *AppsWebhookSetRequest) GetEventsOk() (*[]string, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *AppsWebhookSetRequest) SetEvents(v []string)`

SetEvents sets Events field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


