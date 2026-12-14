# ImportApplyRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Links** | [**[]ImportApplyRequestLinksInner**](ImportApplyRequestLinksInner.md) |  | 
**ReplaceExisting** | **bool** |  | 
**IncludeSocials** | Pointer to **bool** |  | [optional] 
**Socials** | Pointer to [**[]ImportApplyRequestSocialsInner**](ImportApplyRequestSocialsInner.md) |  | [optional] 
**IncludeTheme** | Pointer to **bool** |  | [optional] 
**Theme** | Pointer to [**ImportApplyRequestTheme**](ImportApplyRequestTheme.md) |  | [optional] 
**HideImportedLinks** | Pointer to **bool** |  | [optional] 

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


### GetIncludeSocials

`func (o *ImportApplyRequest) GetIncludeSocials() bool`

GetIncludeSocials returns the IncludeSocials field if non-nil, zero value otherwise.

### GetIncludeSocialsOk

`func (o *ImportApplyRequest) GetIncludeSocialsOk() (*bool, bool)`

GetIncludeSocialsOk returns a tuple with the IncludeSocials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeSocials

`func (o *ImportApplyRequest) SetIncludeSocials(v bool)`

SetIncludeSocials sets IncludeSocials field to given value.

### HasIncludeSocials

`func (o *ImportApplyRequest) HasIncludeSocials() bool`

HasIncludeSocials returns a boolean if a field has been set.

### GetSocials

`func (o *ImportApplyRequest) GetSocials() []ImportApplyRequestSocialsInner`

GetSocials returns the Socials field if non-nil, zero value otherwise.

### GetSocialsOk

`func (o *ImportApplyRequest) GetSocialsOk() (*[]ImportApplyRequestSocialsInner, bool)`

GetSocialsOk returns a tuple with the Socials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSocials

`func (o *ImportApplyRequest) SetSocials(v []ImportApplyRequestSocialsInner)`

SetSocials sets Socials field to given value.

### HasSocials

`func (o *ImportApplyRequest) HasSocials() bool`

HasSocials returns a boolean if a field has been set.

### GetIncludeTheme

`func (o *ImportApplyRequest) GetIncludeTheme() bool`

GetIncludeTheme returns the IncludeTheme field if non-nil, zero value otherwise.

### GetIncludeThemeOk

`func (o *ImportApplyRequest) GetIncludeThemeOk() (*bool, bool)`

GetIncludeThemeOk returns a tuple with the IncludeTheme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeTheme

`func (o *ImportApplyRequest) SetIncludeTheme(v bool)`

SetIncludeTheme sets IncludeTheme field to given value.

### HasIncludeTheme

`func (o *ImportApplyRequest) HasIncludeTheme() bool`

HasIncludeTheme returns a boolean if a field has been set.

### GetTheme

`func (o *ImportApplyRequest) GetTheme() ImportApplyRequestTheme`

GetTheme returns the Theme field if non-nil, zero value otherwise.

### GetThemeOk

`func (o *ImportApplyRequest) GetThemeOk() (*ImportApplyRequestTheme, bool)`

GetThemeOk returns a tuple with the Theme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTheme

`func (o *ImportApplyRequest) SetTheme(v ImportApplyRequestTheme)`

SetTheme sets Theme field to given value.

### HasTheme

`func (o *ImportApplyRequest) HasTheme() bool`

HasTheme returns a boolean if a field has been set.

### GetHideImportedLinks

`func (o *ImportApplyRequest) GetHideImportedLinks() bool`

GetHideImportedLinks returns the HideImportedLinks field if non-nil, zero value otherwise.

### GetHideImportedLinksOk

`func (o *ImportApplyRequest) GetHideImportedLinksOk() (*bool, bool)`

GetHideImportedLinksOk returns a tuple with the HideImportedLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHideImportedLinks

`func (o *ImportApplyRequest) SetHideImportedLinks(v bool)`

SetHideImportedLinks sets HideImportedLinks field to given value.

### HasHideImportedLinks

`func (o *ImportApplyRequest) HasHideImportedLinks() bool`

HasHideImportedLinks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


