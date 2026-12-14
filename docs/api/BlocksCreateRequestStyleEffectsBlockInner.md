# BlocksCreateRequestStyleEffectsBlockInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Kind** | **string** |  | 
**Trigger** | Pointer to **string** | Default depends on the kind (spin: hover, float: loop, blurIn: inView, spark: click). Pointer-follow kinds (tilt3d, magnet, spotlight) always follow the pointer. | [optional] 
**Duration** | Pointer to **int32** | ms; default depends on the kind. | [optional] 
**Delay** | Pointer to **int32** | ms | [optional] 
**Intensity** | Pointer to **float32** | 1 is the default strength; for spin and flips it is the number of turns. | [optional] 
**Easing** | Pointer to **string** |  | [optional] 
**Repeat** | Pointer to **NullableInt32** |  | [optional] 
**Direction** | Pointer to **string** | reverse spins counter-clockwise. | [optional] 
**Color** | Pointer to **string** | For glow, shine, beams, rings, sparks and text effects; default the theme accent. | [optional] 
**Emoji** | Pointer to **string** | emoji kind: what bursts out; default 🎉. | [optional] 
**Separator** | Pointer to **string** | rotatingWords: splits the text into the words that take turns; default ·. | [optional] 
**Swap** | Pointer to **string** | rotatingWords: how each word comes in; default fade. | [optional] 
**Order** | Pointer to **string** | rotatingWords: take turns in order or at random; default sequence. | [optional] 
**PauseOnHover** | Pointer to **bool** | rotatingWords: hold the current word while the pointer is over it; default false. | [optional] 
**Locale** | Pointer to **NullableString** |  | [optional] 

## Methods

### NewBlocksCreateRequestStyleEffectsBlockInner

`func NewBlocksCreateRequestStyleEffectsBlockInner(kind string, ) *BlocksCreateRequestStyleEffectsBlockInner`

NewBlocksCreateRequestStyleEffectsBlockInner instantiates a new BlocksCreateRequestStyleEffectsBlockInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksCreateRequestStyleEffectsBlockInnerWithDefaults

`func NewBlocksCreateRequestStyleEffectsBlockInnerWithDefaults() *BlocksCreateRequestStyleEffectsBlockInner`

NewBlocksCreateRequestStyleEffectsBlockInnerWithDefaults instantiates a new BlocksCreateRequestStyleEffectsBlockInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKind

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetKind(v string)`

SetKind sets Kind field to given value.


### GetTrigger

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetTrigger() string`

GetTrigger returns the Trigger field if non-nil, zero value otherwise.

### GetTriggerOk

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetTriggerOk() (*string, bool)`

GetTriggerOk returns a tuple with the Trigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrigger

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetTrigger(v string)`

SetTrigger sets Trigger field to given value.

### HasTrigger

`func (o *BlocksCreateRequestStyleEffectsBlockInner) HasTrigger() bool`

HasTrigger returns a boolean if a field has been set.

### GetDuration

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *BlocksCreateRequestStyleEffectsBlockInner) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetDelay

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetDelay() int32`

GetDelay returns the Delay field if non-nil, zero value otherwise.

### GetDelayOk

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetDelayOk() (*int32, bool)`

GetDelayOk returns a tuple with the Delay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelay

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetDelay(v int32)`

SetDelay sets Delay field to given value.

### HasDelay

`func (o *BlocksCreateRequestStyleEffectsBlockInner) HasDelay() bool`

HasDelay returns a boolean if a field has been set.

### GetIntensity

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetIntensity() float32`

GetIntensity returns the Intensity field if non-nil, zero value otherwise.

### GetIntensityOk

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetIntensityOk() (*float32, bool)`

GetIntensityOk returns a tuple with the Intensity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntensity

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetIntensity(v float32)`

SetIntensity sets Intensity field to given value.

### HasIntensity

`func (o *BlocksCreateRequestStyleEffectsBlockInner) HasIntensity() bool`

HasIntensity returns a boolean if a field has been set.

### GetEasing

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetEasing() string`

GetEasing returns the Easing field if non-nil, zero value otherwise.

### GetEasingOk

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetEasingOk() (*string, bool)`

GetEasingOk returns a tuple with the Easing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEasing

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetEasing(v string)`

SetEasing sets Easing field to given value.

### HasEasing

`func (o *BlocksCreateRequestStyleEffectsBlockInner) HasEasing() bool`

HasEasing returns a boolean if a field has been set.

### GetRepeat

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetRepeat() int32`

GetRepeat returns the Repeat field if non-nil, zero value otherwise.

