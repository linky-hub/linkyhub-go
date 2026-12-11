# PagesApplyRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Spec** | [**PagesApplyRequestSpec**](PagesApplyRequestSpec.md) |  | 
**Prune** | Pointer to **bool** | Remove blocks that have no key. Default false: they are left alone and listed as unmanaged. | [optional] 
**PruneFields** | Pointer to **bool** | Clear block settings the live block has but the spec leaves out (default false: omitted settings are kept). null on a setting always clears it. | [optional] 
**AllowEmpty** | Pointer to **bool** | Allow new blocks whose required content is empty. | [optional] 
**Draft** | Pointer to **bool** | Compare with (plan) or write to (apply) the page’s draft instead of the live page. | [optional] 
**Publish** | Pointer to **bool** | Default true: publish the page if it is not live yet. Ignored with draft. | [optional] 

## Methods

### NewPagesApplyRequest

`func NewPagesApplyRequest(spec PagesApplyRequestSpec, ) *PagesApplyRequest`

NewPagesApplyRequest instantiates a new PagesApplyRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesApplyRequestWithDefaults

`func NewPagesApplyRequestWithDefaults() *PagesApplyRequest`

NewPagesApplyRequestWithDefaults instantiates a new PagesApplyRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSpec

`func (o *PagesApplyRequest) GetSpec() PagesApplyRequestSpec`

GetSpec returns the Spec field if non-nil, zero value otherwise.

### GetSpecOk

`func (o *PagesApplyRequest) GetSpecOk() (*PagesApplyRequestSpec, bool)`

GetSpecOk returns a tuple with the Spec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpec

`func (o *PagesApplyRequest) SetSpec(v PagesApplyRequestSpec)`

SetSpec sets Spec field to given value.


### GetPrune

`func (o *PagesApplyRequest) GetPrune() bool`

GetPrune returns the Prune field if non-nil, zero value otherwise.

### GetPruneOk

`func (o *PagesApplyRequest) GetPruneOk() (*bool, bool)`

GetPruneOk returns a tuple with the Prune field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrune

`func (o *PagesApplyRequest) SetPrune(v bool)`

SetPrune sets Prune field to given value.

### HasPrune

`func (o *PagesApplyRequest) HasPrune() bool`

HasPrune returns a boolean if a field has been set.

### GetPruneFields

`func (o *PagesApplyRequest) GetPruneFields() bool`

GetPruneFields returns the PruneFields field if non-nil, zero value otherwise.

### GetPruneFieldsOk

`func (o *PagesApplyRequest) GetPruneFieldsOk() (*bool, bool)`

GetPruneFieldsOk returns a tuple with the PruneFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPruneFields

`func (o *PagesApplyRequest) SetPruneFields(v bool)`

SetPruneFields sets PruneFields field to given value.

### HasPruneFields

`func (o *PagesApplyRequest) HasPruneFields() bool`

HasPruneFields returns a boolean if a field has been set.

### GetAllowEmpty

`func (o *PagesApplyRequest) GetAllowEmpty() bool`

GetAllowEmpty returns the AllowEmpty field if non-nil, zero value otherwise.

### GetAllowEmptyOk

`func (o *PagesApplyRequest) GetAllowEmptyOk() (*bool, bool)`

GetAllowEmptyOk returns a tuple with the AllowEmpty field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowEmpty

`func (o *PagesApplyRequest) SetAllowEmpty(v bool)`

SetAllowEmpty sets AllowEmpty field to given value.

### HasAllowEmpty

`func (o *PagesApplyRequest) HasAllowEmpty() bool`

HasAllowEmpty returns a boolean if a field has been set.

### GetDraft

`func (o *PagesApplyRequest) GetDraft() bool`

GetDraft returns the Draft field if non-nil, zero value otherwise.

### GetDraftOk

`func (o *PagesApplyRequest) GetDraftOk() (*bool, bool)`

GetDraftOk returns a tuple with the Draft field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDraft

`func (o *PagesApplyRequest) SetDraft(v bool)`

SetDraft sets Draft field to given value.

### HasDraft

`func (o *PagesApplyRequest) HasDraft() bool`

HasDraft returns a boolean if a field has been set.

### GetPublish

`func (o *PagesApplyRequest) GetPublish() bool`

GetPublish returns the Publish field if non-nil, zero value otherwise.

### GetPublishOk

`func (o *PagesApplyRequest) GetPublishOk() (*bool, bool)`

GetPublishOk returns a tuple with the Publish field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublish

`func (o *PagesApplyRequest) SetPublish(v bool)`

SetPublish sets Publish field to given value.

### HasPublish

`func (o *PagesApplyRequest) HasPublish() bool`

HasPublish returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


