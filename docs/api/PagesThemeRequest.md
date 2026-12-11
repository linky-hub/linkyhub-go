# PagesThemeRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Theme** | [**PagesThemeRequestTheme**](PagesThemeRequestTheme.md) |  | 
**Draft** | Pointer to **bool** | Write the theme into the page’s draft instead of the live page; see drafts.publish. | [optional] 

## Methods

### NewPagesThemeRequest

`func NewPagesThemeRequest(theme PagesThemeRequestTheme, ) *PagesThemeRequest`

NewPagesThemeRequest instantiates a new PagesThemeRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesThemeRequestWithDefaults

`func NewPagesThemeRequestWithDefaults() *PagesThemeRequest`

NewPagesThemeRequestWithDefaults instantiates a new PagesThemeRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTheme

`func (o *PagesThemeRequest) GetTheme() PagesThemeRequestTheme`

GetTheme returns the Theme field if non-nil, zero value otherwise.

### GetThemeOk

`func (o *PagesThemeRequest) GetThemeOk() (*PagesThemeRequestTheme, bool)`

GetThemeOk returns a tuple with the Theme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTheme

`func (o *PagesThemeRequest) SetTheme(v PagesThemeRequestTheme)`

SetTheme sets Theme field to given value.


### GetDraft

`func (o *PagesThemeRequest) GetDraft() bool`

GetDraft returns the Draft field if non-nil, zero value otherwise.

### GetDraftOk

`func (o *PagesThemeRequest) GetDraftOk() (*bool, bool)`

GetDraftOk returns a tuple with the Draft field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDraft

`func (o *PagesThemeRequest) SetDraft(v bool)`

SetDraft sets Draft field to given value.

### HasDraft

`func (o *PagesThemeRequest) HasDraft() bool`

HasDraft returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


