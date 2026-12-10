# ProfileUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisplayName** | Pointer to **NullableString** |  | [optional] 
**Bio** | Pointer to **NullableString** |  | [optional] 
**SocialLinks** | Pointer to [**[]ProfileUpdateRequestSocialLinksInner**](ProfileUpdateRequestSocialLinksInner.md) |  | [optional] 

## Methods

### NewProfileUpdateRequest

`func NewProfileUpdateRequest() *ProfileUpdateRequest`

NewProfileUpdateRequest instantiates a new ProfileUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProfileUpdateRequestWithDefaults

`func NewProfileUpdateRequestWithDefaults() *ProfileUpdateRequest`

NewProfileUpdateRequestWithDefaults instantiates a new ProfileUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplayName

`func (o *ProfileUpdateRequest) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ProfileUpdateRequest) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ProfileUpdateRequest) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *ProfileUpdateRequest) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### SetDisplayNameNil

`func (o *ProfileUpdateRequest) SetDisplayNameNil(b bool)`

 SetDisplayNameNil sets the value for DisplayName to be an explicit nil

### UnsetDisplayName
`func (o *ProfileUpdateRequest) UnsetDisplayName()`

UnsetDisplayName ensures that no value is present for DisplayName, not even an explicit nil
### GetBio

`func (o *ProfileUpdateRequest) GetBio() string`

GetBio returns the Bio field if non-nil, zero value otherwise.

### GetBioOk

`func (o *ProfileUpdateRequest) GetBioOk() (*string, bool)`

GetBioOk returns a tuple with the Bio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBio

`func (o *ProfileUpdateRequest) SetBio(v string)`

SetBio sets Bio field to given value.

### HasBio

`func (o *ProfileUpdateRequest) HasBio() bool`

HasBio returns a boolean if a field has been set.

### SetBioNil

`func (o *ProfileUpdateRequest) SetBioNil(b bool)`

 SetBioNil sets the value for Bio to be an explicit nil

### UnsetBio
`func (o *ProfileUpdateRequest) UnsetBio()`

UnsetBio ensures that no value is present for Bio, not even an explicit nil
### GetSocialLinks

`func (o *ProfileUpdateRequest) GetSocialLinks() []ProfileUpdateRequestSocialLinksInner`

GetSocialLinks returns the SocialLinks field if non-nil, zero value otherwise.

### GetSocialLinksOk

`func (o *ProfileUpdateRequest) GetSocialLinksOk() (*[]ProfileUpdateRequestSocialLinksInner, bool)`

GetSocialLinksOk returns a tuple with the SocialLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSocialLinks

`func (o *ProfileUpdateRequest) SetSocialLinks(v []ProfileUpdateRequestSocialLinksInner)`

SetSocialLinks sets SocialLinks field to given value.

### HasSocialLinks

`func (o *ProfileUpdateRequest) HasSocialLinks() bool`

HasSocialLinks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


