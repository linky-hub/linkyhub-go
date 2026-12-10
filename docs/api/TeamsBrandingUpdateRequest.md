# TeamsBrandingUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LogoUrl** | Pointer to **NullableString** | Null removes it. | [optional] 
**BrandColors** | Pointer to **map[string]string** |  | [optional] 

## Methods

### NewTeamsBrandingUpdateRequest

`func NewTeamsBrandingUpdateRequest() *TeamsBrandingUpdateRequest`

NewTeamsBrandingUpdateRequest instantiates a new TeamsBrandingUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamsBrandingUpdateRequestWithDefaults

`func NewTeamsBrandingUpdateRequestWithDefaults() *TeamsBrandingUpdateRequest`

NewTeamsBrandingUpdateRequestWithDefaults instantiates a new TeamsBrandingUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLogoUrl

`func (o *TeamsBrandingUpdateRequest) GetLogoUrl() string`

GetLogoUrl returns the LogoUrl field if non-nil, zero value otherwise.

### GetLogoUrlOk

`func (o *TeamsBrandingUpdateRequest) GetLogoUrlOk() (*string, bool)`

GetLogoUrlOk returns a tuple with the LogoUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogoUrl

`func (o *TeamsBrandingUpdateRequest) SetLogoUrl(v string)`

SetLogoUrl sets LogoUrl field to given value.

### HasLogoUrl

`func (o *TeamsBrandingUpdateRequest) HasLogoUrl() bool`

HasLogoUrl returns a boolean if a field has been set.

### SetLogoUrlNil

`func (o *TeamsBrandingUpdateRequest) SetLogoUrlNil(b bool)`

 SetLogoUrlNil sets the value for LogoUrl to be an explicit nil

### UnsetLogoUrl
`func (o *TeamsBrandingUpdateRequest) UnsetLogoUrl()`

UnsetLogoUrl ensures that no value is present for LogoUrl, not even an explicit nil
### GetBrandColors

`func (o *TeamsBrandingUpdateRequest) GetBrandColors() map[string]string`

GetBrandColors returns the BrandColors field if non-nil, zero value otherwise.

### GetBrandColorsOk

`func (o *TeamsBrandingUpdateRequest) GetBrandColorsOk() (*map[string]string, bool)`

GetBrandColorsOk returns a tuple with the BrandColors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrandColors

`func (o *TeamsBrandingUpdateRequest) SetBrandColors(v map[string]string)`

SetBrandColors sets BrandColors field to given value.

### HasBrandColors

`func (o *TeamsBrandingUpdateRequest) HasBrandColors() bool`

HasBrandColors returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


