# DraftsSaveRequestProfile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisplayName** | Pointer to **NullableString** |  | [optional] 
**Bio** | Pointer to **NullableString** |  | [optional] 
**Avatar** | Pointer to **NullableString** |  | [optional] 
**Socials** | Pointer to **map[string]string** | Platform → URL, in display order. Replaces the whole set. | [optional] 

## Methods

### NewDraftsSaveRequestProfile

`func NewDraftsSaveRequestProfile() *DraftsSaveRequestProfile`

NewDraftsSaveRequestProfile instantiates a new DraftsSaveRequestProfile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDraftsSaveRequestProfileWithDefaults

`func NewDraftsSaveRequestProfileWithDefaults() *DraftsSaveRequestProfile`

NewDraftsSaveRequestProfileWithDefaults instantiates a new DraftsSaveRequestProfile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplayName

`func (o *DraftsSaveRequestProfile) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *DraftsSaveRequestProfile) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *DraftsSaveRequestProfile) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *DraftsSaveRequestProfile) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### SetDisplayNameNil

`func (o *DraftsSaveRequestProfile) SetDisplayNameNil(b bool)`

 SetDisplayNameNil sets the value for DisplayName to be an explicit nil

### UnsetDisplayName
`func (o *DraftsSaveRequestProfile) UnsetDisplayName()`

UnsetDisplayName ensures that no value is present for DisplayName, not even an explicit nil
### GetBio

`func (o *DraftsSaveRequestProfile) GetBio() string`

GetBio returns the Bio field if non-nil, zero value otherwise.

### GetBioOk

`func (o *DraftsSaveRequestProfile) GetBioOk() (*string, bool)`

GetBioOk returns a tuple with the Bio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBio

`func (o *DraftsSaveRequestProfile) SetBio(v string)`

SetBio sets Bio field to given value.

### HasBio

`func (o *DraftsSaveRequestProfile) HasBio() bool`

HasBio returns a boolean if a field has been set.

### SetBioNil

`func (o *DraftsSaveRequestProfile) SetBioNil(b bool)`

 SetBioNil sets the value for Bio to be an explicit nil

### UnsetBio
`func (o *DraftsSaveRequestProfile) UnsetBio()`

UnsetBio ensures that no value is present for Bio, not even an explicit nil
### GetAvatar

`func (o *DraftsSaveRequestProfile) GetAvatar() string`

GetAvatar returns the Avatar field if non-nil, zero value otherwise.

### GetAvatarOk

`func (o *DraftsSaveRequestProfile) GetAvatarOk() (*string, bool)`

GetAvatarOk returns a tuple with the Avatar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatar

`func (o *DraftsSaveRequestProfile) SetAvatar(v string)`

SetAvatar sets Avatar field to given value.

### HasAvatar

`func (o *DraftsSaveRequestProfile) HasAvatar() bool`

HasAvatar returns a boolean if a field has been set.

### SetAvatarNil

`func (o *DraftsSaveRequestProfile) SetAvatarNil(b bool)`

 SetAvatarNil sets the value for Avatar to be an explicit nil

### UnsetAvatar
`func (o *DraftsSaveRequestProfile) UnsetAvatar()`

UnsetAvatar ensures that no value is present for Avatar, not even an explicit nil
### GetSocials

`func (o *DraftsSaveRequestProfile) GetSocials() map[string]string`

GetSocials returns the Socials field if non-nil, zero value otherwise.

### GetSocialsOk

`func (o *DraftsSaveRequestProfile) GetSocialsOk() (*map[string]string, bool)`

GetSocialsOk returns a tuple with the Socials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSocials

`func (o *DraftsSaveRequestProfile) SetSocials(v map[string]string)`

SetSocials sets Socials field to given value.

### HasSocials

`func (o *DraftsSaveRequestProfile) HasSocials() bool`

HasSocials returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