### GetRepeatOk

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetRepeatOk() (*int32, bool)`

GetRepeatOk returns a tuple with the Repeat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeat

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetRepeat(v int32)`

SetRepeat sets Repeat field to given value.

### HasRepeat

`func (o *BlocksCreateRequestStyleEffectsBlockInner) HasRepeat() bool`

HasRepeat returns a boolean if a field has been set.

### SetRepeatNil

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetRepeatNil(b bool)`

 SetRepeatNil sets the value for Repeat to be an explicit nil

### UnsetRepeat
`func (o *BlocksCreateRequestStyleEffectsBlockInner) UnsetRepeat()`

UnsetRepeat ensures that no value is present for Repeat, not even an explicit nil
### GetDirection

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetDirection() string`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetDirectionOk() (*string, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetDirection(v string)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *BlocksCreateRequestStyleEffectsBlockInner) HasDirection() bool`

HasDirection returns a boolean if a field has been set.

### GetColor

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetColor() string`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetColorOk() (*string, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetColor(v string)`

SetColor sets Color field to given value.

### HasColor

`func (o *BlocksCreateRequestStyleEffectsBlockInner) HasColor() bool`

HasColor returns a boolean if a field has been set.

### GetEmoji

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetEmoji() string`

GetEmoji returns the Emoji field if non-nil, zero value otherwise.

### GetEmojiOk

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetEmojiOk() (*string, bool)`

GetEmojiOk returns a tuple with the Emoji field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmoji

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetEmoji(v string)`

SetEmoji sets Emoji field to given value.

### HasEmoji

`func (o *BlocksCreateRequestStyleEffectsBlockInner) HasEmoji() bool`

HasEmoji returns a boolean if a field has been set.

### GetSeparator

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetSeparator() string`

GetSeparator returns the Separator field if non-nil, zero value otherwise.

### GetSeparatorOk

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetSeparatorOk() (*string, bool)`

GetSeparatorOk returns a tuple with the Separator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeparator

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetSeparator(v string)`

SetSeparator sets Separator field to given value.

### HasSeparator

`func (o *BlocksCreateRequestStyleEffectsBlockInner) HasSeparator() bool`

HasSeparator returns a boolean if a field has been set.

### GetSwap

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetSwap() string`

GetSwap returns the Swap field if non-nil, zero value otherwise.

### GetSwapOk

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetSwapOk() (*string, bool)`

GetSwapOk returns a tuple with the Swap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSwap

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetSwap(v string)`

SetSwap sets Swap field to given value.

### HasSwap

`func (o *BlocksCreateRequestStyleEffectsBlockInner) HasSwap() bool`

HasSwap returns a boolean if a field has been set.

### GetOrder

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetOrder() string`

GetOrder returns the Order field if non-nil, zero value otherwise.

### GetOrderOk

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetOrderOk() (*string, bool)`

GetOrderOk returns a tuple with the Order field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrder

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetOrder(v string)`

SetOrder sets Order field to given value.

### HasOrder

`func (o *BlocksCreateRequestStyleEffectsBlockInner) HasOrder() bool`

HasOrder returns a boolean if a field has been set.

### GetPauseOnHover

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetPauseOnHover() bool`

GetPauseOnHover returns the PauseOnHover field if non-nil, zero value otherwise.

### GetPauseOnHoverOk

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetPauseOnHoverOk() (*bool, bool)`

GetPauseOnHoverOk returns a tuple with the PauseOnHover field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPauseOnHover

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetPauseOnHover(v bool)`

SetPauseOnHover sets PauseOnHover field to given value.

### HasPauseOnHover

`func (o *BlocksCreateRequestStyleEffectsBlockInner) HasPauseOnHover() bool`

HasPauseOnHover returns a boolean if a field has been set.

### GetLocale

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetLocale() string`

GetLocale returns the Locale field if non-nil, zero value otherwise.

### GetLocaleOk

`func (o *BlocksCreateRequestStyleEffectsBlockInner) GetLocaleOk() (*string, bool)`

GetLocaleOk returns a tuple with the Locale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocale

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetLocale(v string)`

SetLocale sets Locale field to given value.

### HasLocale

`func (o *BlocksCreateRequestStyleEffectsBlockInner) HasLocale() bool`

HasLocale returns a boolean if a field has been set.

### SetLocaleNil

`func (o *BlocksCreateRequestStyleEffectsBlockInner) SetLocaleNil(b bool)`

 SetLocaleNil sets the value for Locale to be an explicit nil

### UnsetLocale
`func (o *BlocksCreateRequestStyleEffectsBlockInner) UnsetLocale()`

UnsetLocale ensures that no value is present for Locale, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


