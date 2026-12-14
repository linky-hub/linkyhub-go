# BlocksCreateRequestStyleEffects

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Block** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Title** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Item** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Icon** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Media** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Button** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Value** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Avatar** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Name** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Bio** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Tagline** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Social** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Surface** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Input** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Divider** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Header** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Footer** | Pointer to [**[]BlocksCreateRequestStyleEffectsBlockInner**](BlocksCreateRequestStyleEffectsBlockInner.md) |  | [optional] 
**Controls** | Pointer to **bool** | Also apply these effects to built-in controls (carousel arrows, video overlays, close and skip buttons; elements with data-lh-ui). Default: creator content only. | [optional] 
**Inherit** | Pointer to **bool** | Sections: also apply these part effects to the blocks inside (a nested block that sets its own wins). Default: the section&#39;s own parts only. | [optional] 

## Methods

### NewBlocksCreateRequestStyleEffects

`func NewBlocksCreateRequestStyleEffects() *BlocksCreateRequestStyleEffects`

NewBlocksCreateRequestStyleEffects instantiates a new BlocksCreateRequestStyleEffects object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksCreateRequestStyleEffectsWithDefaults

`func NewBlocksCreateRequestStyleEffectsWithDefaults() *BlocksCreateRequestStyleEffects`

NewBlocksCreateRequestStyleEffectsWithDefaults instantiates a new BlocksCreateRequestStyleEffects object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBlock

`func (o *BlocksCreateRequestStyleEffects) GetBlock() []BlocksCreateRequestStyleEffectsBlockInner`

GetBlock returns the Block field if non-nil, zero value otherwise.

### GetBlockOk

`func (o *BlocksCreateRequestStyleEffects) GetBlockOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetBlockOk returns a tuple with the Block field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlock

`func (o *BlocksCreateRequestStyleEffects) SetBlock(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetBlock sets Block field to given value.

### HasBlock

`func (o *BlocksCreateRequestStyleEffects) HasBlock() bool`

HasBlock returns a boolean if a field has been set.

### GetTitle

`func (o *BlocksCreateRequestStyleEffects) GetTitle() []BlocksCreateRequestStyleEffectsBlockInner`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *BlocksCreateRequestStyleEffects) GetTitleOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *BlocksCreateRequestStyleEffects) SetTitle(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *BlocksCreateRequestStyleEffects) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetItem

`func (o *BlocksCreateRequestStyleEffects) GetItem() []BlocksCreateRequestStyleEffectsBlockInner`

GetItem returns the Item field if non-nil, zero value otherwise.

### GetItemOk

