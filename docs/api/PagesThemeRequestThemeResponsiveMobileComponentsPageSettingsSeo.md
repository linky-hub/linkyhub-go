# PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Index** | Pointer to **bool** | Let search engines list the page. Default true (drafts and locked pages are never indexed). | [optional] 
**Follow** | Pointer to **bool** | Let search engines follow the page’s links. Default true. | [optional] 
**Noarchive** | Pointer to **bool** | Ask search engines not to keep a cached copy. Default false. | [optional] 
**Noimageindex** | Pointer to **bool** | Ask search engines not to index the page’s images. Default false. | [optional] 
**OgType** | Pointer to **string** | Open Graph type. Default profile. | [optional] 
**TwitterCard** | Pointer to **string** | X/Twitter card size. Default summary_large_image. | [optional] 
**TwitterHandle** | Pointer to **string** | The creator’s X handle (twitter:creator). | [optional] 
**OgImageAlt** | Pointer to **string** | Alt text of the share image. Default the page title. | [optional] 
**SiteName** | Pointer to **string** | og:site_name, {name}/{username} filled in. Default {name}. | [optional] 
**TwitterSite** | Pointer to **string** | twitter:site handle. Default none. | [optional] 
**LockedPreview** | Pointer to **string** | Password-protected pages: full shares name and bio as usual; minimal shares only the name. Default full. | [optional] 
**ShareImageHost** | Pointer to **string** | Served through your own site (proxy): site links the share image on your address (needs a proxy snippet copied after this option existed). Default linkyhub. | [optional] 
**SchemaType** | Pointer to **string** | What the page is about. Default Person. | [optional] 
**SchemaSameAs** | Pointer to **string** | auto: the social links become sameAs. Default auto. | [optional] 
**SchemaBlocks** | Pointer to **bool** | Include the blocks’ nodes (FAQ, products, events, reviews, videos, locations, releases). Default true. | [optional] 
**IncludeInSitemap** | Pointer to **bool** | List the page in sitemaps. Default true (never when not indexed). | [optional] 
**VerifyGoogle** | Pointer to **string** | google-site-verification content. | [optional] 
**VerifyBing** | Pointer to **string** | msvalidate.01 content. | [optional] 
**VerifyPinterest** | Pointer to **string** | p:domain_verify content. | [optional] 
**VerifyYandex** | Pointer to **string** | yandex-verification content. | [optional] 
**VerifyFacebook** | Pointer to **string** | facebook-domain-verification content. | [optional] 
**TitleSuffix** | Pointer to **string** | Appended to the title, e.g. \&quot; | Shop\&quot;. Default none. | [optional] 
**DescriptionMaxLength** | Pointer to **int32** | Trim the description at a word boundary to this length. Unset &#x3D; as written. | [optional] 
**OgLocale** | Pointer to **bool** | Emit og:locale and og:locale:alternate from the page’s languages. Default true. | [optional] 
**Canonical** | Pointer to **string** | auto: site URL &gt; custom domain &gt; Linky Hub URL; verified: like auto, but the site URL only once the site check has passed; url: canonicalUrl. Default auto. | [optional] 
**CanonicalUrl** | Pointer to **string** | The canonical when canonical is url. | [optional] 
**SiteRecheckDays** | Pointer to **int32** | canonical verified: re-run the site check this often (days); a site that no longer serves the page loses the mark. 0 &#x3D; never. Default 7. | [optional] 
**AiCrawlers** | Pointer to **string** | On a custom domain, robots.txt allows or blocks AI crawlers (GPTBot, ClaudeBot, PerplexityBot…). Default allow. | [optional] 
**LlmsTxt** | Pointer to **bool** | Serve an llms.txt for the page (/{username}/llms.txt, /llms.txt on a custom domain). Default false. | [optional] 
**IndexNow** | Pointer to **bool** | Tell IndexNow engines (Bing, Yandex…) when the page changes. Default false. | [optional] 
**RenameRedirectDays** | Pointer to **int32** | After a username change, the old /{username} redirects here for this many days. Default 0 (off). | [optional] 
**PreloadHero** | Pointer to **bool** | Load the header avatar first (fetchpriority&#x3D;high) for a faster LCP. Default false. | [optional] 
**ListInSitemap** | Pointer to **bool** | List the page in the linkyhub.net sitemap. Default false. | [optional] 
**SitemapPriority** | Pointer to **float32** | Sitemap priority, 0–1. Default 0.5 (not emitted when unset). | [optional] 
**FocusKeyword** | Pointer to **string** | Keyword the SEO checklist looks for in title, description, name and alt text. | [optional] 
**Checklist** | Pointer to **bool** | Show the SEO checklist in the editor. Default true. | [optional] 
**PublishWarnings** | Pointer to **bool** | Show the count of open SEO checklist items on the Publish button. Default true. | [optional] 
**PreviewTargets** | Pointer to **string** | Previews in the SEO tab: all (Google, iMessage, X), google, share (iMessage and X) or none. Default all. | [optional] 
**StructuredData** | Pointer to **bool** | One schema.org JSON-LD graph: ProfilePage and its entity, plus FAQ, products, events, reviews, videos, releases and locations from blocks (schemaBlocks; each block can opt out). Default false. | [optional] 

## Methods

### NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo

`func NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo() *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo`

NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeoWithDefaults

`func NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeoWithDefaults() *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo`

NewPagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeoWithDefaults instantiates a new PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIndex

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetIndex() bool`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetIndexOk() (*bool, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetIndex(v bool)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetFollow

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetFollow() bool`

GetFollow returns the Follow field if non-nil, zero value otherwise.

### GetFollowOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetFollowOk() (*bool, bool)`

GetFollowOk returns a tuple with the Follow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFollow

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetFollow(v bool)`

SetFollow sets Follow field to given value.

### HasFollow

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasFollow() bool`

HasFollow returns a boolean if a field has been set.

### GetNoarchive

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetNoarchive() bool`

GetNoarchive returns the Noarchive field if non-nil, zero value otherwise.

### GetNoarchiveOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetNoarchiveOk() (*bool, bool)`

GetNoarchiveOk returns a tuple with the Noarchive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNoarchive

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetNoarchive(v bool)`

SetNoarchive sets Noarchive field to given value.

### HasNoarchive

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasNoarchive() bool`

HasNoarchive returns a boolean if a field has been set.

### GetNoimageindex

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetNoimageindex() bool`

GetNoimageindex returns the Noimageindex field if non-nil, zero value otherwise.

### GetNoimageindexOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetNoimageindexOk() (*bool, bool)`

GetNoimageindexOk returns a tuple with the Noimageindex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNoimageindex

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetNoimageindex(v bool)`

SetNoimageindex sets Noimageindex field to given value.

### HasNoimageindex

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasNoimageindex() bool`

HasNoimageindex returns a boolean if a field has been set.

### GetOgType

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetOgType() string`

GetOgType returns the OgType field if non-nil, zero value otherwise.

### GetOgTypeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetOgTypeOk() (*string, bool)`

GetOgTypeOk returns a tuple with the OgType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOgType

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetOgType(v string)`

SetOgType sets OgType field to given value.

### HasOgType

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasOgType() bool`

HasOgType returns a boolean if a field has been set.

### GetTwitterCard

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetTwitterCard() string`

GetTwitterCard returns the TwitterCard field if non-nil, zero value otherwise.

### GetTwitterCardOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetTwitterCardOk() (*string, bool)`

GetTwitterCardOk returns a tuple with the TwitterCard field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTwitterCard

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetTwitterCard(v string)`

SetTwitterCard sets TwitterCard field to given value.

### HasTwitterCard

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasTwitterCard() bool`

HasTwitterCard returns a boolean if a field has been set.

### GetTwitterHandle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetTwitterHandle() string`

GetTwitterHandle returns the TwitterHandle field if non-nil, zero value otherwise.

### GetTwitterHandleOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetTwitterHandleOk() (*string, bool)`

GetTwitterHandleOk returns a tuple with the TwitterHandle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTwitterHandle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetTwitterHandle(v string)`

SetTwitterHandle sets TwitterHandle field to given value.

### HasTwitterHandle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasTwitterHandle() bool`

HasTwitterHandle returns a boolean if a field has been set.

### GetOgImageAlt

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetOgImageAlt() string`

GetOgImageAlt returns the OgImageAlt field if non-nil, zero value otherwise.

### GetOgImageAltOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetOgImageAltOk() (*string, bool)`

GetOgImageAltOk returns a tuple with the OgImageAlt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOgImageAlt

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetOgImageAlt(v string)`

SetOgImageAlt sets OgImageAlt field to given value.

### HasOgImageAlt

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasOgImageAlt() bool`

HasOgImageAlt returns a boolean if a field has been set.

### GetSiteName

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetSiteName() string`

GetSiteName returns the SiteName field if non-nil, zero value otherwise.

### GetSiteNameOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetSiteNameOk() (*string, bool)`

GetSiteNameOk returns a tuple with the SiteName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSiteName

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetSiteName(v string)`

SetSiteName sets SiteName field to given value.

### HasSiteName

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasSiteName() bool`

HasSiteName returns a boolean if a field has been set.

### GetTwitterSite

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetTwitterSite() string`

GetTwitterSite returns the TwitterSite field if non-nil, zero value otherwise.

### GetTwitterSiteOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetTwitterSiteOk() (*string, bool)`

GetTwitterSiteOk returns a tuple with the TwitterSite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTwitterSite

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetTwitterSite(v string)`

SetTwitterSite sets TwitterSite field to given value.

### HasTwitterSite

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasTwitterSite() bool`

HasTwitterSite returns a boolean if a field has been set.

### GetLockedPreview

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetLockedPreview() string`

GetLockedPreview returns the LockedPreview field if non-nil, zero value otherwise.

### GetLockedPreviewOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetLockedPreviewOk() (*string, bool)`

GetLockedPreviewOk returns a tuple with the LockedPreview field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLockedPreview

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetLockedPreview(v string)`

SetLockedPreview sets LockedPreview field to given value.

### HasLockedPreview

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasLockedPreview() bool`

HasLockedPreview returns a boolean if a field has been set.

### GetShareImageHost

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetShareImageHost() string`

GetShareImageHost returns the ShareImageHost field if non-nil, zero value otherwise.

### GetShareImageHostOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetShareImageHostOk() (*string, bool)`

GetShareImageHostOk returns a tuple with the ShareImageHost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShareImageHost

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetShareImageHost(v string)`

SetShareImageHost sets ShareImageHost field to given value.

### HasShareImageHost

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasShareImageHost() bool`

HasShareImageHost returns a boolean if a field has been set.

### GetSchemaType

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetSchemaType() string`

GetSchemaType returns the SchemaType field if non-nil, zero value otherwise.

### GetSchemaTypeOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetSchemaTypeOk() (*string, bool)`

GetSchemaTypeOk returns a tuple with the SchemaType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchemaType

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetSchemaType(v string)`

SetSchemaType sets SchemaType field to given value.

### HasSchemaType

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasSchemaType() bool`

HasSchemaType returns a boolean if a field has been set.

### GetSchemaSameAs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetSchemaSameAs() string`

GetSchemaSameAs returns the SchemaSameAs field if non-nil, zero value otherwise.

### GetSchemaSameAsOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetSchemaSameAsOk() (*string, bool)`

GetSchemaSameAsOk returns a tuple with the SchemaSameAs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchemaSameAs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetSchemaSameAs(v string)`

SetSchemaSameAs sets SchemaSameAs field to given value.

### HasSchemaSameAs

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasSchemaSameAs() bool`

HasSchemaSameAs returns a boolean if a field has been set.

### GetSchemaBlocks

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetSchemaBlocks() bool`

GetSchemaBlocks returns the SchemaBlocks field if non-nil, zero value otherwise.

### GetSchemaBlocksOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetSchemaBlocksOk() (*bool, bool)`

GetSchemaBlocksOk returns a tuple with the SchemaBlocks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchemaBlocks

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetSchemaBlocks(v bool)`

SetSchemaBlocks sets SchemaBlocks field to given value.

### HasSchemaBlocks

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasSchemaBlocks() bool`

HasSchemaBlocks returns a boolean if a field has been set.

### GetIncludeInSitemap

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetIncludeInSitemap() bool`

GetIncludeInSitemap returns the IncludeInSitemap field if non-nil, zero value otherwise.

### GetIncludeInSitemapOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetIncludeInSitemapOk() (*bool, bool)`

GetIncludeInSitemapOk returns a tuple with the IncludeInSitemap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeInSitemap

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetIncludeInSitemap(v bool)`

SetIncludeInSitemap sets IncludeInSitemap field to given value.

### HasIncludeInSitemap

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasIncludeInSitemap() bool`

HasIncludeInSitemap returns a boolean if a field has been set.

### GetVerifyGoogle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetVerifyGoogle() string`

GetVerifyGoogle returns the VerifyGoogle field if non-nil, zero value otherwise.

### GetVerifyGoogleOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetVerifyGoogleOk() (*string, bool)`

GetVerifyGoogleOk returns a tuple with the VerifyGoogle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifyGoogle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetVerifyGoogle(v string)`

SetVerifyGoogle sets VerifyGoogle field to given value.

### HasVerifyGoogle

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasVerifyGoogle() bool`

HasVerifyGoogle returns a boolean if a field has been set.

### GetVerifyBing

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetVerifyBing() string`

GetVerifyBing returns the VerifyBing field if non-nil, zero value otherwise.

### GetVerifyBingOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetVerifyBingOk() (*string, bool)`

GetVerifyBingOk returns a tuple with the VerifyBing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifyBing

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetVerifyBing(v string)`

SetVerifyBing sets VerifyBing field to given value.

### HasVerifyBing

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasVerifyBing() bool`

HasVerifyBing returns a boolean if a field has been set.

### GetVerifyPinterest

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetVerifyPinterest() string`

GetVerifyPinterest returns the VerifyPinterest field if non-nil, zero value otherwise.

### GetVerifyPinterestOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetVerifyPinterestOk() (*string, bool)`

GetVerifyPinterestOk returns a tuple with the VerifyPinterest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifyPinterest

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetVerifyPinterest(v string)`

SetVerifyPinterest sets VerifyPinterest field to given value.

### HasVerifyPinterest

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasVerifyPinterest() bool`

HasVerifyPinterest returns a boolean if a field has been set.

### GetVerifyYandex

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetVerifyYandex() string`

GetVerifyYandex returns the VerifyYandex field if non-nil, zero value otherwise.

### GetVerifyYandexOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetVerifyYandexOk() (*string, bool)`

GetVerifyYandexOk returns a tuple with the VerifyYandex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifyYandex

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetVerifyYandex(v string)`

SetVerifyYandex sets VerifyYandex field to given value.

### HasVerifyYandex

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasVerifyYandex() bool`

HasVerifyYandex returns a boolean if a field has been set.

### GetVerifyFacebook

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetVerifyFacebook() string`

GetVerifyFacebook returns the VerifyFacebook field if non-nil, zero value otherwise.

### GetVerifyFacebookOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetVerifyFacebookOk() (*string, bool)`

GetVerifyFacebookOk returns a tuple with the VerifyFacebook field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifyFacebook

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetVerifyFacebook(v string)`

SetVerifyFacebook sets VerifyFacebook field to given value.

### HasVerifyFacebook

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasVerifyFacebook() bool`

HasVerifyFacebook returns a boolean if a field has been set.

### GetTitleSuffix

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetTitleSuffix() string`

GetTitleSuffix returns the TitleSuffix field if non-nil, zero value otherwise.

### GetTitleSuffixOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetTitleSuffixOk() (*string, bool)`

GetTitleSuffixOk returns a tuple with the TitleSuffix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitleSuffix

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetTitleSuffix(v string)`

SetTitleSuffix sets TitleSuffix field to given value.

### HasTitleSuffix

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasTitleSuffix() bool`

HasTitleSuffix returns a boolean if a field has been set.

### GetDescriptionMaxLength

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetDescriptionMaxLength() int32`

GetDescriptionMaxLength returns the DescriptionMaxLength field if non-nil, zero value otherwise.

### GetDescriptionMaxLengthOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetDescriptionMaxLengthOk() (*int32, bool)`

GetDescriptionMaxLengthOk returns a tuple with the DescriptionMaxLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescriptionMaxLength

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetDescriptionMaxLength(v int32)`

SetDescriptionMaxLength sets DescriptionMaxLength field to given value.

### HasDescriptionMaxLength

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasDescriptionMaxLength() bool`

HasDescriptionMaxLength returns a boolean if a field has been set.

### GetOgLocale

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetOgLocale() bool`

GetOgLocale returns the OgLocale field if non-nil, zero value otherwise.

### GetOgLocaleOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetOgLocaleOk() (*bool, bool)`

GetOgLocaleOk returns a tuple with the OgLocale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOgLocale

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetOgLocale(v bool)`

SetOgLocale sets OgLocale field to given value.

### HasOgLocale

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasOgLocale() bool`

HasOgLocale returns a boolean if a field has been set.

### GetCanonical

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetCanonical() string`

GetCanonical returns the Canonical field if non-nil, zero value otherwise.

### GetCanonicalOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetCanonicalOk() (*string, bool)`

GetCanonicalOk returns a tuple with the Canonical field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanonical

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetCanonical(v string)`

SetCanonical sets Canonical field to given value.

### HasCanonical

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasCanonical() bool`

HasCanonical returns a boolean if a field has been set.

### GetCanonicalUrl

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetCanonicalUrl() string`

GetCanonicalUrl returns the CanonicalUrl field if non-nil, zero value otherwise.

### GetCanonicalUrlOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetCanonicalUrlOk() (*string, bool)`

GetCanonicalUrlOk returns a tuple with the CanonicalUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanonicalUrl

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetCanonicalUrl(v string)`

SetCanonicalUrl sets CanonicalUrl field to given value.

### HasCanonicalUrl

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasCanonicalUrl() bool`

HasCanonicalUrl returns a boolean if a field has been set.

### GetSiteRecheckDays

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetSiteRecheckDays() int32`

GetSiteRecheckDays returns the SiteRecheckDays field if non-nil, zero value otherwise.

### GetSiteRecheckDaysOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetSiteRecheckDaysOk() (*int32, bool)`

GetSiteRecheckDaysOk returns a tuple with the SiteRecheckDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSiteRecheckDays

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetSiteRecheckDays(v int32)`

SetSiteRecheckDays sets SiteRecheckDays field to given value.

### HasSiteRecheckDays

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasSiteRecheckDays() bool`

HasSiteRecheckDays returns a boolean if a field has been set.

### GetAiCrawlers

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetAiCrawlers() string`

GetAiCrawlers returns the AiCrawlers field if non-nil, zero value otherwise.

### GetAiCrawlersOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetAiCrawlersOk() (*string, bool)`

GetAiCrawlersOk returns a tuple with the AiCrawlers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAiCrawlers

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetAiCrawlers(v string)`

SetAiCrawlers sets AiCrawlers field to given value.

### HasAiCrawlers

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasAiCrawlers() bool`

HasAiCrawlers returns a boolean if a field has been set.

### GetLlmsTxt

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetLlmsTxt() bool`

GetLlmsTxt returns the LlmsTxt field if non-nil, zero value otherwise.

### GetLlmsTxtOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetLlmsTxtOk() (*bool, bool)`

GetLlmsTxtOk returns a tuple with the LlmsTxt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLlmsTxt

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetLlmsTxt(v bool)`

SetLlmsTxt sets LlmsTxt field to given value.

### HasLlmsTxt

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasLlmsTxt() bool`

HasLlmsTxt returns a boolean if a field has been set.

### GetIndexNow

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetIndexNow() bool`

GetIndexNow returns the IndexNow field if non-nil, zero value otherwise.

### GetIndexNowOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetIndexNowOk() (*bool, bool)`

GetIndexNowOk returns a tuple with the IndexNow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexNow

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetIndexNow(v bool)`

SetIndexNow sets IndexNow field to given value.

### HasIndexNow

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasIndexNow() bool`

HasIndexNow returns a boolean if a field has been set.

### GetRenameRedirectDays

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetRenameRedirectDays() int32`

GetRenameRedirectDays returns the RenameRedirectDays field if non-nil, zero value otherwise.

### GetRenameRedirectDaysOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetRenameRedirectDaysOk() (*int32, bool)`

GetRenameRedirectDaysOk returns a tuple with the RenameRedirectDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRenameRedirectDays

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetRenameRedirectDays(v int32)`

SetRenameRedirectDays sets RenameRedirectDays field to given value.

### HasRenameRedirectDays

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasRenameRedirectDays() bool`

HasRenameRedirectDays returns a boolean if a field has been set.

### GetPreloadHero

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetPreloadHero() bool`

GetPreloadHero returns the PreloadHero field if non-nil, zero value otherwise.

### GetPreloadHeroOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetPreloadHeroOk() (*bool, bool)`

GetPreloadHeroOk returns a tuple with the PreloadHero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreloadHero

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetPreloadHero(v bool)`

SetPreloadHero sets PreloadHero field to given value.

### HasPreloadHero

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasPreloadHero() bool`

HasPreloadHero returns a boolean if a field has been set.

### GetListInSitemap

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetListInSitemap() bool`

GetListInSitemap returns the ListInSitemap field if non-nil, zero value otherwise.

### GetListInSitemapOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetListInSitemapOk() (*bool, bool)`

GetListInSitemapOk returns a tuple with the ListInSitemap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListInSitemap

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetListInSitemap(v bool)`

SetListInSitemap sets ListInSitemap field to given value.

### HasListInSitemap

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasListInSitemap() bool`

HasListInSitemap returns a boolean if a field has been set.

### GetSitemapPriority

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetSitemapPriority() float32`

GetSitemapPriority returns the SitemapPriority field if non-nil, zero value otherwise.

### GetSitemapPriorityOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetSitemapPriorityOk() (*float32, bool)`

GetSitemapPriorityOk returns a tuple with the SitemapPriority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSitemapPriority

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetSitemapPriority(v float32)`

SetSitemapPriority sets SitemapPriority field to given value.

### HasSitemapPriority

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasSitemapPriority() bool`

HasSitemapPriority returns a boolean if a field has been set.

### GetFocusKeyword

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetFocusKeyword() string`

GetFocusKeyword returns the FocusKeyword field if non-nil, zero value otherwise.

### GetFocusKeywordOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetFocusKeywordOk() (*string, bool)`

GetFocusKeywordOk returns a tuple with the FocusKeyword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFocusKeyword

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetFocusKeyword(v string)`

SetFocusKeyword sets FocusKeyword field to given value.

### HasFocusKeyword

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasFocusKeyword() bool`

HasFocusKeyword returns a boolean if a field has been set.

### GetChecklist

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetChecklist() bool`

GetChecklist returns the Checklist field if non-nil, zero value otherwise.

### GetChecklistOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetChecklistOk() (*bool, bool)`

GetChecklistOk returns a tuple with the Checklist field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChecklist

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetChecklist(v bool)`

SetChecklist sets Checklist field to given value.

### HasChecklist

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasChecklist() bool`

HasChecklist returns a boolean if a field has been set.

### GetPublishWarnings

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetPublishWarnings() bool`

GetPublishWarnings returns the PublishWarnings field if non-nil, zero value otherwise.

### GetPublishWarningsOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetPublishWarningsOk() (*bool, bool)`

GetPublishWarningsOk returns a tuple with the PublishWarnings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublishWarnings

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetPublishWarnings(v bool)`

SetPublishWarnings sets PublishWarnings field to given value.

### HasPublishWarnings

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasPublishWarnings() bool`

HasPublishWarnings returns a boolean if a field has been set.

### GetPreviewTargets

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetPreviewTargets() string`

GetPreviewTargets returns the PreviewTargets field if non-nil, zero value otherwise.

### GetPreviewTargetsOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetPreviewTargetsOk() (*string, bool)`

GetPreviewTargetsOk returns a tuple with the PreviewTargets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviewTargets

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetPreviewTargets(v string)`

SetPreviewTargets sets PreviewTargets field to given value.

### HasPreviewTargets

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasPreviewTargets() bool`

HasPreviewTargets returns a boolean if a field has been set.

### GetStructuredData

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetStructuredData() bool`

GetStructuredData returns the StructuredData field if non-nil, zero value otherwise.

### GetStructuredDataOk

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) GetStructuredDataOk() (*bool, bool)`

GetStructuredDataOk returns a tuple with the StructuredData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStructuredData

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) SetStructuredData(v bool)`

SetStructuredData sets StructuredData field to given value.

### HasStructuredData

`func (o *PagesThemeRequestThemeResponsiveMobileComponentsPageSettingsSeo) HasStructuredData() bool`

HasStructuredData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


