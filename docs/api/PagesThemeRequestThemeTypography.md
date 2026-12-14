# PagesThemeRequestThemeTypography

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**HeadingFont** | Pointer to **string** |  | [optional] 
**ButtonFont** | Pointer to **string** |  | [optional] 
**NameSize** | Pointer to **int32** | Number in px, 14 to 72. | [optional] 
**BodySize** | Pointer to **int32** | Number in px, 12 to 22. | [optional] 
**ButtonSize** | Pointer to **int32** | Number in px, 12 to 22. | [optional] 
**HeadingSize** | Pointer to **int32** | Block titles and section headings (h2, h3). Absent &#x3D; each one&#39;s built-in size. | [optional] 
**BioSize** | Pointer to **int32** | Number in px, 11 to 24. | [optional] 
**CaptionSize** | Pointer to **int32** | Image and media captions. | [optional] 
**HeadingWeight** | Pointer to **string** |  | [optional] 
**BodyWeight** | Pointer to **string** |  | [optional] 
**NameWeight** | Pointer to **string** |  | [optional] 
**ButtonWeight** | Pointer to **string** | Link buttons. | [optional] 
**NameCase** | Pointer to **string** |  | [optional] 
**HeadingCase** | Pointer to **string** |  | [optional] 
**TextWrap** | Pointer to **string** | balance evens out heading lines; pretty avoids a lone last word in paragraphs. Absent &#x3D; auto. | [optional] 
**LineHeight** | Pointer to **float32** | Number in × the font size (unitless), 1 to 2.2. | [optional] 
**LetterSpacing** | Pointer to **float32** | Number in em, -0.05 to 0.3. | [optional] 
**HeadingLetterSpacing** | Pointer to **float32** | Number in em, -0.05 to 0.3. | [optional] 
**CustomFonts** | Pointer to [**[]PagesThemeRequestThemeTypographyCustomFontsInner**](PagesThemeRequestThemeTypographyCustomFontsInner.md) | Uploaded fonts; several files may share a family (one per weight/style). | [optional] 

## Methods

### NewPagesThemeRequestThemeTypography

`func NewPagesThemeRequestThemeTypography() *PagesThemeRequestThemeTypography`

NewPagesThemeRequestThemeTypography instantiates a new PagesThemeRequestThemeTypography object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesThemeRequestThemeTypographyWithDefaults

`func NewPagesThemeRequestThemeTypographyWithDefaults() *PagesThemeRequestThemeTypography`

NewPagesThemeRequestThemeTypographyWithDefaults instantiates a new PagesThemeRequestThemeTypography object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHeadingFont

`func (o *PagesThemeRequestThemeTypography) GetHeadingFont() string`

GetHeadingFont returns the HeadingFont field if non-nil, zero value otherwise.

### GetHeadingFontOk

`func (o *PagesThemeRequestThemeTypography) GetHeadingFontOk() (*string, bool)`

GetHeadingFontOk returns a tuple with the HeadingFont field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeadingFont

`func (o *PagesThemeRequestThemeTypography) SetHeadingFont(v string)`

SetHeadingFont sets HeadingFont field to given value.

### HasHeadingFont

`func (o *PagesThemeRequestThemeTypography) HasHeadingFont() bool`

HasHeadingFont returns a boolean if a field has been set.

### GetButtonFont

`func (o *PagesThemeRequestThemeTypography) GetButtonFont() string`

GetButtonFont returns the ButtonFont field if non-nil, zero value otherwise.

### GetButtonFontOk

`func (o *PagesThemeRequestThemeTypography) GetButtonFontOk() (*string, bool)`

GetButtonFontOk returns a tuple with the ButtonFont field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetButtonFont

`func (o *PagesThemeRequestThemeTypography) SetButtonFont(v string)`

SetButtonFont sets ButtonFont field to given value.

### HasButtonFont

`func (o *PagesThemeRequestThemeTypography) HasButtonFont() bool`

HasButtonFont returns a boolean if a field has been set.

### GetNameSize

`func (o *PagesThemeRequestThemeTypography) GetNameSize() int32`

