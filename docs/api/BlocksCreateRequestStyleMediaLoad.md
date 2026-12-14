# BlocksCreateRequestStyleMediaLoad

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Placeholder** | Pointer to **string** | Placeholder while loading: poster | blur | dominant | surface | skeleton | none | [optional] 
**Reveal** | Pointer to **string** | Reveal: fade | blur-to-sharp | scale-in | slide-up | wipe | dissolve | none | [optional] 
**Duration** | Pointer to **int32** | Reveal duration (ms, 0 to 3000) | [optional] 
**Easing** | Pointer to **string** | Reveal easing: ease | ease-in | ease-out | ease-in-out | linear | spring | [optional] 
**Delay** | Pointer to **int32** | Reveal delay (ms, 0 to 2000) | [optional] 
**Background** | Pointer to **string** | Background behind media | [optional] 
**Preload** | Pointer to **string** | Loading: eager | near | lazy | [optional] 
**NearMargin** | Pointer to **int32** | Start loading this far before view (px, 0 to 2000) | [optional] 
**KeepLastFrame** | Pointer to **bool** | Paused video keeps its last frame (default true) | [optional] 
**PosterFit** | Pointer to **string** | Poster fit: cover | contain | [optional] 
**Srcset** | Pointer to **string** | Responsive image sizes (srcset): off | on | [optional] 
**Quality** | Pointer to **int32** | Image quality with responsive sizes (%, 30 to 100) | [optional] 
**Priority** | Pointer to **string** | Fetch priority: auto | high | low | [optional] 

## Methods

### NewBlocksCreateRequestStyleMediaLoad

`func NewBlocksCreateRequestStyleMediaLoad() *BlocksCreateRequestStyleMediaLoad`

NewBlocksCreateRequestStyleMediaLoad instantiates a new BlocksCreateRequestStyleMediaLoad object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocksCreateRequestStyleMediaLoadWithDefaults

`func NewBlocksCreateRequestStyleMediaLoadWithDefaults() *BlocksCreateRequestStyleMediaLoad`

NewBlocksCreateRequestStyleMediaLoadWithDefaults instantiates a new BlocksCreateRequestStyleMediaLoad object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPlaceholder

`func (o *BlocksCreateRequestStyleMediaLoad) GetPlaceholder() string`

GetPlaceholder returns the Placeholder field if non-nil, zero value otherwise.

### GetPlaceholderOk

`func (o *BlocksCreateRequestStyleMediaLoad) GetPlaceholderOk() (*string, bool)`

GetPlaceholderOk returns a tuple with the Placeholder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlaceholder

`func (o *BlocksCreateRequestStyleMediaLoad) SetPlaceholder(v string)`

SetPlaceholder sets Placeholder field to given value.

### HasPlaceholder

`func (o *BlocksCreateRequestStyleMediaLoad) HasPlaceholder() bool`

HasPlaceholder returns a boolean if a field has been set.

### GetReveal

`func (o *BlocksCreateRequestStyleMediaLoad) GetReveal() string`

GetReveal returns the Reveal field if non-nil, zero value otherwise.

### GetRevealOk

`func (o *BlocksCreateRequestStyleMediaLoad) GetRevealOk() (*string, bool)`

GetRevealOk returns a tuple with the Reveal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReveal

`func (o *BlocksCreateRequestStyleMediaLoad) SetReveal(v string)`

SetReveal sets Reveal field to given value.

### HasReveal

`func (o *BlocksCreateRequestStyleMediaLoad) HasReveal() bool`

HasReveal returns a boolean if a field has been set.

### GetDuration

