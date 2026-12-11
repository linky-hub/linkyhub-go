# MailDomainSetRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FromAddress** | **string** | e.g. hello@yourdomain.com | 

## Methods

### NewMailDomainSetRequest

`func NewMailDomainSetRequest(fromAddress string, ) *MailDomainSetRequest`

NewMailDomainSetRequest instantiates a new MailDomainSetRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMailDomainSetRequestWithDefaults

`func NewMailDomainSetRequestWithDefaults() *MailDomainSetRequest`

NewMailDomainSetRequestWithDefaults instantiates a new MailDomainSetRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFromAddress

`func (o *MailDomainSetRequest) GetFromAddress() string`

GetFromAddress returns the FromAddress field if non-nil, zero value otherwise.

### GetFromAddressOk

`func (o *MailDomainSetRequest) GetFromAddressOk() (*string, bool)`

GetFromAddressOk returns a tuple with the FromAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromAddress

`func (o *MailDomainSetRequest) SetFromAddress(v string)`

SetFromAddress sets FromAddress field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


