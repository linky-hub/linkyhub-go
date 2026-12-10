# ProfileGet200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**ProfileGet200ResponseData**](ProfileGet200ResponseData.md) |  | 
**Id** | **string** | The creator’s id: the same as the access token’s sub. | 
**Username** | **NullableString** |  | 
**DisplayName** | **NullableString** |  | 
**AvatarUrl** | **NullableString** |  | 
**Url** | **NullableString** | Their public page. | 
**Bio** | **NullableString** |  | 
**PublicUrl** | **NullableString** | Deprecated: use data.url. | 

## Methods

### NewProfileGet200Response

`func NewProfileGet200Response(data ProfileGet200ResponseData, id string, username NullableString, displayName NullableString, avatarUrl NullableString, url NullableString, bio NullableString, publicUrl NullableString, ) *ProfileGet200Response`

NewProfileGet200Response instantiates a new ProfileGet200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProfileGet200ResponseWithDefaults

`func NewProfileGet200ResponseWithDefaults() *ProfileGet200Response`

NewProfileGet200ResponseWithDefaults instantiates a new ProfileGet200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ProfileGet200Response) GetData() ProfileGet200ResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ProfileGet200Response) GetDataOk() (*ProfileGet200ResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ProfileGet200Response) SetData(v ProfileGet200ResponseData)`

SetData sets Data field to given value.


### GetId

`func (o *ProfileGet200Response) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ProfileGet200Response) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ProfileGet200Response) SetId(v string)`

SetId sets Id field to given value.


### GetUsername

`func (o *ProfileGet200Response) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *ProfileGet200Response) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *ProfileGet200Response) SetUsername(v string)`

SetUsername sets Username field to given value.


### SetUsernameNil

`func (o *ProfileGet200Response) SetUsernameNil(b bool)`

 SetUsernameNil sets the value for Username to be an explicit nil

### UnsetUsername
`func (o *ProfileGet200Response) UnsetUsername()`

UnsetUsername ensures that no value is present for Username, not even an explicit nil
### GetDisplayName

`func (o *ProfileGet200Response) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ProfileGet200Response) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ProfileGet200Response) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.


### SetDisplayNameNil

`func (o *ProfileGet200Response) SetDisplayNameNil(b bool)`

 SetDisplayNameNil sets the value for DisplayName to be an explicit nil

### UnsetDisplayName
`func (o *ProfileGet200Response) UnsetDisplayName()`

UnsetDisplayName ensures that no value is present for DisplayName, not even an explicit nil
### GetAvatarUrl

`func (o *ProfileGet200Response) GetAvatarUrl() string`

GetAvatarUrl returns the AvatarUrl field if non-nil, zero value otherwise.

### GetAvatarUrlOk

`func (o *ProfileGet200Response) GetAvatarUrlOk() (*string, bool)`

GetAvatarUrlOk returns a tuple with the AvatarUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatarUrl

`func (o *ProfileGet200Response) SetAvatarUrl(v string)`

SetAvatarUrl sets AvatarUrl field to given value.


### SetAvatarUrlNil

`func (o *ProfileGet200Response) SetAvatarUrlNil(b bool)`

 SetAvatarUrlNil sets the value for AvatarUrl to be an explicit nil

### UnsetAvatarUrl
`func (o *ProfileGet200Response) UnsetAvatarUrl()`

UnsetAvatarUrl ensures that no value is present for AvatarUrl, not even an explicit nil
### GetUrl

`func (o *ProfileGet200Response) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ProfileGet200Response) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ProfileGet200Response) SetUrl(v string)`

SetUrl sets Url field to given value.


### SetUrlNil

`func (o *ProfileGet200Response) SetUrlNil(b bool)`

 SetUrlNil sets the value for Url to be an explicit nil

### UnsetUrl
`func (o *ProfileGet200Response) UnsetUrl()`

UnsetUrl ensures that no value is present for Url, not even an explicit nil
### GetBio

`func (o *ProfileGet200Response) GetBio() string`

GetBio returns the Bio field if non-nil, zero value otherwise.

### GetBioOk

`func (o *ProfileGet200Response) GetBioOk() (*string, bool)`

GetBioOk returns a tuple with the Bio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBio

`func (o *ProfileGet200Response) SetBio(v string)`

SetBio sets Bio field to given value.


### SetBioNil

`func (o *ProfileGet200Response) SetBioNil(b bool)`

 SetBioNil sets the value for Bio to be an explicit nil

### UnsetBio
`func (o *ProfileGet200Response) UnsetBio()`

UnsetBio ensures that no value is present for Bio, not even an explicit nil
### GetPublicUrl

`func (o *ProfileGet200Response) GetPublicUrl() string`

GetPublicUrl returns the PublicUrl field if non-nil, zero value otherwise.

### GetPublicUrlOk

`func (o *ProfileGet200Response) GetPublicUrlOk() (*string, bool)`

GetPublicUrlOk returns a tuple with the PublicUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicUrl

`func (o *ProfileGet200Response) SetPublicUrl(v string)`

SetPublicUrl sets PublicUrl field to given value.


### SetPublicUrlNil

`func (o *ProfileGet200Response) SetPublicUrlNil(b bool)`

 SetPublicUrlNil sets the value for PublicUrl to be an explicit nil

### UnsetPublicUrl
`func (o *ProfileGet200Response) UnsetPublicUrl()`

UnsetPublicUrl ensures that no value is present for PublicUrl, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