GetNameSize returns the NameSize field if non-nil, zero value otherwise.

### GetNameSizeOk

`func (o *PagesThemeRequestThemeTypography) GetNameSizeOk() (*int32, bool)`

GetNameSizeOk returns a tuple with the NameSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNameSize

`func (o *PagesThemeRequestThemeTypography) SetNameSize(v int32)`

SetNameSize sets NameSize field to given value.

### HasNameSize

`func (o *PagesThemeRequestThemeTypography) HasNameSize() bool`

HasNameSize returns a boolean if a field has been set.

### GetBodySize

`func (o *PagesThemeRequestThemeTypography) GetBodySize() int32`

GetBodySize returns the BodySize field if non-nil, zero value otherwise.

### GetBodySizeOk

`func (o *PagesThemeRequestThemeTypography) GetBodySizeOk() (*int32, bool)`

GetBodySizeOk returns a tuple with the BodySize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBodySize

`func (o *PagesThemeRequestThemeTypography) SetBodySize(v int32)`

SetBodySize sets BodySize field to given value.

### HasBodySize

`func (o *PagesThemeRequestThemeTypography) HasBodySize() bool`

HasBodySize returns a boolean if a field has been set.

### GetButtonSize

`func (o *PagesThemeRequestThemeTypography) GetButtonSize() int32`

GetButtonSize returns the ButtonSize field if non-nil, zero value otherwise.

### GetButtonSizeOk

`func (o *PagesThemeRequestThemeTypography) GetButtonSizeOk() (*int32, bool)`

GetButtonSizeOk returns a tuple with the ButtonSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetButtonSize

`func (o *PagesThemeRequestThemeTypography) SetButtonSize(v int32)`

SetButtonSize sets ButtonSize field to given value.

### HasButtonSize

`func (o *PagesThemeRequestThemeTypography) HasButtonSize() bool`

HasButtonSize returns a boolean if a field has been set.

### GetHeadingSize

`func (o *PagesThemeRequestThemeTypography) GetHeadingSize() int32`

GetHeadingSize returns the HeadingSize field if non-nil, zero value otherwise.

### GetHeadingSizeOk

`func (o *PagesThemeRequestThemeTypography) GetHeadingSizeOk() (*int32, bool)`

GetHeadingSizeOk returns a tuple with the HeadingSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeadingSize

`func (o *PagesThemeRequestThemeTypography) SetHeadingSize(v int32)`

SetHeadingSize sets HeadingSize field to given value.

### HasHeadingSize

`func (o *PagesThemeRequestThemeTypography) HasHeadingSize() bool`

HasHeadingSize returns a boolean if a field has been set.

### GetBioSize

`func (o *PagesThemeRequestThemeTypography) GetBioSize() int32`

GetBioSize returns the BioSize field if non-nil, zero value otherwise.

### GetBioSizeOk

`func (o *PagesThemeRequestThemeTypography) GetBioSizeOk() (*int32, bool)`

GetBioSizeOk returns a tuple with the BioSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBioSize

`func (o *PagesThemeRequestThemeTypography) SetBioSize(v int32)`

SetBioSize sets BioSize field to given value.

### HasBioSize

`func (o *PagesThemeRequestThemeTypography) HasBioSize() bool`

HasBioSize returns a boolean if a field has been set.

### GetCaptionSize

`func (o *PagesThemeRequestThemeTypography) GetCaptionSize() int32`

GetCaptionSize returns the CaptionSize field if non-nil, zero value otherwise.

### GetCaptionSizeOk

`func (o *PagesThemeRequestThemeTypography) GetCaptionSizeOk() (*int32, bool)`

GetCaptionSizeOk returns a tuple with the CaptionSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaptionSize

`func (o *PagesThemeRequestThemeTypography) SetCaptionSize(v int32)`

SetCaptionSize sets CaptionSize field to given value.

### HasCaptionSize

`func (o *PagesThemeRequestThemeTypography) HasCaptionSize() bool`

HasCaptionSize returns a boolean if a field has been set.

### GetHeadingWeight

