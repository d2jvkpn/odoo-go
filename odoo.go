// Package odoo provides a typed client for the Odoo JSON-2 API.
package odoo

import sdk "github.com/d2jvkpn/odoo-go/internal/odoo"

// NewClient constructs a client for an Odoo server URL (without /json/2).
// An empty db omits the X-Odoo-Database header.
func NewClient(baseURL, apiKey, db string) *Client { return sdk.NewClient(baseURL, apiKey, db) }

// LoadClient reads the odoo section of a YAML configuration without logging it.
func LoadClient(path string) (*Client, error) { return sdk.LoadClient(path) }

// LoadClientSection reads one named top-level section of a YAML configuration without logging it.
func LoadClientSection(path, section string) (*Client, error) {
	return sdk.LoadClientSection(path, section)
}

// ExtraValue decodes the extra field name into a value of type T. It reports false when the field
// was not requested or does not decode into T. Odoo sends false for an unset text or relation
// field, so use OptionalString or Many2One for those.
func ExtraValue[T any](p Product, name string) (T, bool) { return sdk.ExtraValue[T](p, name) }

type (
	// ProductAttributeValue is one attribute choice of a template, such as "Weight: 500g". A variant
	// lists its choices in Product.ValueIDs.
	ProductAttributeValue = sdk.ProductAttributeValue

	// BOMLine is one component of a bill of materials (mrp.bom.line).
	BOMLine = sdk.BOMLine

	// BOM is a bill of materials (mrp.bom). The mrp module must be installed; reads fail with HTTP 500
	// on a database without it. A template-level BOM has Variant.ID == 0.
	BOM = sdk.BOM

	// CreateBOMLine is one component of a new BOM.
	CreateBOMLine = sdk.CreateBOMLine

	// CreateBOMRequest describes a new bill of materials.
	CreateBOMRequest = sdk.CreateBOMRequest

	// CatalogVariant is a product.product variant with every field odoo-sync copies between databases.
	// Name, ListPrice, Category, SaleOK, IsStorable, Type, UoM and Description belong to the shared
	// product.template, so sibling variants report the same values. Active is the variant's own flag.
	// is_storable is added by the stock module, so reads fail with HTTP 500 on a database without it.
	CatalogVariant = sdk.CatalogVariant

	// ProductAttributeOption is one value of a product.attribute, such as "500g" of "Weight".
	ProductAttributeOption = sdk.ProductAttributeOption

	// ProductAttribute is a product.attribute with its values.
	ProductAttribute = sdk.ProductAttribute

	// UoM is a unit of measure.
	UoM = sdk.UoM

	// CatalogAttributeLine describes an active attribute line on an existing product template.
	CatalogAttributeLine = sdk.CatalogAttributeLine

	// CatalogVariantExclusion describes incompatible template attribute values.
	CatalogVariantExclusion = sdk.CatalogVariantExclusion

	// CatalogVariantLayout holds an existing template's variant configuration, including archived variants.
	CatalogVariantLayout = sdk.CatalogVariantLayout

	// CatalogAttributeAddition adds values to an existing attribute line, or creates a new line
	// when LineID is zero. ValueIDs are product.attribute.value IDs.
	CatalogAttributeAddition = sdk.CatalogAttributeAddition

	// CreateTemplateRequest describes a new product.template. The JSON names are Odoo's field names.
	// Without attribute lines Odoo creates one variant; attach attributes with AddProductAttributeLine.
	// CategoryID and UoMID zero leave Odoo's defaults in place.
	CreateTemplateRequest = sdk.CreateTemplateRequest

	// TemplatePatch changes selected fields of a product.template. Nil fields are left unchanged; a
	// pointer to zero or false is sent explicitly.
	TemplatePatch = sdk.TemplatePatch

	// VariantPatch changes the per-variant fields of a product.product. Nil fields are left unchanged.
	VariantPatch = sdk.VariantPatch

	// CategoryType selects either backend inventory categories or website categories.
	CategoryType = sdk.CategoryType

	// ProductCategory exposes category hierarchy fields. Internal categories use CompleteName and
	// ParentPath; website categories use DisplayName.
	ProductCategory = sdk.ProductCategory

	// ProductCategoryQuery filters and paginates categories. Type defaults to
	// InternalCategory and Order to "id". Limit defaults to 1000 for internal
	// categories and 100 for website categories.
	// ParentID nil searches all levels; zero selects roots; a positive ID selects
	// direct children. Domain is combined with ParentID using implicit AND.
	ProductCategoryQuery = sdk.ProductCategoryQuery

	// CreateProductCategoryRequest describes a new category. The JSON names are Odoo's field names. ParentID zero
	// creates a root category.
	CreateProductCategoryRequest = sdk.CreateProductCategoryRequest

	// UpdateProductCategoryRequest changes selected fields of a category. Nil fields are left unchanged;
	// a pointer to zero ParentID detaches the category from its parent.
	UpdateProductCategoryRequest = sdk.UpdateProductCategoryRequest

	// Client calls the Odoo JSON-2 API. Configure its fields before making calls;
	// a configured Client can be shared by concurrent callers.
	Client = sdk.Client

	// ClientConfig is one Odoo connection section of the YAML configuration.
	ClientConfig = sdk.ClientConfig

	// Country is a res.country record. Code is the ISO 3166-1 alpha-2 code, such as "NO"; ID is the
	// database ID that Partner.Country and CreatePartnerRequest.CountryID refer to. IDs differ between
	// Odoo databases, so look them up by Code instead of hard-coding them.
	Country = sdk.Country

	// CountryState is a res.country.state record: a province or state of a country. Code is unique
	// within the country in Odoo.
	CountryState = sdk.CountryState

	// HTTPError is returned by Client.Call for a non-2xx response. Body holds at most 4096 bytes. Use errors.As to
	// inspect it; for example, StatusCode 401 means the API key was rejected.
	HTTPError = sdk.HTTPError

	// Many2One decodes Odoo's [id, display_name] relation representation.
	// An unset relation (false or null) has ID zero, and a false display name decodes to "". JSON output is an object: Odoo's [7, "Alice"]
	// becomes {"id":7,"name":"Alice"}.
	Many2One = sdk.Many2One

	// OptionalString normalizes Odoo's false/null optional text fields to "".
	OptionalString = sdk.OptionalString

	// StockMove is one product line of a delivery.
	StockMove = sdk.StockMove

	// StockPicking is a delivery (stock.picking) created for a sales order. It comes from the sale_stock
	// and stock modules.
	StockPicking = sdk.StockPicking

	// Invoice is a customer invoice or credit note (account.move) linked to a sales order, from the account
	// module.
	Invoice = sdk.Invoice

	// Payment is a payment (account.payment) that settles one or more invoices of a sales order.
	Payment = sdk.Payment

	// SaleOrder contains a quotation or confirmed sales order.
	// Dates use Odoo's UTC "YYYY-MM-DD HH:MM:SS" representation.
	SaleOrder = sdk.SaleOrder

	// SaleOrderLine may represent a product, a section or a note.
	// Sections and notes have no Product and a nonempty DisplayType.
	SaleOrderLine = sdk.SaleOrderLine

	// SaleOrderQuery accepts Odoo domain expressions. Limit defaults to 100;
	// Offset defaults to 0 and Order to "id desc".
	SaleOrderQuery = sdk.SaleOrderQuery

	// CreateSaleOrderRequest describes a draft quotation. PartnerID references
	// res.partner. PricelistID zero uses the customer's default pricelist.
	// ClientOrderRef is a customer reference, not a unique/idempotency key. Origin is the free-text source
	// document, suited to a channel marker such as "web". Note is Odoo's terms and conditions: it is HTML,
	// is not escaped, and is printed on the quotation, so do not put internal data in it.
	//
	// Required: PartnerID (> 0) and at least one line. All other fields are optional.
	CreateSaleOrderRequest = sdk.CreateSaleOrderRequest

	// CreateSaleOrderLine is one line of a new order. It is a product line, a section or a note.
	//
	// A product line (DisplayType empty) references a product.product variant: ProductID and Quantity are
	// required, Quantity uses the product's default unit of measure and may be negative for a return, and Name optionally overrides the line
	// description. Nil UnitPrice lets Odoo compute the price; a pointer to zero explicitly creates a free line, and a negative price gives a credit or price-difference line. Discount is a percentage taken off the unit price; nil leaves Odoo's default of 0.
	//
	// A section or a note (DisplayType LineSection or LineNote) carries only Name, which must not be empty.
	// ProductID, Quantity, UnitPrice and Discount must be left unset. Lines keep the order they are given in.
	CreateSaleOrderLine = sdk.CreateSaleOrderLine

	// UpdateSaleOrderRequest changes selected text fields of an existing order. Nil fields are left
	// unchanged; a pointer to "" clears the field. Note is HTML and is printed on the quotation.
	UpdateSaleOrderRequest = sdk.UpdateSaleOrderRequest

	// SaleOrderLineChanges edits the lines of an existing order. At least one of the three lists must be
	// non-empty. Odoo may refuse line edits once the order is confirmed or locked; that error passes through as
	// an *HTTPError.
	SaleOrderLineChanges = sdk.SaleOrderLineChanges

	// UpdateSaleOrderLine changes one existing line of the order. ID is required and at least one other field
	// must be set. A line's product and its section or note type cannot be changed; remove it and add a new one.
	// A pointer to zero UnitPrice makes the line free; Quantity may be negative but not zero.
	UpdateSaleOrderLine = sdk.UpdateSaleOrderLine

	// PartnerTag is a res.partner.category record. ID is what Partner.CategoryIDs and the category_id
	// request fields refer to; DisplayName includes the parent tags, such as "Retail / VIP".
	PartnerTag = sdk.PartnerTag

	// Partner is a res.partner record with the fields of the Odoo base module. Optional text fields,
	// including the name of an unnamed address, are empty when unset in Odoo; unset relations have a
	// zero ID.
	Partner = sdk.Partner

	// ReplaceIDs is a many2many value that replaces all linked records. It is sent to Odoo as the
	// command [[6, 0, ids]]; in a JSON file it is a plain list of IDs.
	ReplaceIDs = sdk.ReplaceIDs

	// PartnerQuery filters and paginates partners. Limit defaults to 100 and Order to "id". Archived
	// partners are not returned.
	PartnerQuery = sdk.PartnerQuery

	// CreatePartnerRequest describes a new partner. Ref is the caller's own identifier (for example the
	// e-commerce user ID) and is not unique in Odoo. Empty optional fields are omitted.
	CreatePartnerRequest = sdk.CreatePartnerRequest

	// UpdatePartnerRequest changes selected fields of a partner. Nil fields are left unchanged.
	// Name, if set, must not be blank; a pointer to "" clears the other text fields, a pointer to 0 clears
	// a relation, and a pointer to an empty CategoryIDs removes all tags.
	UpdatePartnerRequest = sdk.UpdatePartnerRequest

	// SyncPartner is a res.partner record with its active flag, as odoo-sync reads it.
	SyncPartner = sdk.SyncPartner

	// StateInfo is a res.country.state record with the country it belongs to.
	StateInfo = sdk.StateInfo

	// ValidatePickingOptions controls how ValidatePicking handles a short delivery.
	ValidatePickingOptions = sdk.ValidatePickingOptions

	// Pricelist is a product.pricelist record. Searches omit archived pricelists.
	Pricelist = sdk.Pricelist

	// PricelistItem is one product.pricelist.item rule. Unset relations have a zero ID.
	PricelistItem = sdk.PricelistItem

	// PricelistQuery filters and paginates pricelists. Limit defaults to 100 and Order to "id".
	PricelistQuery = sdk.PricelistQuery

	// PricelistItemQuery filters and paginates rules. Limit defaults to 100 and Order to "id".
	PricelistItemQuery = sdk.PricelistItemQuery

	// CreatePricelistRequest describes a new price list. CurrencyID zero uses Odoo's company currency.
	CreatePricelistRequest = sdk.CreatePricelistRequest

	// CreateFixedPricelistItemRequest creates a fixed price for one product template or variant.
	// Exactly one of ProductTemplateID or ProductID must be positive. Dates use Odoo's UTC
	// "YYYY-MM-DD HH:MM:SS" representation; empty dates leave the rule open-ended.
	CreateFixedPricelistItemRequest = sdk.CreateFixedPricelistItemRequest

	// Product is a product.product variant. Name, ListPrice, Category, SaleOK and IsStorable belong to
	// the shared product.template, so sibling variants report the same values. DefaultCode is the
	// internal reference (SKU) and is empty when unset.
	Product = sdk.Product

	// ProductQuery filters and paginates products. Limit defaults to 100 and
	// Order to "id". Domain is an Odoo domain; nil matches every visible product.
	// All fields are optional; a negative Limit or Offset is rejected.
	ProductQuery = sdk.ProductQuery

	// CreateProductRequest describes a new product. The JSON names are Odoo's field names. Nil ListPrice and SaleOK
	// leave Odoo's defaults in place; a pointer to zero or false is sent explicitly. CategoryID zero leaves the
	// default category.
	CreateProductRequest = sdk.CreateProductRequest

	// UpdateProductRequest changes selected fields of a product.product variant. Name, ListPrice,
	// CategoryID, SaleOK and IsStorable live on the shared product.template, so changing them through
	// one variant changes every sibling variant; only DefaultCode is per variant. Nil fields are left
	// unchanged; a pointer to zero or false is sent explicitly. Name, if set, must not be blank.
	UpdateProductRequest = sdk.UpdateProductRequest

	// RetryPolicy configures retries of read-only calls. MaxRetries is the number of additional
	// attempts after the first; zero disables retries. The wait before retry n (starting at 0) is
	// Backoff * 2^n, capped at MaxBackoff. Zero Backoff and MaxBackoff default to 200ms and 5s.
	//
	// Unless NoJitter is set, each wait is reduced by a random 0-20% so that concurrent clients do not
	// retry in lockstep. A Retry-After header on the response (429, 503) raises the wait to the
	// requested delay, still capped at MaxBackoff so a long request cannot stall the caller.
	RetryPolicy = sdk.RetryPolicy

	// ProductStock reports on-hand quantities of one product.product variant in its default unit of
	// measure. QtyAvailable is on hand, VirtualAvailable includes incoming and outgoing moves, and FreeQty
	// is on hand minus reservations. Requires Odoo's stock module.
	ProductStock = sdk.ProductStock

	// StockLocation is an internal stock.location, for example a warehouse's main stock location.
	StockLocation = sdk.StockLocation

	// SyncUoM is an Odoo 19 unit of measure and its conversion relative to another unit.
	// A unit without RelativeTo is a reference unit and has RelativeFactor 1.
	SyncUoM = sdk.SyncUoM
)

