# DealsReplaceRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BrandName** | **string** |  | 
**ContactName** | Pointer to **string** |  | [optional] 
**ContactEmail** | Pointer to **string** |  | [optional] 
**BrandUrl** | Pointer to **string** |  | [optional] 
**ValueCents** | Pointer to **NullableInt32** |  | [optional] 
**Currency** | Pointer to **string** |  | [optional] 
**Deliverables** | Pointer to **[]string** | One entry per deliverable. | [optional] 
**DueAt** | Pointer to **NullableTime** |  | [optional] 
**Stage** | Pointer to **string** |  | [optional] 

## Methods

### NewDealsReplaceRequest

`func NewDealsReplaceRequest(brandName string, ) *DealsReplaceRequest`

NewDealsReplaceRequest instantiates a new DealsReplaceRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDealsReplaceRequestWithDefaults

`func NewDealsReplaceRequestWithDefaults() *DealsReplaceRequest`

NewDealsReplaceRequestWithDefaults instantiates a new DealsReplaceRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBrandName

`func (o *DealsReplaceRequest) GetBrandName() string`

GetBrandName returns the BrandName field if non-nil, zero value otherwise.

### GetBrandNameOk

`func (o *DealsReplaceRequest) GetBrandNameOk() (*string, bool)`

GetBrandNameOk returns a tuple with the BrandName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrandName

`func (o *DealsReplaceRequest) SetBrandName(v string)`

SetBrandName sets BrandName field to given value.


### GetContactName

`func (o *DealsReplaceRequest) GetContactName() string`

GetContactName returns the ContactName field if non-nil, zero value otherwise.

### GetContactNameOk

`func (o *DealsReplaceRequest) GetContactNameOk() (*string, bool)`

GetContactNameOk returns a tuple with the ContactName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContactName

`func (o *DealsReplaceRequest) SetContactName(v string)`

SetContactName sets ContactName field to given value.

### HasContactName

`func (o *DealsReplaceRequest) HasContactName() bool`

HasContactName returns a boolean if a field has been set.

### GetContactEmail

`func (o *DealsReplaceRequest) GetContactEmail() string`

GetContactEmail returns the ContactEmail field if non-nil, zero value otherwise.

### GetContactEmailOk

`func (o *DealsReplaceRequest) GetContactEmailOk() (*string, bool)`

GetContactEmailOk returns a tuple with the ContactEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContactEmail

`func (o *DealsReplaceRequest) SetContactEmail(v string)`

SetContactEmail sets ContactEmail field to given value.

### HasContactEmail

`func (o *DealsReplaceRequest) HasContactEmail() bool`

HasContactEmail returns a boolean if a field has been set.

### GetBrandUrl

`func (o *DealsReplaceRequest) GetBrandUrl() string`

GetBrandUrl returns the BrandUrl field if non-nil, zero value otherwise.

### GetBrandUrlOk

`func (o *DealsReplaceRequest) GetBrandUrlOk() (*string, bool)`

GetBrandUrlOk returns a tuple with the BrandUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrandUrl

`func (o *DealsReplaceRequest) SetBrandUrl(v string)`

SetBrandUrl sets BrandUrl field to given value.

### HasBrandUrl

`func (o *DealsReplaceRequest) HasBrandUrl() bool`

HasBrandUrl returns a boolean if a field has been set.

### GetValueCents

`func (o *DealsReplaceRequest) GetValueCents() int32`

GetValueCents returns the ValueCents field if non-nil, zero value otherwise.

### GetValueCentsOk

`func (o *DealsReplaceRequest) GetValueCentsOk() (*int32, bool)`

GetValueCentsOk returns a tuple with the ValueCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValueCents

`func (o *DealsReplaceRequest) SetValueCents(v int32)`

SetValueCents sets ValueCents field to given value.

### HasValueCents

`func (o *DealsReplaceRequest) HasValueCents() bool`

HasValueCents returns a boolean if a field has been set.

### SetValueCentsNil

`func (o *DealsReplaceRequest) SetValueCentsNil(b bool)`

 SetValueCentsNil sets the value for ValueCents to be an explicit nil

### UnsetValueCents
`func (o *DealsReplaceRequest) UnsetValueCents()`

UnsetValueCents ensures that no value is present for ValueCents, not even an explicit nil
### GetCurrency

`func (o *DealsReplaceRequest) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *DealsReplaceRequest) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *DealsReplaceRequest) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *DealsReplaceRequest) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetDeliverables

`func (o *DealsReplaceRequest) GetDeliverables() []string`

GetDeliverables returns the Deliverables field if non-nil, zero value otherwise.

### GetDeliverablesOk

`func (o *DealsReplaceRequest) GetDeliverablesOk() (*[]string, bool)`

GetDeliverablesOk returns a tuple with the Deliverables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeliverables

`func (o *DealsReplaceRequest) SetDeliverables(v []string)`

SetDeliverables sets Deliverables field to given value.

### HasDeliverables

`func (o *DealsReplaceRequest) HasDeliverables() bool`

HasDeliverables returns a boolean if a field has been set.

### GetDueAt

`func (o *DealsReplaceRequest) GetDueAt() time.Time`

GetDueAt returns the DueAt field if non-nil, zero value otherwise.

### GetDueAtOk

`func (o *DealsReplaceRequest) GetDueAtOk() (*time.Time, bool)`

GetDueAtOk returns a tuple with the DueAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDueAt

`func (o *DealsReplaceRequest) SetDueAt(v time.Time)`

SetDueAt sets DueAt field to given value.

### HasDueAt

`func (o *DealsReplaceRequest) HasDueAt() bool`

HasDueAt returns a boolean if a field has been set.

### SetDueAtNil

`func (o *DealsReplaceRequest) SetDueAtNil(b bool)`

 SetDueAtNil sets the value for DueAt to be an explicit nil

### UnsetDueAt
`func (o *DealsReplaceRequest) UnsetDueAt()`

UnsetDueAt ensures that no value is present for DueAt, not even an explicit nil
### GetStage

`func (o *DealsReplaceRequest) GetStage() string`

GetStage returns the Stage field if non-nil, zero value otherwise.

### GetStageOk

`func (o *DealsReplaceRequest) GetStageOk() (*string, bool)`

GetStageOk returns a tuple with the Stage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStage

`func (o *DealsReplaceRequest) SetStage(v string)`

SetStage sets Stage field to given value.

### HasStage

`func (o *DealsReplaceRequest) HasStage() bool`

HasStage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


