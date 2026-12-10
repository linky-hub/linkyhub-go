# InvoicesReplaceRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientName** | **string** |  | 
**ClientEmail** | **string** |  | 
**ClientAddress** | Pointer to **string** |  | [optional] 
**LineItems** | [**[]InvoicesReplaceRequestLineItemsInner**](InvoicesReplaceRequestLineItemsInner.md) |  | 
**Currency** | Pointer to **string** |  | [optional] 
**TaxBasisPoints** | Pointer to **int32** | 20% is 2000. | [optional] 
**Notes** | Pointer to **string** |  | [optional] 
**DueAt** | Pointer to **NullableTime** |  | [optional] 

## Methods

### NewInvoicesReplaceRequest

`func NewInvoicesReplaceRequest(clientName string, clientEmail string, lineItems []InvoicesReplaceRequestLineItemsInner, ) *InvoicesReplaceRequest`

NewInvoicesReplaceRequest instantiates a new InvoicesReplaceRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInvoicesReplaceRequestWithDefaults

`func NewInvoicesReplaceRequestWithDefaults() *InvoicesReplaceRequest`

NewInvoicesReplaceRequestWithDefaults instantiates a new InvoicesReplaceRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientName

`func (o *InvoicesReplaceRequest) GetClientName() string`

GetClientName returns the ClientName field if non-nil, zero value otherwise.

### GetClientNameOk

`func (o *InvoicesReplaceRequest) GetClientNameOk() (*string, bool)`

GetClientNameOk returns a tuple with the ClientName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientName

`func (o *InvoicesReplaceRequest) SetClientName(v string)`

SetClientName sets ClientName field to given value.


### GetClientEmail

`func (o *InvoicesReplaceRequest) GetClientEmail() string`

GetClientEmail returns the ClientEmail field if non-nil, zero value otherwise.

### GetClientEmailOk

`func (o *InvoicesReplaceRequest) GetClientEmailOk() (*string, bool)`

GetClientEmailOk returns a tuple with the ClientEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientEmail

`func (o *InvoicesReplaceRequest) SetClientEmail(v string)`

SetClientEmail sets ClientEmail field to given value.


### GetClientAddress

`func (o *InvoicesReplaceRequest) GetClientAddress() string`

GetClientAddress returns the ClientAddress field if non-nil, zero value otherwise.

### GetClientAddressOk

`func (o *InvoicesReplaceRequest) GetClientAddressOk() (*string, bool)`

GetClientAddressOk returns a tuple with the ClientAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientAddress

`func (o *InvoicesReplaceRequest) SetClientAddress(v string)`

SetClientAddress sets ClientAddress field to given value.

### HasClientAddress

`func (o *InvoicesReplaceRequest) HasClientAddress() bool`

HasClientAddress returns a boolean if a field has been set.

### GetLineItems

`func (o *InvoicesReplaceRequest) GetLineItems() []InvoicesReplaceRequestLineItemsInner`

GetLineItems returns the LineItems field if non-nil, zero value otherwise.

### GetLineItemsOk

`func (o *InvoicesReplaceRequest) GetLineItemsOk() (*[]InvoicesReplaceRequestLineItemsInner, bool)`

GetLineItemsOk returns a tuple with the LineItems field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLineItems

`func (o *InvoicesReplaceRequest) SetLineItems(v []InvoicesReplaceRequestLineItemsInner)`

SetLineItems sets LineItems field to given value.


### GetCurrency

`func (o *InvoicesReplaceRequest) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *InvoicesReplaceRequest) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *InvoicesReplaceRequest) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *InvoicesReplaceRequest) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetTaxBasisPoints

`func (o *InvoicesReplaceRequest) GetTaxBasisPoints() int32`

GetTaxBasisPoints returns the TaxBasisPoints field if non-nil, zero value otherwise.

### GetTaxBasisPointsOk

`func (o *InvoicesReplaceRequest) GetTaxBasisPointsOk() (*int32, bool)`

GetTaxBasisPointsOk returns a tuple with the TaxBasisPoints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaxBasisPoints

`func (o *InvoicesReplaceRequest) SetTaxBasisPoints(v int32)`

SetTaxBasisPoints sets TaxBasisPoints field to given value.

### HasTaxBasisPoints

`func (o *InvoicesReplaceRequest) HasTaxBasisPoints() bool`

HasTaxBasisPoints returns a boolean if a field has been set.

### GetNotes

`func (o *InvoicesReplaceRequest) GetNotes() string`

GetNotes returns the Notes field if non-nil, zero value otherwise.

### GetNotesOk

`func (o *InvoicesReplaceRequest) GetNotesOk() (*string, bool)`

GetNotesOk returns a tuple with the Notes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotes

`func (o *InvoicesReplaceRequest) SetNotes(v string)`

SetNotes sets Notes field to given value.

### HasNotes

`func (o *InvoicesReplaceRequest) HasNotes() bool`

HasNotes returns a boolean if a field has been set.

### GetDueAt

`func (o *InvoicesReplaceRequest) GetDueAt() time.Time`

GetDueAt returns the DueAt field if non-nil, zero value otherwise.

### GetDueAtOk

`func (o *InvoicesReplaceRequest) GetDueAtOk() (*time.Time, bool)`

GetDueAtOk returns a tuple with the DueAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDueAt

`func (o *InvoicesReplaceRequest) SetDueAt(v time.Time)`

SetDueAt sets DueAt field to given value.

### HasDueAt

`func (o *InvoicesReplaceRequest) HasDueAt() bool`

HasDueAt returns a boolean if a field has been set.

### SetDueAtNil

`func (o *InvoicesReplaceRequest) SetDueAtNil(b bool)`

 SetDueAtNil sets the value for DueAt to be an explicit nil

### UnsetDueAt
`func (o *InvoicesReplaceRequest) UnsetDueAt()`

UnsetDueAt ensures that no value is present for DueAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


