# ThemesImportRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Document** | [**ThemesImportRequestDocument**](ThemesImportRequestDocument.md) |  | 
**IncludeBlocks** | Pointer to **bool** |  | [optional] 
**ToDraft** | Pointer to **bool** |  | [optional] 
**DryRun** | Pointer to **bool** | Validate only. | [optional] 

## Methods

### NewThemesImportRequest

`func NewThemesImportRequest(document ThemesImportRequestDocument, ) *ThemesImportRequest`

NewThemesImportRequest instantiates a new ThemesImportRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewThemesImportRequestWithDefaults

`func NewThemesImportRequestWithDefaults() *ThemesImportRequest`

NewThemesImportRequestWithDefaults instantiates a new ThemesImportRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDocument

`func (o *ThemesImportRequest) GetDocument() ThemesImportRequestDocument`

GetDocument returns the Document field if non-nil, zero value otherwise.

### GetDocumentOk

`func (o *ThemesImportRequest) GetDocumentOk() (*ThemesImportRequestDocument, bool)`

GetDocumentOk returns a tuple with the Document field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocument

`func (o *ThemesImportRequest) SetDocument(v ThemesImportRequestDocument)`

SetDocument sets Document field to given value.


### GetIncludeBlocks

`func (o *ThemesImportRequest) GetIncludeBlocks() bool`

GetIncludeBlocks returns the IncludeBlocks field if non-nil, zero value otherwise.

### GetIncludeBlocksOk

`func (o *ThemesImportRequest) GetIncludeBlocksOk() (*bool, bool)`

GetIncludeBlocksOk returns a tuple with the IncludeBlocks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeBlocks

`func (o *ThemesImportRequest) SetIncludeBlocks(v bool)`

SetIncludeBlocks sets IncludeBlocks field to given value.

### HasIncludeBlocks

`func (o *ThemesImportRequest) HasIncludeBlocks() bool`

HasIncludeBlocks returns a boolean if a field has been set.

### GetToDraft

`func (o *ThemesImportRequest) GetToDraft() bool`

GetToDraft returns the ToDraft field if non-nil, zero value otherwise.

### GetToDraftOk

`func (o *ThemesImportRequest) GetToDraftOk() (*bool, bool)`

GetToDraftOk returns a tuple with the ToDraft field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToDraft

`func (o *ThemesImportRequest) SetToDraft(v bool)`

SetToDraft sets ToDraft field to given value.

### HasToDraft

`func (o *ThemesImportRequest) HasToDraft() bool`

HasToDraft returns a boolean if a field has been set.

### GetDryRun

`func (o *ThemesImportRequest) GetDryRun() bool`

GetDryRun returns the DryRun field if non-nil, zero value otherwise.

### GetDryRunOk

`func (o *ThemesImportRequest) GetDryRunOk() (*bool, bool)`

GetDryRunOk returns a tuple with the DryRun field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDryRun

`func (o *ThemesImportRequest) SetDryRun(v bool)`

SetDryRun sets DryRun field to given value.

### HasDryRun

`func (o *ThemesImportRequest) HasDryRun() bool`

HasDryRun returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