`func (o *PagesThemeRequestThemeTypography) GetHeadingWeight() string`

GetHeadingWeight returns the HeadingWeight field if non-nil, zero value otherwise.

### GetHeadingWeightOk

`func (o *PagesThemeRequestThemeTypography) GetHeadingWeightOk() (*string, bool)`

GetHeadingWeightOk returns a tuple with the HeadingWeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeadingWeight

`func (o *PagesThemeRequestThemeTypography) SetHeadingWeight(v string)`

SetHeadingWeight sets HeadingWeight field to given value.

### HasHeadingWeight

`func (o *PagesThemeRequestThemeTypography) HasHeadingWeight() bool`

HasHeadingWeight returns a boolean if a field has been set.

### GetBodyWeight

`func (o *PagesThemeRequestThemeTypography) GetBodyWeight() string`

GetBodyWeight returns the BodyWeight field if non-nil, zero value otherwise.

### GetBodyWeightOk

`func (o *PagesThemeRequestThemeTypography) GetBodyWeightOk() (*string, bool)`

GetBodyWeightOk returns a tuple with the BodyWeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBodyWeight

`func (o *PagesThemeRequestThemeTypography) SetBodyWeight(v string)`

SetBodyWeight sets BodyWeight field to given value.

### HasBodyWeight

`func (o *PagesThemeRequestThemeTypography) HasBodyWeight() bool`

HasBodyWeight returns a boolean if a field has been set.

### GetNameWeight

`func (o *PagesThemeRequestThemeTypography) GetNameWeight() string`

GetNameWeight returns the NameWeight field if non-nil, zero value otherwise.

### GetNameWeightOk

`func (o *PagesThemeRequestThemeTypography) GetNameWeightOk() (*string, bool)`

GetNameWeightOk returns a tuple with the NameWeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNameWeight

`func (o *PagesThemeRequestThemeTypography) SetNameWeight(v string)`

SetNameWeight sets NameWeight field to given value.

### HasNameWeight

`func (o *PagesThemeRequestThemeTypography) HasNameWeight() bool`

HasNameWeight returns a boolean if a field has been set.

### GetButtonWeight

`func (o *PagesThemeRequestThemeTypography) GetButtonWeight() string`

GetButtonWeight returns the ButtonWeight field if non-nil, zero value otherwise.

### GetButtonWeightOk

`func (o *PagesThemeRequestThemeTypography) GetButtonWeightOk() (*string, bool)`

GetButtonWeightOk returns a tuple with the ButtonWeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetButtonWeight

`func (o *PagesThemeRequestThemeTypography) SetButtonWeight(v string)`

SetButtonWeight sets ButtonWeight field to given value.

### HasButtonWeight

`func (o *PagesThemeRequestThemeTypography) HasButtonWeight() bool`

HasButtonWeight returns a boolean if a field has been set.

### GetNameCase

`func (o *PagesThemeRequestThemeTypography) GetNameCase() string`

GetNameCase returns the NameCase field if non-nil, zero value otherwise.

### GetNameCaseOk

`func (o *PagesThemeRequestThemeTypography) GetNameCaseOk() (*string, bool)`

GetNameCaseOk returns a tuple with the NameCase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNameCase

`func (o *PagesThemeRequestThemeTypography) SetNameCase(v string)`

SetNameCase sets NameCase field to given value.

### HasNameCase

`func (o *PagesThemeRequestThemeTypography) HasNameCase() bool`

HasNameCase returns a boolean if a field has been set.

### GetHeadingCase

`func (o *PagesThemeRequestThemeTypography) GetHeadingCase() string`

GetHeadingCase returns the HeadingCase field if non-nil, zero value otherwise.

### GetHeadingCaseOk

`func (o *PagesThemeRequestThemeTypography) GetHeadingCaseOk() (*string, bool)`

GetHeadingCaseOk returns a tuple with the HeadingCase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeadingCase

`func (o *PagesThemeRequestThemeTypography) SetHeadingCase(v string)`

SetHeadingCase sets HeadingCase field to given value.

