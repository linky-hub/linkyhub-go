# PagesThemeRequestThemeMotionReveal

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Style** | Pointer to **string** | How blocks enter: fade, slide from a side (up &#x3D; rises into place), zoom or blur. | [optional] 
**DistancePx** | Pointer to **int32** | Slide distance in px, 0 to 120. Default by level: 10 (subtle), 28 (full). | [optional] 
**DurationMs** | Pointer to **int32** | In ms, 100 to 2000. Default by level: 380 (subtle), 650 (full). | [optional] 
**Easing** | Pointer to **string** |  | [optional] 
**StaggerMs** | Pointer to **int32** | Delay between blocks that enter together, ms. | [optional] 
**ThresholdPct** | Pointer to **int32** | How far (% of the screen height) a block must be inside the view before it enters. | [optional] 
**Once** | Pointer to **bool** | false: blocks hide again when scrolled out and re-enter. | [optional] 

## Methods

### NewPagesThemeRequestThemeMotionReveal

`func NewPagesThemeRequestThemeMotionReveal() *PagesThemeRequestThemeMotionReveal`

NewPagesThemeRequestThemeMotionReveal instantiates a new PagesThemeRequestThemeMotionReveal object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesThemeRequestThemeMotionRevealWithDefaults

`func NewPagesThemeRequestThemeMotionRevealWithDefaults() *PagesThemeRequestThemeMotionReveal`

NewPagesThemeRequestThemeMotionRevealWithDefaults instantiates a new PagesThemeRequestThemeMotionReveal object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStyle

`func (o *PagesThemeRequestThemeMotionReveal) GetStyle() string`

GetStyle returns the Style field if non-nil, zero value otherwise.

### GetStyleOk

`func (o *PagesThemeRequestThemeMotionReveal) GetStyleOk() (*string, bool)`

GetStyleOk returns a tuple with the Style field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStyle

`func (o *PagesThemeRequestThemeMotionReveal) SetStyle(v string)`

SetStyle sets Style field to given value.

### HasStyle

`func (o *PagesThemeRequestThemeMotionReveal) HasStyle() bool`

HasStyle returns a boolean if a field has been set.

### GetDistancePx

`func (o *PagesThemeRequestThemeMotionReveal) GetDistancePx() int32`

GetDistancePx returns the DistancePx field if non-nil, zero value otherwise.

### GetDistancePxOk

`func (o *PagesThemeRequestThemeMotionReveal) GetDistancePxOk() (*int32, bool)`

GetDistancePxOk returns a tuple with the DistancePx field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistancePx

`func (o *PagesThemeRequestThemeMotionReveal) SetDistancePx(v int32)`

SetDistancePx sets DistancePx field to given value.

### HasDistancePx

`func (o *PagesThemeRequestThemeMotionReveal) HasDistancePx() bool`

HasDistancePx returns a boolean if a field has been set.

### GetDurationMs

`func (o *PagesThemeRequestThemeMotionReveal) GetDurationMs() int32`

GetDurationMs returns the DurationMs field if non-nil, zero value otherwise.

### GetDurationMsOk

`func (o *PagesThemeRequestThemeMotionReveal) GetDurationMsOk() (*int32, bool)`

GetDurationMsOk returns a tuple with the DurationMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationMs

`func (o *PagesThemeRequestThemeMotionReveal) SetDurationMs(v int32)`

SetDurationMs sets DurationMs field to given value.

### HasDurationMs

`func (o *PagesThemeRequestThemeMotionReveal) HasDurationMs() bool`

HasDurationMs returns a boolean if a field has been set.

### GetEasing

`func (o *PagesThemeRequestThemeMotionReveal) GetEasing() string`

GetEasing returns the Easing field if non-nil, zero value otherwise.

### GetEasingOk

`func (o *PagesThemeRequestThemeMotionReveal) GetEasingOk() (*string, bool)`

GetEasingOk returns a tuple with the Easing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEasing

`func (o *PagesThemeRequestThemeMotionReveal) SetEasing(v string)`

SetEasing sets Easing field to given value.

### HasEasing

`func (o *PagesThemeRequestThemeMotionReveal) HasEasing() bool`

HasEasing returns a boolean if a field has been set.

### GetStaggerMs

`func (o *PagesThemeRequestThemeMotionReveal) GetStaggerMs() int32`

GetStaggerMs returns the StaggerMs field if non-nil, zero value otherwise.

### GetStaggerMsOk

`func (o *PagesThemeRequestThemeMotionReveal) GetStaggerMsOk() (*int32, bool)`

GetStaggerMsOk returns a tuple with the StaggerMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStaggerMs

`func (o *PagesThemeRequestThemeMotionReveal) SetStaggerMs(v int32)`

SetStaggerMs sets StaggerMs field to given value.

### HasStaggerMs

`func (o *PagesThemeRequestThemeMotionReveal) HasStaggerMs() bool`

HasStaggerMs returns a boolean if a field has been set.

### GetThresholdPct

`func (o *PagesThemeRequestThemeMotionReveal) GetThresholdPct() int32`

GetThresholdPct returns the ThresholdPct field if non-nil, zero value otherwise.

### GetThresholdPctOk

`func (o *PagesThemeRequestThemeMotionReveal) GetThresholdPctOk() (*int32, bool)`

GetThresholdPctOk returns a tuple with the ThresholdPct field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThresholdPct

`func (o *PagesThemeRequestThemeMotionReveal) SetThresholdPct(v int32)`

SetThresholdPct sets ThresholdPct field to given value.

### HasThresholdPct

`func (o *PagesThemeRequestThemeMotionReveal) HasThresholdPct() bool`

HasThresholdPct returns a boolean if a field has been set.

### GetOnce

`func (o *PagesThemeRequestThemeMotionReveal) GetOnce() bool`

GetOnce returns the Once field if non-nil, zero value otherwise.

### GetOnceOk

`func (o *PagesThemeRequestThemeMotionReveal) GetOnceOk() (*bool, bool)`

GetOnceOk returns a tuple with the Once field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnce

`func (o *PagesThemeRequestThemeMotionReveal) SetOnce(v bool)`

SetOnce sets Once field to given value.

### HasOnce

`func (o *PagesThemeRequestThemeMotionReveal) HasOnce() bool`

HasOnce returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


