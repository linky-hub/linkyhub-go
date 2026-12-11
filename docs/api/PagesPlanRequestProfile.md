# PagesPlanRequestProfile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisplayName** | Pointer to **NullableString** |  | [optional] 
**Bio** | Pointer to **NullableString** |  | [optional] 
**Avatar** | Pointer to **NullableString** |  | [optional] 
**Socials** | Pointer to **map[string]string** | Platform → URL, in display order. Replaces the whole set. | [optional] 

## Methods

### NewPagesPlanRequestProfile

`func NewPagesPlanRequestProfile() *PagesPlanRequestProfile`

NewPagesPlanRequestProfile instantiates a new PagesPlanRequestProfile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesPlanRequestProfileWithDefaults

`func NewPagesPlanRequestProfileWithDefaults() *PagesPlanRequestProfile`

NewPagesPlanRequestProfileWithDefaults instantiates a new PagesPlanRequestProfile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplayName

`func (o *PagesPlanRequestProfile) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *PagesPlanRequestProfile) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *PagesPlanRequestProfile) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *PagesPlanRequestProfile) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### SetDisplayNameNil

`func (o *PagesPlanRequestProfile) SetDisplayNameNil(b bool)`

 SetDisplayNameNil sets the value for DisplayName to be an explicit nil

### UnsetDisplayName
`func (o *PagesPlanRequestProfile) UnsetDisplayName()`

UnsetDisplayName ensures that no value is present for DisplayName, not even an explicit nil
### GetBio

`func (o *PagesPlanRequestProfile) GetBio() string`

GetBio returns the Bio field if non-nil, zero value otherwise.

### GetBioOk

`func (o *PagesPlanRequestProfile) GetBioOk() (*string, bool)`

GetBioOk returns a tuple with the Bio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBio

`func (o *PagesPlanRequestProfile) SetBio(v string)`

SetBio sets Bio field to given value.

### HasBio

`func (o *PagesPlanRequestProfile) HasBio() bool`

HasBio returns a boolean if a field has been set.

### SetBioNil

`func (o *PagesPlanRequestProfile) SetBioNil(b bool)`

 SetBioNil sets the value for Bio to be an explicit nil

### UnsetBio
`func (o *PagesPlanRequestProfile) UnsetBio()`

UnsetBio ensures that no value is present for Bio, not even an explicit nil
### GetAvatar

`func (o *PagesPlanRequestProfile) GetAvatar() string`

GetAvatar returns the Avatar field if non-nil, zero value otherwise.

### GetAvatarOk

`func (o *PagesPlanRequestProfile) GetAvatarOk() (*string, bool)`

GetAvatarOk returns a tuple with the Avatar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatar

`func (o *PagesPlanRequestProfile) SetAvatar(v string)`

SetAvatar sets Avatar field to given value.

### HasAvatar

`func (o *PagesPlanRequestProfile) HasAvatar() bool`

HasAvatar returns a boolean if a field has been set.

### SetAvatarNil

`func (o *PagesPlanRequestProfile) SetAvatarNil(b bool)`

 SetAvatarNil sets the value for Avatar to be an explicit nil

### UnsetAvatar
`func (o *PagesPlanRequestProfile) UnsetAvatar()`

UnsetAvatar ensures that no value is present for Avatar, not even an explicit nil
### GetSocials

`func (o *PagesPlanRequestProfile) GetSocials() map[string]string`

GetSocials returns the Socials field if non-nil, zero value otherwise.

### GetSocialsOk

`func (o *PagesPlanRequestProfile) GetSocialsOk() (*map[string]string, bool)`

GetSocialsOk returns a tuple with the Socials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSocials

`func (o *PagesPlanRequestProfile) SetSocials(v map[string]string)`

SetSocials sets Socials field to given value.

### HasSocials

`func (o *PagesPlanRequestProfile) HasSocials() bool`

HasSocials returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


