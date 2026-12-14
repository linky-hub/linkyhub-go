# PagesThemeRequestThemeMotion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Level** | Pointer to **string** | none turns every effect off; visitors who prefer reduced motion always get none. | [optional] 
**Reveal** | Pointer to [**PagesThemeRequestThemeMotionReveal**](PagesThemeRequestThemeMotionReveal.md) |  | [optional] 
**ProgressBar** | Pointer to **bool** | A thin bar at the top that fills as the visitor scrolls. | [optional] 
**Progress** | Pointer to [**PagesThemeRequestThemeMotionProgress**](PagesThemeRequestThemeMotionProgress.md) |  | [optional] 
**Intro** | Pointer to **string** | A skippable opening: the avatar (logo) or the display name, once per visit. | [optional] 
**IntroSkip** | Pointer to **string** | The skip control: a themed pill button, a plain text link, or none (tapping anywhere or any key still skips). | [optional] 
**IntroSkipLabel** | Pointer to **string** |  | [optional] 
**IntroSkipPosition** | Pointer to **string** |  | [optional] 
**IntroDurationMs** | Pointer to **int32** | How long the intro shows before fading out. | [optional] 
**IntroRepeat** | Pointer to **string** | session: once per visit; always: on every page load. | [optional] 
**IntroStyle** | Pointer to [**PagesThemeRequestThemeMotionIntroStyle**](PagesThemeRequestThemeMotionIntroStyle.md) |  | [optional] 
**Cursor** | Pointer to **string** | Desktop only; the system cursor stays usable. | [optional] 
**CursorEmoji** | Pointer to **string** |  | [optional] 
**CursorStyle** | Pointer to [**PagesThemeRequestThemeMotionCursorStyle**](PagesThemeRequestThemeMotionCursorStyle.md) |  | [optional] 
**CursorTrail** | Pointer to **bool** | Fading dots behind the pointer; full level only. | [optional] 
**Trail** | Pointer to [**PagesThemeRequestThemeMotionTrail**](PagesThemeRequestThemeMotionTrail.md) |  | [optional] 
**Effects** | Pointer to **bool** | Global switch for effects (page defaults and every block style.effects); false turns them all off. | [optional] 
**EffectsPreset** | Pointer to **string** | A ready-made set of effects for the whole page (avatar, name, buttons, cards…). A block&#39;s own style.effects for a target wins there. | [optional] 
**EffectsDefaults** | Pointer to [**PagesThemeRequestThemeMotionEffectsDefaults**](PagesThemeRequestThemeMotionEffectsDefaults.md) |  | [optional] 
**EffectsIntensity** | Pointer to **float32** | Multiplies every effect&#39;s intensity; 0 turns them off. | [optional] 
**EffectsSpeed** | Pointer to **float32** | Speeds every effect up (2 &#x3D; twice as fast) or down (0.5 &#x3D; half speed). | [optional] 
**ColorSchemeToggle** | Pointer to **bool** | Legacy: same as scheme.toggle.enabled. | [optional] 
**Scheme** | Pointer to [**PagesThemeRequestThemeMotionScheme**](PagesThemeRequestThemeMotionScheme.md) |  | [optional] 

## Methods

### NewPagesThemeRequestThemeMotion

`func NewPagesThemeRequestThemeMotion() *PagesThemeRequestThemeMotion`

NewPagesThemeRequestThemeMotion instantiates a new PagesThemeRequestThemeMotion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesThemeRequestThemeMotionWithDefaults

`func NewPagesThemeRequestThemeMotionWithDefaults() *PagesThemeRequestThemeMotion`

NewPagesThemeRequestThemeMotionWithDefaults instantiates a new PagesThemeRequestThemeMotion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLevel

`func (o *PagesThemeRequestThemeMotion) GetLevel() string`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *PagesThemeRequestThemeMotion) GetLevelOk() (*string, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *PagesThemeRequestThemeMotion) SetLevel(v string)`

SetLevel sets Level field to given value.

### HasLevel

`func (o *PagesThemeRequestThemeMotion) HasLevel() bool`

HasLevel returns a boolean if a field has been set.

### GetReveal

`func (o *PagesThemeRequestThemeMotion) GetReveal() PagesThemeRequestThemeMotionReveal`

GetReveal returns the Reveal field if non-nil, zero value otherwise.

### GetRevealOk

`func (o *PagesThemeRequestThemeMotion) GetRevealOk() (*PagesThemeRequestThemeMotionReveal, bool)`

GetRevealOk returns a tuple with the Reveal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReveal

`func (o *PagesThemeRequestThemeMotion) SetReveal(v PagesThemeRequestThemeMotionReveal)`

SetReveal sets Reveal field to given value.

### HasReveal

`func (o *PagesThemeRequestThemeMotion) HasReveal() bool`

HasReveal returns a boolean if a field has been set.

### GetProgressBar

`func (o *PagesThemeRequestThemeMotion) GetProgressBar() bool`

GetProgressBar returns the ProgressBar field if non-nil, zero value otherwise.

### GetProgressBarOk

`func (o *PagesThemeRequestThemeMotion) GetProgressBarOk() (*bool, bool)`

GetProgressBarOk returns a tuple with the ProgressBar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgressBar

`func (o *PagesThemeRequestThemeMotion) SetProgressBar(v bool)`

SetProgressBar sets ProgressBar field to given value.

### HasProgressBar

`func (o *PagesThemeRequestThemeMotion) HasProgressBar() bool`

HasProgressBar returns a boolean if a field has been set.

### GetProgress

`func (o *PagesThemeRequestThemeMotion) GetProgress() PagesThemeRequestThemeMotionProgress`

GetProgress returns the Progress field if non-nil, zero value otherwise.

### GetProgressOk

`func (o *PagesThemeRequestThemeMotion) GetProgressOk() (*PagesThemeRequestThemeMotionProgress, bool)`

GetProgressOk returns a tuple with the Progress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgress

`func (o *PagesThemeRequestThemeMotion) SetProgress(v PagesThemeRequestThemeMotionProgress)`

SetProgress sets Progress field to given value.

### HasProgress

`func (o *PagesThemeRequestThemeMotion) HasProgress() bool`

HasProgress returns a boolean if a field has been set.

### GetIntro

`func (o *PagesThemeRequestThemeMotion) GetIntro() string`

GetIntro returns the Intro field if non-nil, zero value otherwise.

### GetIntroOk

`func (o *PagesThemeRequestThemeMotion) GetIntroOk() (*string, bool)`

GetIntroOk returns a tuple with the Intro field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntro

`func (o *PagesThemeRequestThemeMotion) SetIntro(v string)`

SetIntro sets Intro field to given value.

### HasIntro

`func (o *PagesThemeRequestThemeMotion) HasIntro() bool`

HasIntro returns a boolean if a field has been set.

### GetIntroSkip

`func (o *PagesThemeRequestThemeMotion) GetIntroSkip() string`

GetIntroSkip returns the IntroSkip field if non-nil, zero value otherwise.

### GetIntroSkipOk

`func (o *PagesThemeRequestThemeMotion) GetIntroSkipOk() (*string, bool)`

GetIntroSkipOk returns a tuple with the IntroSkip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntroSkip

`func (o *PagesThemeRequestThemeMotion) SetIntroSkip(v string)`

SetIntroSkip sets IntroSkip field to given value.

### HasIntroSkip

`func (o *PagesThemeRequestThemeMotion) HasIntroSkip() bool`

HasIntroSkip returns a boolean if a field has been set.

### GetIntroSkipLabel

`func (o *PagesThemeRequestThemeMotion) GetIntroSkipLabel() string`

GetIntroSkipLabel returns the IntroSkipLabel field if non-nil, zero value otherwise.

### GetIntroSkipLabelOk

`func (o *PagesThemeRequestThemeMotion) GetIntroSkipLabelOk() (*string, bool)`

GetIntroSkipLabelOk returns a tuple with the IntroSkipLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntroSkipLabel

`func (o *PagesThemeRequestThemeMotion) SetIntroSkipLabel(v string)`

SetIntroSkipLabel sets IntroSkipLabel field to given value.

### HasIntroSkipLabel

`func (o *PagesThemeRequestThemeMotion) HasIntroSkipLabel() bool`

HasIntroSkipLabel returns a boolean if a field has been set.

### GetIntroSkipPosition

`func (o *PagesThemeRequestThemeMotion) GetIntroSkipPosition() string`

GetIntroSkipPosition returns the IntroSkipPosition field if non-nil, zero value otherwise.

### GetIntroSkipPositionOk

`func (o *PagesThemeRequestThemeMotion) GetIntroSkipPositionOk() (*string, bool)`

GetIntroSkipPositionOk returns a tuple with the IntroSkipPosition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntroSkipPosition

`func (o *PagesThemeRequestThemeMotion) SetIntroSkipPosition(v string)`

SetIntroSkipPosition sets IntroSkipPosition field to given value.

### HasIntroSkipPosition

`func (o *PagesThemeRequestThemeMotion) HasIntroSkipPosition() bool`

HasIntroSkipPosition returns a boolean if a field has been set.

### GetIntroDurationMs

`func (o *PagesThemeRequestThemeMotion) GetIntroDurationMs() int32`

GetIntroDurationMs returns the IntroDurationMs field if non-nil, zero value otherwise.

### GetIntroDurationMsOk

`func (o *PagesThemeRequestThemeMotion) GetIntroDurationMsOk() (*int32, bool)`

GetIntroDurationMsOk returns a tuple with the IntroDurationMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntroDurationMs

`func (o *PagesThemeRequestThemeMotion) SetIntroDurationMs(v int32)`

SetIntroDurationMs sets IntroDurationMs field to given value.

### HasIntroDurationMs

`func (o *PagesThemeRequestThemeMotion) HasIntroDurationMs() bool`

HasIntroDurationMs returns a boolean if a field has been set.

### GetIntroRepeat

`func (o *PagesThemeRequestThemeMotion) GetIntroRepeat() string`

GetIntroRepeat returns the IntroRepeat field if non-nil, zero value otherwise.

### GetIntroRepeatOk

`func (o *PagesThemeRequestThemeMotion) GetIntroRepeatOk() (*string, bool)`

GetIntroRepeatOk returns a tuple with the IntroRepeat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntroRepeat

`func (o *PagesThemeRequestThemeMotion) SetIntroRepeat(v string)`

SetIntroRepeat sets IntroRepeat field to given value.

### HasIntroRepeat

`func (o *PagesThemeRequestThemeMotion) HasIntroRepeat() bool`

HasIntroRepeat returns a boolean if a field has been set.

### GetIntroStyle

`func (o *PagesThemeRequestThemeMotion) GetIntroStyle() PagesThemeRequestThemeMotionIntroStyle`

GetIntroStyle returns the IntroStyle field if non-nil, zero value otherwise.

### GetIntroStyleOk

`func (o *PagesThemeRequestThemeMotion) GetIntroStyleOk() (*PagesThemeRequestThemeMotionIntroStyle, bool)`

GetIntroStyleOk returns a tuple with the IntroStyle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntroStyle

`func (o *PagesThemeRequestThemeMotion) SetIntroStyle(v PagesThemeRequestThemeMotionIntroStyle)`

SetIntroStyle sets IntroStyle field to given value.

### HasIntroStyle

`func (o *PagesThemeRequestThemeMotion) HasIntroStyle() bool`

HasIntroStyle returns a boolean if a field has been set.

### GetCursor

`func (o *PagesThemeRequestThemeMotion) GetCursor() string`

GetCursor returns the Cursor field if non-nil, zero value otherwise.

### GetCursorOk

`func (o *PagesThemeRequestThemeMotion) GetCursorOk() (*string, bool)`

GetCursorOk returns a tuple with the Cursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCursor

`func (o *PagesThemeRequestThemeMotion) SetCursor(v string)`

SetCursor sets Cursor field to given value.

### HasCursor

`func (o *PagesThemeRequestThemeMotion) HasCursor() bool`

HasCursor returns a boolean if a field has been set.

### GetCursorEmoji

`func (o *PagesThemeRequestThemeMotion) GetCursorEmoji() string`

GetCursorEmoji returns the CursorEmoji field if non-nil, zero value otherwise.

### GetCursorEmojiOk

`func (o *PagesThemeRequestThemeMotion) GetCursorEmojiOk() (*string, bool)`

GetCursorEmojiOk returns a tuple with the CursorEmoji field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCursorEmoji

`func (o *PagesThemeRequestThemeMotion) SetCursorEmoji(v string)`

SetCursorEmoji sets CursorEmoji field to given value.

### HasCursorEmoji

`func (o *PagesThemeRequestThemeMotion) HasCursorEmoji() bool`

HasCursorEmoji returns a boolean if a field has been set.

### GetCursorStyle

`func (o *PagesThemeRequestThemeMotion) GetCursorStyle() PagesThemeRequestThemeMotionCursorStyle`

GetCursorStyle returns the CursorStyle field if non-nil, zero value otherwise.

### GetCursorStyleOk

`func (o *PagesThemeRequestThemeMotion) GetCursorStyleOk() (*PagesThemeRequestThemeMotionCursorStyle, bool)`

GetCursorStyleOk returns a tuple with the CursorStyle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCursorStyle

`func (o *PagesThemeRequestThemeMotion) SetCursorStyle(v PagesThemeRequestThemeMotionCursorStyle)`

SetCursorStyle sets CursorStyle field to given value.

### HasCursorStyle

`func (o *PagesThemeRequestThemeMotion) HasCursorStyle() bool`

HasCursorStyle returns a boolean if a field has been set.

### GetCursorTrail

`func (o *PagesThemeRequestThemeMotion) GetCursorTrail() bool`

GetCursorTrail returns the CursorTrail field if non-nil, zero value otherwise.

### GetCursorTrailOk

`func (o *PagesThemeRequestThemeMotion) GetCursorTrailOk() (*bool, bool)`

GetCursorTrailOk returns a tuple with the CursorTrail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCursorTrail

`func (o *PagesThemeRequestThemeMotion) SetCursorTrail(v bool)`

SetCursorTrail sets CursorTrail field to given value.

### HasCursorTrail

`func (o *PagesThemeRequestThemeMotion) HasCursorTrail() bool`

HasCursorTrail returns a boolean if a field has been set.

### GetTrail

`func (o *PagesThemeRequestThemeMotion) GetTrail() PagesThemeRequestThemeMotionTrail`

GetTrail returns the Trail field if non-nil, zero value otherwise.

### GetTrailOk

`func (o *PagesThemeRequestThemeMotion) GetTrailOk() (*PagesThemeRequestThemeMotionTrail, bool)`

GetTrailOk returns a tuple with the Trail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrail

`func (o *PagesThemeRequestThemeMotion) SetTrail(v PagesThemeRequestThemeMotionTrail)`

SetTrail sets Trail field to given value.

### HasTrail

`func (o *PagesThemeRequestThemeMotion) HasTrail() bool`

HasTrail returns a boolean if a field has been set.

### GetEffects

`func (o *PagesThemeRequestThemeMotion) GetEffects() bool`

GetEffects returns the Effects field if non-nil, zero value otherwise.

### GetEffectsOk

`func (o *PagesThemeRequestThemeMotion) GetEffectsOk() (*bool, bool)`

GetEffectsOk returns a tuple with the Effects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffects

`func (o *PagesThemeRequestThemeMotion) SetEffects(v bool)`

SetEffects sets Effects field to given value.

### HasEffects

`func (o *PagesThemeRequestThemeMotion) HasEffects() bool`

HasEffects returns a boolean if a field has been set.

### GetEffectsPreset

`func (o *PagesThemeRequestThemeMotion) GetEffectsPreset() string`

GetEffectsPreset returns the EffectsPreset field if non-nil, zero value otherwise.

### GetEffectsPresetOk

`func (o *PagesThemeRequestThemeMotion) GetEffectsPresetOk() (*string, bool)`

GetEffectsPresetOk returns a tuple with the EffectsPreset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectsPreset

`func (o *PagesThemeRequestThemeMotion) SetEffectsPreset(v string)`

SetEffectsPreset sets EffectsPreset field to given value.

### HasEffectsPreset

`func (o *PagesThemeRequestThemeMotion) HasEffectsPreset() bool`

HasEffectsPreset returns a boolean if a field has been set.

### GetEffectsDefaults

`func (o *PagesThemeRequestThemeMotion) GetEffectsDefaults() PagesThemeRequestThemeMotionEffectsDefaults`

GetEffectsDefaults returns the EffectsDefaults field if non-nil, zero value otherwise.

### GetEffectsDefaultsOk

`func (o *PagesThemeRequestThemeMotion) GetEffectsDefaultsOk() (*PagesThemeRequestThemeMotionEffectsDefaults, bool)`

GetEffectsDefaultsOk returns a tuple with the EffectsDefaults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectsDefaults

`func (o *PagesThemeRequestThemeMotion) SetEffectsDefaults(v PagesThemeRequestThemeMotionEffectsDefaults)`

SetEffectsDefaults sets EffectsDefaults field to given value.

### HasEffectsDefaults

`func (o *PagesThemeRequestThemeMotion) HasEffectsDefaults() bool`

HasEffectsDefaults returns a boolean if a field has been set.

### GetEffectsIntensity

`func (o *PagesThemeRequestThemeMotion) GetEffectsIntensity() float32`

GetEffectsIntensity returns the EffectsIntensity field if non-nil, zero value otherwise.

### GetEffectsIntensityOk

`func (o *PagesThemeRequestThemeMotion) GetEffectsIntensityOk() (*float32, bool)`

GetEffectsIntensityOk returns a tuple with the EffectsIntensity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectsIntensity

`func (o *PagesThemeRequestThemeMotion) SetEffectsIntensity(v float32)`

SetEffectsIntensity sets EffectsIntensity field to given value.

### HasEffectsIntensity

`func (o *PagesThemeRequestThemeMotion) HasEffectsIntensity() bool`

HasEffectsIntensity returns a boolean if a field has been set.

### GetEffectsSpeed

`func (o *PagesThemeRequestThemeMotion) GetEffectsSpeed() float32`

GetEffectsSpeed returns the EffectsSpeed field if non-nil, zero value otherwise.

### GetEffectsSpeedOk

`func (o *PagesThemeRequestThemeMotion) GetEffectsSpeedOk() (*float32, bool)`

GetEffectsSpeedOk returns a tuple with the EffectsSpeed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectsSpeed

`func (o *PagesThemeRequestThemeMotion) SetEffectsSpeed(v float32)`

SetEffectsSpeed sets EffectsSpeed field to given value.

### HasEffectsSpeed

`func (o *PagesThemeRequestThemeMotion) HasEffectsSpeed() bool`

HasEffectsSpeed returns a boolean if a field has been set.

### GetColorSchemeToggle

`func (o *PagesThemeRequestThemeMotion) GetColorSchemeToggle() bool`

GetColorSchemeToggle returns the ColorSchemeToggle field if non-nil, zero value otherwise.

### GetColorSchemeToggleOk

`func (o *PagesThemeRequestThemeMotion) GetColorSchemeToggleOk() (*bool, bool)`

GetColorSchemeToggleOk returns a tuple with the ColorSchemeToggle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColorSchemeToggle

`func (o *PagesThemeRequestThemeMotion) SetColorSchemeToggle(v bool)`

SetColorSchemeToggle sets ColorSchemeToggle field to given value.

### HasColorSchemeToggle

`func (o *PagesThemeRequestThemeMotion) HasColorSchemeToggle() bool`

HasColorSchemeToggle returns a boolean if a field has been set.

### GetScheme

`func (o *PagesThemeRequestThemeMotion) GetScheme() PagesThemeRequestThemeMotionScheme`

GetScheme returns the Scheme field if non-nil, zero value otherwise.

### GetSchemeOk

`func (o *PagesThemeRequestThemeMotion) GetSchemeOk() (*PagesThemeRequestThemeMotionScheme, bool)`

GetSchemeOk returns a tuple with the Scheme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheme

`func (o *PagesThemeRequestThemeMotion) SetScheme(v PagesThemeRequestThemeMotionScheme)`

SetScheme sets Scheme field to given value.

### HasScheme

`func (o *PagesThemeRequestThemeMotion) HasScheme() bool`

HasScheme returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


