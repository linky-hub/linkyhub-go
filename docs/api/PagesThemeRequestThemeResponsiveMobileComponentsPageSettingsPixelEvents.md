# PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PageView** | Pointer to **bool** | Send the page-view event. Default true. | [optional] 
**LinkClick** | Pointer to **bool** | Send a conversion event when a visitor opens a link. Default false. | [optional] 
**LinkClickEvent** | Pointer to **string** | Which standard event a link click sends (mapped to each provider’s name). Default ViewContent. | [optional] 
**EmailSignup** | Pointer to **bool** | Send a Lead event when a visitor signs up to the newsletter. Default false. | [optional] 
**Checkout** | Pointer to **bool** | Send an InitiateCheckout event when a visitor starts a checkout. Default false. | [optional] 
**Purchase** | Pointer to **bool** | Send a Purchase event (value and currency) from the order page once a payment completes. Default false. | [optional] 
**ServerSide** | Pointer to **bool** | Also send Lead and Purchase from the server (Meta CAPI, TikTok Events API, GA4 Measurement Protocol, Pinterest, Snap, Reddit) for pixels with a server token, only with marketing consent; deduplicated by event id. Default false. | [optional] 

## Methods

### NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents

`func NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents() *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents`

NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEventsWithDefaults

`func NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEventsWithDefaults() *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents`

NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEventsWithDefaults instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPageView

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) GetPageView() bool`

GetPageView returns the PageView field if non-nil, zero value otherwise.

### GetPageViewOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) GetPageViewOk() (*bool, bool)`

GetPageViewOk returns a tuple with the PageView field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageView

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) SetPageView(v bool)`

SetPageView sets PageView field to given value.

### HasPageView

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) HasPageView() bool`

HasPageView returns a boolean if a field has been set.

### GetLinkClick

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) GetLinkClick() bool`

GetLinkClick returns the LinkClick field if non-nil, zero value otherwise.

### GetLinkClickOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) GetLinkClickOk() (*bool, bool)`

GetLinkClickOk returns a tuple with the LinkClick field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkClick

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) SetLinkClick(v bool)`

SetLinkClick sets LinkClick field to given value.

### HasLinkClick

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) HasLinkClick() bool`

HasLinkClick returns a boolean if a field has been set.

### GetLinkClickEvent

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) GetLinkClickEvent() string`

GetLinkClickEvent returns the LinkClickEvent field if non-nil, zero value otherwise.

### GetLinkClickEventOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) GetLinkClickEventOk() (*string, bool)`

GetLinkClickEventOk returns a tuple with the LinkClickEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkClickEvent

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) SetLinkClickEvent(v string)`

SetLinkClickEvent sets LinkClickEvent field to given value.

### HasLinkClickEvent

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) HasLinkClickEvent() bool`

HasLinkClickEvent returns a boolean if a field has been set.

### GetEmailSignup

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) GetEmailSignup() bool`

GetEmailSignup returns the EmailSignup field if non-nil, zero value otherwise.

### GetEmailSignupOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) GetEmailSignupOk() (*bool, bool)`

GetEmailSignupOk returns a tuple with the EmailSignup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailSignup

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) SetEmailSignup(v bool)`

SetEmailSignup sets EmailSignup field to given value.

### HasEmailSignup

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) HasEmailSignup() bool`

HasEmailSignup returns a boolean if a field has been set.

### GetCheckout

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) GetCheckout() bool`

GetCheckout returns the Checkout field if non-nil, zero value otherwise.

### GetCheckoutOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) GetCheckoutOk() (*bool, bool)`

GetCheckoutOk returns a tuple with the Checkout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckout

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) SetCheckout(v bool)`

SetCheckout sets Checkout field to given value.

### HasCheckout

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) HasCheckout() bool`

HasCheckout returns a boolean if a field has been set.

### GetPurchase

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) GetPurchase() bool`

GetPurchase returns the Purchase field if non-nil, zero value otherwise.

### GetPurchaseOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) GetPurchaseOk() (*bool, bool)`

GetPurchaseOk returns a tuple with the Purchase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurchase

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) SetPurchase(v bool)`

SetPurchase sets Purchase field to given value.

### HasPurchase

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) HasPurchase() bool`

HasPurchase returns a boolean if a field has been set.

### GetServerSide

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) GetServerSide() bool`

GetServerSide returns the ServerSide field if non-nil, zero value otherwise.

### GetServerSideOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) GetServerSideOk() (*bool, bool)`

GetServerSideOk returns a tuple with the ServerSide field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerSide

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) SetServerSide(v bool)`

SetServerSide sets ServerSide field to given value.

### HasServerSide

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsPixelEvents) HasServerSide() bool`

HasServerSide returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