### HasHeadingCase

`func (o *PagesThemeRequestThemeTypography) HasHeadingCase() bool`

HasHeadingCase returns a boolean if a field has been set.

### GetTextWrap

`func (o *PagesThemeRequestThemeTypography) GetTextWrap() string`

GetTextWrap returns the TextWrap field if non-nil, zero value otherwise.

### GetTextWrapOk

`func (o *PagesThemeRequestThemeTypography) GetTextWrapOk() (*string, bool)`

GetTextWrapOk returns a tuple with the TextWrap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTextWrap

`func (o *PagesThemeRequestThemeTypography) SetTextWrap(v string)`

SetTextWrap sets TextWrap field to given value.

### HasTextWrap

`func (o *PagesThemeRequestThemeTypography) HasTextWrap() bool`

HasTextWrap returns a boolean if a field has been set.

### GetLineHeight

`func (o *PagesThemeRequestThemeTypography) GetLineHeight() float32`

GetLineHeight returns the LineHeight field if non-nil, zero value otherwise.

### GetLineHeightOk

`func (o *PagesThemeRequestThemeTypography) GetLineHeightOk() (*float32, bool)`

GetLineHeightOk returns a tuple with the LineHeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLineHeight

`func (o *PagesThemeRequestThemeTypography) SetLineHeight(v float32)`

SetLineHeight sets LineHeight field to given value.

### HasLineHeight

`func (o *PagesThemeRequestThemeTypography) HasLineHeight() bool`

HasLineHeight returns a boolean if a field has been set.

### GetLetterSpacing

`func (o *PagesThemeRequestThemeTypography) GetLetterSpacing() float32`

GetLetterSpacing returns the LetterSpacing field if non-nil, zero value otherwise.

### GetLetterSpacingOk

`func (o *PagesThemeRequestThemeTypography) GetLetterSpacingOk() (*float32, bool)`

GetLetterSpacingOk returns a tuple with the LetterSpacing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLetterSpacing

`func (o *PagesThemeRequestThemeTypography) SetLetterSpacing(v float32)`

SetLetterSpacing sets LetterSpacing field to given value.

### HasLetterSpacing

`func (o *PagesThemeRequestThemeTypography) HasLetterSpacing() bool`

HasLetterSpacing returns a boolean if a field has been set.

### GetHeadingLetterSpacing

`func (o *PagesThemeRequestThemeTypography) GetHeadingLetterSpacing() float32`

GetHeadingLetterSpacing returns the HeadingLetterSpacing field if non-nil, zero value otherwise.

### GetHeadingLetterSpacingOk

`func (o *PagesThemeRequestThemeTypography) GetHeadingLetterSpacingOk() (*float32, bool)`

GetHeadingLetterSpacingOk returns a tuple with the HeadingLetterSpacing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeadingLetterSpacing

`func (o *PagesThemeRequestThemeTypography) SetHeadingLetterSpacing(v float32)`

SetHeadingLetterSpacing sets HeadingLetterSpacing field to given value.

### HasHeadingLetterSpacing

`func (o *PagesThemeRequestThemeTypography) HasHeadingLetterSpacing() bool`

HasHeadingLetterSpacing returns a boolean if a field has been set.

### GetCustomFonts

`func (o *PagesThemeRequestThemeTypography) GetCustomFonts() []PagesThemeRequestThemeTypographyCustomFontsInner`

GetCustomFonts returns the CustomFonts field if non-nil, zero value otherwise.

### GetCustomFontsOk

`func (o *PagesThemeRequestThemeTypography) GetCustomFontsOk() (*[]PagesThemeRequestThemeTypographyCustomFontsInner, bool)`

GetCustomFontsOk returns a tuple with the CustomFonts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomFonts

`func (o *PagesThemeRequestThemeTypography) SetCustomFonts(v []PagesThemeRequestThemeTypographyCustomFontsInner)`

SetCustomFonts sets CustomFonts field to given value.

### HasCustomFonts

`func (o *PagesThemeRequestThemeTypography) HasCustomFonts() bool`

HasCustomFonts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