`func (o *BlocksCreateRequestStyleEffects) GetItemOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetItemOk returns a tuple with the Item field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItem

`func (o *BlocksCreateRequestStyleEffects) SetItem(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetItem sets Item field to given value.

### HasItem

`func (o *BlocksCreateRequestStyleEffects) HasItem() bool`

HasItem returns a boolean if a field has been set.

### GetIcon

`func (o *BlocksCreateRequestStyleEffects) GetIcon() []BlocksCreateRequestStyleEffectsBlockInner`

GetIcon returns the Icon field if non-nil, zero value otherwise.

### GetIconOk

`func (o *BlocksCreateRequestStyleEffects) GetIconOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetIconOk returns a tuple with the Icon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcon

`func (o *BlocksCreateRequestStyleEffects) SetIcon(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetIcon sets Icon field to given value.

### HasIcon

`func (o *BlocksCreateRequestStyleEffects) HasIcon() bool`

HasIcon returns a boolean if a field has been set.

### GetMedia

`func (o *BlocksCreateRequestStyleEffects) GetMedia() []BlocksCreateRequestStyleEffectsBlockInner`

GetMedia returns the Media field if non-nil, zero value otherwise.

### GetMediaOk

`func (o *BlocksCreateRequestStyleEffects) GetMediaOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetMediaOk returns a tuple with the Media field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMedia

`func (o *BlocksCreateRequestStyleEffects) SetMedia(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetMedia sets Media field to given value.

### HasMedia

`func (o *BlocksCreateRequestStyleEffects) HasMedia() bool`

HasMedia returns a boolean if a field has been set.

### GetButton

`func (o *BlocksCreateRequestStyleEffects) GetButton() []BlocksCreateRequestStyleEffectsBlockInner`

GetButton returns the Button field if non-nil, zero value otherwise.

### GetButtonOk

`func (o *BlocksCreateRequestStyleEffects) GetButtonOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetButtonOk returns a tuple with the Button field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetButton

`func (o *BlocksCreateRequestStyleEffects) SetButton(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetButton sets Button field to given value.

### HasButton

`func (o *BlocksCreateRequestStyleEffects) HasButton() bool`

HasButton returns a boolean if a field has been set.

### GetValue

`func (o *BlocksCreateRequestStyleEffects) GetValue() []BlocksCreateRequestStyleEffectsBlockInner`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *BlocksCreateRequestStyleEffects) GetValueOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *BlocksCreateRequestStyleEffects) SetValue(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetValue sets Value field to given value.

### HasValue

`func (o *BlocksCreateRequestStyleEffects) HasValue() bool`

HasValue returns a boolean if a field has been set.

### GetAvatar

`func (o *BlocksCreateRequestStyleEffects) GetAvatar() []BlocksCreateRequestStyleEffectsBlockInner`

GetAvatar returns the Avatar field if non-nil, zero value otherwise.

### GetAvatarOk

`func (o *BlocksCreateRequestStyleEffects) GetAvatarOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetAvatarOk returns a tuple with the Avatar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatar

`func (o *BlocksCreateRequestStyleEffects) SetAvatar(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetAvatar sets Avatar field to given value.

### HasAvatar

`func (o *BlocksCreateRequestStyleEffects) HasAvatar() bool`

HasAvatar returns a boolean if a field has been set.

### GetName

`func (o *BlocksCreateRequestStyleEffects) GetName() []BlocksCreateRequestStyleEffectsBlockInner`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *BlocksCreateRequestStyleEffects) GetNameOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *BlocksCreateRequestStyleEffects) SetName(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetName sets Name field to given value.

### HasName

`func (o *BlocksCreateRequestStyleEffects) HasName() bool`

HasName returns a boolean if a field has been set.

### GetBio

`func (o *BlocksCreateRequestStyleEffects) GetBio() []BlocksCreateRequestStyleEffectsBlockInner`

GetBio returns the Bio field if non-nil, zero value otherwise.

### GetBioOk

`func (o *BlocksCreateRequestStyleEffects) GetBioOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetBioOk returns a tuple with the Bio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBio

`func (o *BlocksCreateRequestStyleEffects) SetBio(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetBio sets Bio field to given value.

### HasBio

`func (o *BlocksCreateRequestStyleEffects) HasBio() bool`

HasBio returns a boolean if a field has been set.

### GetTagline

`func (o *BlocksCreateRequestStyleEffects) GetTagline() []BlocksCreateRequestStyleEffectsBlockInner`

GetTagline returns the Tagline field if non-nil, zero value otherwise.

### GetTaglineOk

`func (o *BlocksCreateRequestStyleEffects) GetTaglineOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetTaglineOk returns a tuple with the Tagline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagline

`func (o *BlocksCreateRequestStyleEffects) SetTagline(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetTagline sets Tagline field to given value.

### HasTagline

`func (o *BlocksCreateRequestStyleEffects) HasTagline() bool`

HasTagline returns a boolean if a field has been set.

### GetSocial

`func (o *BlocksCreateRequestStyleEffects) GetSocial() []BlocksCreateRequestStyleEffectsBlockInner`

GetSocial returns the Social field if non-nil, zero value otherwise.

### GetSocialOk

`func (o *BlocksCreateRequestStyleEffects) GetSocialOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetSocialOk returns a tuple with the Social field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSocial

`func (o *BlocksCreateRequestStyleEffects) SetSocial(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetSocial sets Social field to given value.

### HasSocial

`func (o *BlocksCreateRequestStyleEffects) HasSocial() bool`

HasSocial returns a boolean if a field has been set.

### GetSurface

`func (o *BlocksCreateRequestStyleEffects) GetSurface() []BlocksCreateRequestStyleEffectsBlockInner`

GetSurface returns the Surface field if non-nil, zero value otherwise.

### GetSurfaceOk

`func (o *BlocksCreateRequestStyleEffects) GetSurfaceOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetSurfaceOk returns a tuple with the Surface field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSurface

`func (o *BlocksCreateRequestStyleEffects) SetSurface(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetSurface sets Surface field to given value.

### HasSurface

`func (o *BlocksCreateRequestStyleEffects) HasSurface() bool`

HasSurface returns a boolean if a field has been set.

### GetInput

`func (o *BlocksCreateRequestStyleEffects) GetInput() []BlocksCreateRequestStyleEffectsBlockInner`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *BlocksCreateRequestStyleEffects) GetInputOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *BlocksCreateRequestStyleEffects) SetInput(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetInput sets Input field to given value.

### HasInput

`func (o *BlocksCreateRequestStyleEffects) HasInput() bool`

HasInput returns a boolean if a field has been set.

### GetDivider

`func (o *BlocksCreateRequestStyleEffects) GetDivider() []BlocksCreateRequestStyleEffectsBlockInner`

GetDivider returns the Divider field if non-nil, zero value otherwise.

### GetDividerOk

`func (o *BlocksCreateRequestStyleEffects) GetDividerOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetDividerOk returns a tuple with the Divider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDivider

`func (o *BlocksCreateRequestStyleEffects) SetDivider(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetDivider sets Divider field to given value.

### HasDivider

`func (o *BlocksCreateRequestStyleEffects) HasDivider() bool`

HasDivider returns a boolean if a field has been set.

### GetHeader

`func (o *BlocksCreateRequestStyleEffects) GetHeader() []BlocksCreateRequestStyleEffectsBlockInner`

GetHeader returns the Header field if non-nil, zero value otherwise.

### GetHeaderOk

`func (o *BlocksCreateRequestStyleEffects) GetHeaderOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetHeaderOk returns a tuple with the Header field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeader

`func (o *BlocksCreateRequestStyleEffects) SetHeader(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetHeader sets Header field to given value.

### HasHeader

`func (o *BlocksCreateRequestStyleEffects) HasHeader() bool`

HasHeader returns a boolean if a field has been set.

### GetFooter

`func (o *BlocksCreateRequestStyleEffects) GetFooter() []BlocksCreateRequestStyleEffectsBlockInner`

GetFooter returns the Footer field if non-nil, zero value otherwise.

### GetFooterOk

`func (o *BlocksCreateRequestStyleEffects) GetFooterOk() (*[]BlocksCreateRequestStyleEffectsBlockInner, bool)`

GetFooterOk returns a tuple with the Footer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFooter

`func (o *BlocksCreateRequestStyleEffects) SetFooter(v []BlocksCreateRequestStyleEffectsBlockInner)`

SetFooter sets Footer field to given value.

### HasFooter

`func (o *BlocksCreateRequestStyleEffects) HasFooter() bool`

HasFooter returns a boolean if a field has been set.

### GetControls

`func (o *BlocksCreateRequestStyleEffects) GetControls() bool`

GetControls returns the Controls field if non-nil, zero value otherwise.

### GetControlsOk

`func (o *BlocksCreateRequestStyleEffects) GetControlsOk() (*bool, bool)`

GetControlsOk returns a tuple with the Controls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControls

`func (o *BlocksCreateRequestStyleEffects) SetControls(v bool)`

SetControls sets Controls field to given value.

### HasControls

`func (o *BlocksCreateRequestStyleEffects) HasControls() bool`

HasControls returns a boolean if a field has been set.

### GetInherit

`func (o *BlocksCreateRequestStyleEffects) GetInherit() bool`

GetInherit returns the Inherit field if non-nil, zero value otherwise.

### GetInheritOk

`func (o *BlocksCreateRequestStyleEffects) GetInheritOk() (*bool, bool)`

GetInheritOk returns a tuple with the Inherit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInherit

`func (o *BlocksCreateRequestStyleEffects) SetInherit(v bool)`

SetInherit sets Inherit field to given value.

### HasInherit

`func (o *BlocksCreateRequestStyleEffects) HasInherit() bool`

HasInherit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


