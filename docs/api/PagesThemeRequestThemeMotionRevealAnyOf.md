# PagesThemeRequestThemeMotionRevealAnyOf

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

### NewPagesThemeRequestThemeMotionRevealAnyOf

`func NewPagesThemeRequestThemeMotionRevealAnyOf() *PagesThemeRequestThemeMotionRevealAnyOf`

NewPagesThemeRequestThemeMotionRevealAnyOf instantiates a new PagesThemeRequestThemeMotionRevealAnyOf object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesThemeRequestThemeMotionRevealAnyOfWithDefaults

`func NewPagesThemeRequestThemeMotionRevealAnyOfWithDefaults() *PagesThemeRequestThemeMotionRevealAnyOf`

NewPagesThemeRequestThemeMotionRevealAnyOfWithDefaults instantiates a new PagesThemeRequestThemeMotionRevealAnyOf object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStyle

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) GetStyle() string`

GetStyle returns the Style field if non-nil, zero value otherwise.

### GetStyleOk

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) GetStyleOk() (*string, bool)`

GetStyleOk returns a tuple with the Style field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStyle

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) SetStyle(v string)`

SetStyle sets Style field to given value.

### HasStyle

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) HasStyle() bool`

HasStyle returns a boolean if a field has been set.

### GetDistancePx

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) GetDistancePx() int32`

GetDistancePx returns the DistancePx field if non-nil, zero value otherwise.

### GetDistancePxOk

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) GetDistancePxOk() (*int32, bool)`

GetDistancePxOk returns a tuple with the DistancePx field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistancePx

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) SetDistancePx(v int32)`

SetDistancePx sets DistancePx field to given value.

### HasDistancePx

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) HasDistancePx() bool`

HasDistancePx returns a boolean if a field has been set.

### GetDurationMs

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) GetDurationMs() int32`

GetDurationMs returns the DurationMs field if non-nil, zero value otherwise.

### GetDurationMsOk

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) GetDurationMsOk() (*int32, bool)`

GetDurationMsOk returns a tuple with the DurationMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationMs

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) SetDurationMs(v int32)`

SetDurationMs sets DurationMs field to given value.

### HasDurationMs

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) HasDurationMs() bool`

HasDurationMs returns a boolean if a field has been set.

### GetEasing

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) GetEasing() string`

GetEasing returns the Easing field if non-nil, zero value otherwise.

### GetEasingOk

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) GetEasingOk() (*string, bool)`

GetEasingOk returns a tuple with the Easing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEasing

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) SetEasing(v string)`

SetEasing sets Easing field to given value.

### HasEasing

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) HasEasing() bool`

HasEasing returns a boolean if a field has been set.

### GetStaggerMs

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) GetStaggerMs() int32`

GetStaggerMs returns the StaggerMs field if non-nil, zero value otherwise.

### GetStaggerMsOk

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) GetStaggerMsOk() (*int32, bool)`

GetStaggerMsOk returns a tuple with the StaggerMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStaggerMs

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) SetStaggerMs(v int32)`

SetStaggerMs sets StaggerMs field to given value.

### HasStaggerMs

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) HasStaggerMs() bool`

HasStaggerMs returns a boolean if a field has been set.

### GetThresholdPct

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) GetThresholdPct() int32`

GetThresholdPct returns the ThresholdPct field if non-nil, zero value otherwise.

### GetThresholdPctOk

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) GetThresholdPctOk() (*int32, bool)`

GetThresholdPctOk returns a tuple with the ThresholdPct field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThresholdPct

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) SetThresholdPct(v int32)`

SetThresholdPct sets ThresholdPct field to given value.

### HasThresholdPct

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) HasThresholdPct() bool`

HasThresholdPct returns a boolean if a field has been set.

### GetOnce

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) GetOnce() bool`

GetOnce returns the Once field if non-nil, zero value otherwise.

### GetOnceOk

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) GetOnceOk() (*bool, bool)`

GetOnceOk returns a tuple with the Once field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnce

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) SetOnce(v bool)`

SetOnce sets Once field to given value.

### HasOnce

`func (o *PagesThemeRequestThemeMotionRevealAnyOf) HasOnce() bool`

HasOnce returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