const (
	// InternalCategory selects product.category.
	InternalCategory = sdk.InternalCategory

	// WebsiteCategory selects product.public.category.
	WebsiteCategory = sdk.WebsiteCategory

	// LineSection is a heading that groups the lines below it
	LineSection = sdk.LineSection

	// LineNote is a free-text remark
	LineNote                   = sdk.LineNote
	PricelistAppliedGlobal     = sdk.PricelistAppliedGlobal
	PricelistAppliedCategory   = sdk.PricelistAppliedCategory
	PricelistAppliedProduct    = sdk.PricelistAppliedProduct
	PricelistAppliedVariant    = sdk.PricelistAppliedVariant
	PricelistComputeFixed      = sdk.PricelistComputeFixed
	PricelistComputePercentage = sdk.PricelistComputePercentage
	PricelistComputeFormula    = sdk.PricelistComputeFormula
)

var (
	// ErrInvalidArgument means the caller passed an invalid parameter; no request was sent.
	ErrInvalidArgument = sdk.ErrInvalidArgument

	// ErrInvalidConfig means the YAML configuration is missing or malformed.
	ErrInvalidConfig = sdk.ErrInvalidConfig

	// ErrUnexpectedResponse means Odoo answered successfully but the body was not in the expected shape.
	ErrUnexpectedResponse = sdk.ErrUnexpectedResponse

	// ErrProductNotFound means no product visible to this user matched.
	ErrProductNotFound = sdk.ErrProductNotFound

	// ErrPricelistNotFound means no visible pricelist matched the ID.
	ErrPricelistNotFound = sdk.ErrPricelistNotFound

	// ErrBOMNotFound means no bill of materials visible to this user matched the ID.
	ErrBOMNotFound = sdk.ErrBOMNotFound

	// ErrProductCategoryNotFound means no category visible to this user matched.
	ErrProductCategoryNotFound = sdk.ErrProductCategoryNotFound

	// ErrSaleOrderNotFound means no order visible to this API user matched the ID.
	ErrSaleOrderNotFound = sdk.ErrSaleOrderNotFound

	// ErrProductNotStorable means the product does not track inventory, so it has no stock to set.
	ErrProductNotStorable = sdk.ErrProductNotStorable

	// ErrInventoryConflict means Odoo answered the stock adjustment with a conflict wizard instead of
	// applying it: stock moved after the count was created. The count is still pending on the quant.
	ErrInventoryConflict = sdk.ErrInventoryConflict

	// ErrPartnerNotFound means no partner visible to this user matched.
	ErrPartnerNotFound = sdk.ErrPartnerNotFound

	// ErrAmbiguousPartner means more than one partner carries the same ref.
	ErrAmbiguousPartner = sdk.ErrAmbiguousPartner

	// ErrInvalidOrderState means the order's state does not allow the requested transition.
	ErrInvalidOrderState = sdk.ErrInvalidOrderState

	// ErrPickingNotFound means no delivery visible to this API user matched the ID.
	ErrPickingNotFound = sdk.ErrPickingNotFound

	// ErrInvalidPickingState means the delivery is not ready, so it cannot be validated.
	ErrInvalidPickingState = sdk.ErrInvalidPickingState

	// ErrBackorderRequired means the reserved quantity is below the demand, so validating would split the
	// delivery. Nothing was changed; retry with ValidatePickingOptions.Backorder to create a backorder.
	ErrBackorderRequired = sdk.ErrBackorderRequired

	// ErrAttributeValueNotFound reports that a product.template.attribute.value ID does not exist.
	ErrAttributeValueNotFound = sdk.ErrAttributeValueNotFound
)
