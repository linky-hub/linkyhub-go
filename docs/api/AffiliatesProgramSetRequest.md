# AffiliatesProgramSetRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CommissionPercent** | **int32** |  | 
**CookieDays** | **int32** | How long a click keeps counting. | 
**RequiresApproval** | **bool** | Approve each affiliate yourself, rather than anyone who applies. | 
**Terms** | Pointer to **string** |  | [optional] 
**IsActive** | **bool** |  | 

## Methods

### NewAffiliatesProgramSetRequest

`func NewAffiliatesProgramSetRequest(commissionPercent int32, cookieDays int32, requiresApproval bool, isActive bool, ) *AffiliatesProgramSetRequest`

NewAffiliatesProgramSetRequest instantiates a new AffiliatesProgramSetRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAffiliatesProgramSetRequestWithDefaults

`func NewAffiliatesProgramSetRequestWithDefaults() *AffiliatesProgramSetRequest`

NewAffiliatesProgramSetRequestWithDefaults instantiates a new AffiliatesProgramSetRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCommissionPercent

`func (o *AffiliatesProgramSetRequest) GetCommissionPercent() int32`

GetCommissionPercent returns the CommissionPercent field if non-nil, zero value otherwise.

### GetCommissionPercentOk

`func (o *AffiliatesProgramSetRequest) GetCommissionPercentOk() (*int32, bool)`

GetCommissionPercentOk returns a tuple with the CommissionPercent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionPercent

`func (o *AffiliatesProgramSetRequest) SetCommissionPercent(v int32)`

SetCommissionPercent sets CommissionPercent field to given value.


### GetCookieDays

`func (o *AffiliatesProgramSetRequest) GetCookieDays() int32`

GetCookieDays returns the CookieDays field if non-nil, zero value otherwise.

### GetCookieDaysOk

`func (o *AffiliatesProgramSetRequest) GetCookieDaysOk() (*int32, bool)`

GetCookieDaysOk returns a tuple with the CookieDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCookieDays

`func (o *AffiliatesProgramSetRequest) SetCookieDays(v int32)`

SetCookieDays sets CookieDays field to given value.


### GetRequiresApproval

`func (o *AffiliatesProgramSetRequest) GetRequiresApproval() bool`

GetRequiresApproval returns the RequiresApproval field if non-nil, zero value otherwise.

### GetRequiresApprovalOk

`func (o *AffiliatesProgramSetRequest) GetRequiresApprovalOk() (*bool, bool)`

GetRequiresApprovalOk returns a tuple with the RequiresApproval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequiresApproval

`func (o *AffiliatesProgramSetRequest) SetRequiresApproval(v bool)`

SetRequiresApproval sets RequiresApproval field to given value.


### GetTerms

`func (o *AffiliatesProgramSetRequest) GetTerms() string`

GetTerms returns the Terms field if non-nil, zero value otherwise.

### GetTermsOk

`func (o *AffiliatesProgramSetRequest) GetTermsOk() (*string, bool)`

GetTermsOk returns a tuple with the Terms field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTerms

`func (o *AffiliatesProgramSetRequest) SetTerms(v string)`

SetTerms sets Terms field to given value.

### HasTerms

`func (o *AffiliatesProgramSetRequest) HasTerms() bool`

HasTerms returns a boolean if a field has been set.

### GetIsActive

`func (o *AffiliatesProgramSetRequest) GetIsActive() bool`

GetIsActive returns the IsActive field if non-nil, zero value otherwise.

### GetIsActiveOk

`func (o *AffiliatesProgramSetRequest) GetIsActiveOk() (*bool, bool)`

GetIsActiveOk returns a tuple with the IsActive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsActive

`func (o *AffiliatesProgramSetRequest) SetIsActive(v bool)`

SetIsActive sets IsActive field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


