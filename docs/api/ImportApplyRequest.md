# ImportApplyRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Links** | [**[]ImportApplyRequestLinksInner**](ImportApplyRequestLinksInner.md) |  | 
**ReplaceExisting** | **bool** |  | 

## Methods

### NewImportApplyRequest

`func NewImportApplyRequest(links []ImportApplyRequestLinksInner, replaceExisting bool, ) *ImportApplyRequest`

NewImportApplyRequest instantiates a new ImportApplyRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewImportApplyRequestWithDefaults

`func NewImportApplyRequestWithDefaults() *ImportApplyRequest`

NewImportApplyRequestWithDefaults instantiates a new ImportApplyRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLinks

`func (o *ImportApplyRequest) GetLinks() []ImportApplyRequestLinksInner`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ImportApplyRequest) GetLinksOk() (*[]ImportApplyRequestLinksInner, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ImportApplyRequest) SetLinks(v []ImportApplyRequestLinksInner)`

SetLinks sets Links field to given value.


### GetReplaceExisting

`func (o *ImportApplyRequest) GetReplaceExisting() bool`

GetReplaceExisting returns the ReplaceExisting field if non-nil, zero value otherwise.

### GetReplaceExistingOk

`func (o *ImportApplyRequest) GetReplaceExistingOk() (*bool, bool)`

GetReplaceExistingOk returns a tuple with the ReplaceExisting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplaceExisting

`func (o *ImportApplyRequest) SetReplaceExisting(v bool)`

SetReplaceExisting sets ReplaceExisting field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