`func (o *BlocksCreateRequestStyleMediaLoad) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *BlocksCreateRequestStyleMediaLoad) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *BlocksCreateRequestStyleMediaLoad) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *BlocksCreateRequestStyleMediaLoad) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetEasing

`func (o *BlocksCreateRequestStyleMediaLoad) GetEasing() string`

GetEasing returns the Easing field if non-nil, zero value otherwise.

### GetEasingOk

`func (o *BlocksCreateRequestStyleMediaLoad) GetEasingOk() (*string, bool)`

GetEasingOk returns a tuple with the Easing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEasing

`func (o *BlocksCreateRequestStyleMediaLoad) SetEasing(v string)`

SetEasing sets Easing field to given value.

### HasEasing

`func (o *BlocksCreateRequestStyleMediaLoad) HasEasing() bool`

HasEasing returns a boolean if a field has been set.

### GetDelay

`func (o *BlocksCreateRequestStyleMediaLoad) GetDelay() int32`

GetDelay returns the Delay field if non-nil, zero value otherwise.

### GetDelayOk

`func (o *BlocksCreateRequestStyleMediaLoad) GetDelayOk() (*int32, bool)`

GetDelayOk returns a tuple with the Delay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelay

`func (o *BlocksCreateRequestStyleMediaLoad) SetDelay(v int32)`

SetDelay sets Delay field to given value.

### HasDelay

`func (o *BlocksCreateRequestStyleMediaLoad) HasDelay() bool`

HasDelay returns a boolean if a field has been set.

### GetBackground

`func (o *BlocksCreateRequestStyleMediaLoad) GetBackground() string`

GetBackground returns the Background field if non-nil, zero value otherwise.

### GetBackgroundOk

`func (o *BlocksCreateRequestStyleMediaLoad) GetBackgroundOk() (*string, bool)`

GetBackgroundOk returns a tuple with the Background field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackground

`func (o *BlocksCreateRequestStyleMediaLoad) SetBackground(v string)`

SetBackground sets Background field to given value.

### HasBackground

`func (o *BlocksCreateRequestStyleMediaLoad) HasBackground() bool`

HasBackground returns a boolean if a field has been set.

### GetPreload

`func (o *BlocksCreateRequestStyleMediaLoad) GetPreload() string`

GetPreload returns the Preload field if non-nil, zero value otherwise.

### GetPreloadOk

`func (o *BlocksCreateRequestStyleMediaLoad) GetPreloadOk() (*string, bool)`

GetPreloadOk returns a tuple with the Preload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreload

`func (o *BlocksCreateRequestStyleMediaLoad) SetPreload(v string)`

SetPreload sets Preload field to given value.

### HasPreload

`func (o *BlocksCreateRequestStyleMediaLoad) HasPreload() bool`

HasPreload returns a boolean if a field has been set.

### GetNearMargin

`func (o *BlocksCreateRequestStyleMediaLoad) GetNearMargin() int32`

GetNearMargin returns the NearMargin field if non-nil, zero value otherwise.

### GetNearMarginOk

`func (o *BlocksCreateRequestStyleMediaLoad) GetNearMarginOk() (*int32, bool)`

GetNearMarginOk returns a tuple with the NearMargin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNearMargin

`func (o *BlocksCreateRequestStyleMediaLoad) SetNearMargin(v int32)`

SetNearMargin sets NearMargin field to given value.

### HasNearMargin

`func (o *BlocksCreateRequestStyleMediaLoad) HasNearMargin() bool`

HasNearMargin returns a boolean if a field has been set.

### GetKeepLastFrame

`func (o *BlocksCreateRequestStyleMediaLoad) GetKeepLastFrame() bool`

GetKeepLastFrame returns the KeepLastFrame field if non-nil, zero value otherwise.

### GetKeepLastFrameOk

`func (o *BlocksCreateRequestStyleMediaLoad) GetKeepLastFrameOk() (*bool, bool)`

GetKeepLastFrameOk returns a tuple with the KeepLastFrame field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeepLastFrame

`func (o *BlocksCreateRequestStyleMediaLoad) SetKeepLastFrame(v bool)`

SetKeepLastFrame sets KeepLastFrame field to given value.

### HasKeepLastFrame

`func (o *BlocksCreateRequestStyleMediaLoad) HasKeepLastFrame() bool`

HasKeepLastFrame returns a boolean if a field has been set.

### GetPosterFit

`func (o *BlocksCreateRequestStyleMediaLoad) GetPosterFit() string`

GetPosterFit returns the PosterFit field if non-nil, zero value otherwise.

### GetPosterFitOk

`func (o *BlocksCreateRequestStyleMediaLoad) GetPosterFitOk() (*string, bool)`

GetPosterFitOk returns a tuple with the PosterFit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPosterFit

`func (o *BlocksCreateRequestStyleMediaLoad) SetPosterFit(v string)`

SetPosterFit sets PosterFit field to given value.

### HasPosterFit

`func (o *BlocksCreateRequestStyleMediaLoad) HasPosterFit() bool`

HasPosterFit returns a boolean if a field has been set.

### GetSrcset

`func (o *BlocksCreateRequestStyleMediaLoad) GetSrcset() string`

GetSrcset returns the Srcset field if non-nil, zero value otherwise.

### GetSrcsetOk

`func (o *BlocksCreateRequestStyleMediaLoad) GetSrcsetOk() (*string, bool)`

GetSrcsetOk returns a tuple with the Srcset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSrcset

`func (o *BlocksCreateRequestStyleMediaLoad) SetSrcset(v string)`

SetSrcset sets Srcset field to given value.

### HasSrcset

`func (o *BlocksCreateRequestStyleMediaLoad) HasSrcset() bool`

HasSrcset returns a boolean if a field has been set.

### GetQuality

`func (o *BlocksCreateRequestStyleMediaLoad) GetQuality() int32`

GetQuality returns the Quality field if non-nil, zero value otherwise.

### GetQualityOk

`func (o *BlocksCreateRequestStyleMediaLoad) GetQualityOk() (*int32, bool)`

GetQualityOk returns a tuple with the Quality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuality

`func (o *BlocksCreateRequestStyleMediaLoad) SetQuality(v int32)`

SetQuality sets Quality field to given value.

### HasQuality

`func (o *BlocksCreateRequestStyleMediaLoad) HasQuality() bool`

HasQuality returns a boolean if a field has been set.

### GetPriority

`func (o *BlocksCreateRequestStyleMediaLoad) GetPriority() string`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *BlocksCreateRequestStyleMediaLoad) GetPriorityOk() (*string, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *BlocksCreateRequestStyleMediaLoad) SetPriority(v string)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *BlocksCreateRequestStyleMediaLoad) HasPriority() bool`

HasPriority returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


