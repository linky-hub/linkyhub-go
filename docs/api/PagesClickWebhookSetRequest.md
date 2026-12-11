# PagesClickWebhookSetRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **NullableString** | Public https URL, or null to remove. | 
**Secret** | Pointer to **string** | Omit to keep the current one (or generate one for a new webhook). | [optional] 

## Methods

### NewPagesClickWebhookSetRequest

`func NewPagesClickWebhookSetRequest(url NullableString, ) *PagesClickWebhookSetRequest`

NewPagesClickWebhookSetRequest instantiates a new PagesClickWebhookSetRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesClickWebhookSetRequestWithDefaults

`func NewPagesClickWebhookSetRequestWithDefaults() *PagesClickWebhookSetRequest`

NewPagesClickWebhookSetRequestWithDefaults instantiates a new PagesClickWebhookSetRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *PagesClickWebhookSetRequest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *PagesClickWebhookSetRequest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *PagesClickWebhookSetRequest) SetUrl(v string)`

SetUrl sets Url field to given value.


### SetUrlNil

`func (o *PagesClickWebhookSetRequest) SetUrlNil(b bool)`

 SetUrlNil sets the value for Url to be an explicit nil

### UnsetUrl
`func (o *PagesClickWebhookSetRequest) UnsetUrl()`

UnsetUrl ensures that no value is present for Url, not even an explicit nil
### GetSecret

`func (o *PagesClickWebhookSetRequest) GetSecret() string`

GetSecret returns the Secret field if non-nil, zero value otherwise.

### GetSecretOk

`func (o *PagesClickWebhookSetRequest) GetSecretOk() (*string, bool)`

GetSecretOk returns a tuple with the Secret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecret

`func (o *PagesClickWebhookSetRequest) SetSecret(v string)`

SetSecret sets Secret field to given value.

### HasSecret

`func (o *PagesClickWebhookSetRequest) HasSecret() bool`

HasSecret returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


