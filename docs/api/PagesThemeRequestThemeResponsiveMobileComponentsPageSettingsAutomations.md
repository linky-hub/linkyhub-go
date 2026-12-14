# PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**WelcomeEmail** | Pointer to **bool** | Email new newsletter subscribers once they join. Default false. | [optional] 
**WelcomeSubject** | Pointer to **string** | Welcome email subject. {name} &#x3D; your name. Default “Welcome — thanks for subscribing to {name}”. | [optional] 
**WelcomeBody** | Pointer to **string** | Welcome email text. {name}, {page} (your page link). Default a short thank-you. | [optional] 
**AbandonedCheckout** | Pointer to **bool** | Email buyers who started a checkout and did not pay. Default false. | [optional] 
**AbandonedDelayMinutes** | Pointer to **int32** | How long after the checkout started. Default 60. | [optional] 
**AbandonedSubject** | Pointer to **string** | Reminder subject. {product}, {name}. Default “Still thinking about {product}?”. | [optional] 
**AbandonedBody** | Pointer to **string** | Reminder text. {product}, {name}, {page}. Default a short nudge with the page link. | [optional] 

## Methods

### NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations

`func NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations() *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations`

NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomationsWithDefaults

`func NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomationsWithDefaults() *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations`

NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomationsWithDefaults instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetWelcomeEmail

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) GetWelcomeEmail() bool`

GetWelcomeEmail returns the WelcomeEmail field if non-nil, zero value otherwise.

### GetWelcomeEmailOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) GetWelcomeEmailOk() (*bool, bool)`

GetWelcomeEmailOk returns a tuple with the WelcomeEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWelcomeEmail

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) SetWelcomeEmail(v bool)`

SetWelcomeEmail sets WelcomeEmail field to given value.

### HasWelcomeEmail

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) HasWelcomeEmail() bool`

HasWelcomeEmail returns a boolean if a field has been set.

### GetWelcomeSubject

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) GetWelcomeSubject() string`

GetWelcomeSubject returns the WelcomeSubject field if non-nil, zero value otherwise.

### GetWelcomeSubjectOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) GetWelcomeSubjectOk() (*string, bool)`

GetWelcomeSubjectOk returns a tuple with the WelcomeSubject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWelcomeSubject

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) SetWelcomeSubject(v string)`

SetWelcomeSubject sets WelcomeSubject field to given value.

### HasWelcomeSubject

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) HasWelcomeSubject() bool`

HasWelcomeSubject returns a boolean if a field has been set.

### GetWelcomeBody

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) GetWelcomeBody() string`

GetWelcomeBody returns the WelcomeBody field if non-nil, zero value otherwise.

### GetWelcomeBodyOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) GetWelcomeBodyOk() (*string, bool)`

GetWelcomeBodyOk returns a tuple with the WelcomeBody field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWelcomeBody

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) SetWelcomeBody(v string)`

SetWelcomeBody sets WelcomeBody field to given value.

### HasWelcomeBody

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) HasWelcomeBody() bool`

HasWelcomeBody returns a boolean if a field has been set.

### GetAbandonedCheckout

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) GetAbandonedCheckout() bool`

GetAbandonedCheckout returns the AbandonedCheckout field if non-nil, zero value otherwise.

### GetAbandonedCheckoutOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) GetAbandonedCheckoutOk() (*bool, bool)`

GetAbandonedCheckoutOk returns a tuple with the AbandonedCheckout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbandonedCheckout

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) SetAbandonedCheckout(v bool)`

SetAbandonedCheckout sets AbandonedCheckout field to given value.

### HasAbandonedCheckout

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) HasAbandonedCheckout() bool`

HasAbandonedCheckout returns a boolean if a field has been set.

### GetAbandonedDelayMinutes

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) GetAbandonedDelayMinutes() int32`

GetAbandonedDelayMinutes returns the AbandonedDelayMinutes field if non-nil, zero value otherwise.

### GetAbandonedDelayMinutesOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) GetAbandonedDelayMinutesOk() (*int32, bool)`

GetAbandonedDelayMinutesOk returns a tuple with the AbandonedDelayMinutes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbandonedDelayMinutes

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) SetAbandonedDelayMinutes(v int32)`

SetAbandonedDelayMinutes sets AbandonedDelayMinutes field to given value.

### HasAbandonedDelayMinutes

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) HasAbandonedDelayMinutes() bool`

HasAbandonedDelayMinutes returns a boolean if a field has been set.

### GetAbandonedSubject

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) GetAbandonedSubject() string`

GetAbandonedSubject returns the AbandonedSubject field if non-nil, zero value otherwise.

### GetAbandonedSubjectOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) GetAbandonedSubjectOk() (*string, bool)`

GetAbandonedSubjectOk returns a tuple with the AbandonedSubject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbandonedSubject

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) SetAbandonedSubject(v string)`

SetAbandonedSubject sets AbandonedSubject field to given value.

### HasAbandonedSubject

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) HasAbandonedSubject() bool`

HasAbandonedSubject returns a boolean if a field has been set.

### GetAbandonedBody

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) GetAbandonedBody() string`

GetAbandonedBody returns the AbandonedBody field if non-nil, zero value otherwise.

### GetAbandonedBodyOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) GetAbandonedBodyOk() (*string, bool)`

GetAbandonedBodyOk returns a tuple with the AbandonedBody field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbandonedBody

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) SetAbandonedBody(v string)`

SetAbandonedBody sets AbandonedBody field to given value.

### HasAbandonedBody

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsAutomations) HasAbandonedBody() bool`

HasAbandonedBody returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


