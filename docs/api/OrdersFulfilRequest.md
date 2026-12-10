# OrdersFulfilRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TrackingNumber** | Pointer to **string** |  | [optional] 
**Carrier** | Pointer to **string** | e.g. \&quot;USPS\&quot;, \&quot;Royal Mail\&quot;. | [optional] 
**TrackingUrl** | Pointer to **string** |  | [optional] 
**NotifyBuyer** | Pointer to **bool** | Email the buyer that it shipped, with the tracking. Never sent for a test order. | [optional] 

## Methods

### NewOrdersFulfilRequest

`func NewOrdersFulfilRequest() *OrdersFulfilRequest`

NewOrdersFulfilRequest instantiates a new OrdersFulfilRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrdersFulfilRequestWithDefaults

`func NewOrdersFulfilRequestWithDefaults() *OrdersFulfilRequest`

NewOrdersFulfilRequestWithDefaults instantiates a new OrdersFulfilRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTrackingNumber

`func (o *OrdersFulfilRequest) GetTrackingNumber() string`

GetTrackingNumber returns the TrackingNumber field if non-nil, zero value otherwise.

### GetTrackingNumberOk

`func (o *OrdersFulfilRequest) GetTrackingNumberOk() (*string, bool)`

GetTrackingNumberOk returns a tuple with the TrackingNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrackingNumber

`func (o *OrdersFulfilRequest) SetTrackingNumber(v string)`

SetTrackingNumber sets TrackingNumber field to given value.

### HasTrackingNumber

`func (o *OrdersFulfilRequest) HasTrackingNumber() bool`

HasTrackingNumber returns a boolean if a field has been set.

### GetCarrier

`func (o *OrdersFulfilRequest) GetCarrier() string`

GetCarrier returns the Carrier field if non-nil, zero value otherwise.

### GetCarrierOk

`func (o *OrdersFulfilRequest) GetCarrierOk() (*string, bool)`

GetCarrierOk returns a tuple with the Carrier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCarrier

`func (o *OrdersFulfilRequest) SetCarrier(v string)`

SetCarrier sets Carrier field to given value.

### HasCarrier

`func (o *OrdersFulfilRequest) HasCarrier() bool`

HasCarrier returns a boolean if a field has been set.

### GetTrackingUrl

`func (o *OrdersFulfilRequest) GetTrackingUrl() string`

GetTrackingUrl returns the TrackingUrl field if non-nil, zero value otherwise.

### GetTrackingUrlOk

`func (o *OrdersFulfilRequest) GetTrackingUrlOk() (*string, bool)`

GetTrackingUrlOk returns a tuple with the TrackingUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrackingUrl

`func (o *OrdersFulfilRequest) SetTrackingUrl(v string)`

SetTrackingUrl sets TrackingUrl field to given value.

### HasTrackingUrl

`func (o *OrdersFulfilRequest) HasTrackingUrl() bool`

HasTrackingUrl returns a boolean if a field has been set.

### GetNotifyBuyer

`func (o *OrdersFulfilRequest) GetNotifyBuyer() bool`

GetNotifyBuyer returns the NotifyBuyer field if non-nil, zero value otherwise.

### GetNotifyBuyerOk

`func (o *OrdersFulfilRequest) GetNotifyBuyerOk() (*bool, bool)`

GetNotifyBuyerOk returns a tuple with the NotifyBuyer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifyBuyer

`func (o *OrdersFulfilRequest) SetNotifyBuyer(v bool)`

SetNotifyBuyer sets NotifyBuyer field to given value.

### HasNotifyBuyer

`func (o *OrdersFulfilRequest) HasNotifyBuyer() bool`

HasNotifyBuyer returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


