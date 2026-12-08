package odoo

import (
	"context"
	"fmt"
)

// CatalogAttributeLine describes an active attribute line on an existing product template.
type CatalogAttributeLine struct {
	ID        int      `json:"id"`
	Attribute Many2One `json:"attribute_id"`
	ValueIDs  []int    `json:"value_ids"` // product.attribute.value IDs
}

// CatalogVariantExclusion describes incompatible template attribute values.
type CatalogVariantExclusion struct {
	Value    Many2One `json:"product_template_attribute_value_id"`
	OtherIDs []int    `json:"value_ids"`
}

// CatalogVariantLayout holds an existing template's variant configuration, including archived variants.
type CatalogVariantLayout struct {
	Lines      []CatalogAttributeLine
	Variants   []CatalogVariant
	Values     map[int]ProductAttributeValue
	Exclusions []CatalogVariantExclusion
}

type catalogVariantCombination struct {
	CatalogVariant
	CombinationIDs []int `json:"product_template_attribute_value_ids"`
}

// ReadCatalogVariantLayout reads the attributes and full combinations of a single template.
// Full combinations include the choices of attributes that have only one value.
func (c *Client) ReadCatalogVariantLayout(ctx context.Context, templateID int) (*CatalogVariantLayout, error) {
	var (
		layout    = new(CatalogVariantLayout)
		domain    = []any{[]any{"product_tmpl_id", "=", templateID}}
		rows      []catalogVariantCombination
		valueRows []ProductAttributeValue
		err       error
	)

	if templateID <= 0 {
		return nil, invalidArgument("template ID must be positive")
	}
	layout.Lines, err = readAll[CatalogAttributeLine](ctx, c, "product.template.attribute.line",
		[]string{"id", "attribute_id", "value_ids"}, domain, false)
	if err != nil {
		return nil, err
	}
	fields := append(append([]string(nil), catalogVariantFields...), "product_template_attribute_value_ids")
	rows, err = readAll[catalogVariantCombination](ctx, c, "product.product", fields, domain, true)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		row.CatalogVariant.ValueIDs = row.CombinationIDs
		layout.Variants = append(layout.Variants, row.CatalogVariant)
	}
	valueRows, err = readAll[ProductAttributeValue](ctx, c, "product.template.attribute.value",
		[]string{"id", "attribute_id", "name", "price_extra"},
		append(domain, []any{"ptav_active", "=", true}), false)
	if err != nil {
		return nil, err
	}
	layout.Values = make(map[int]ProductAttributeValue, len(valueRows))
	for _, row := range valueRows {
		layout.Values[row.ID] = row
	}
	layout.Exclusions, err = readAll[CatalogVariantExclusion](ctx, c, "product.template.attribute.exclusion",
		[]string{"product_template_attribute_value_id", "value_ids"}, domain, false)
	if err != nil {
		return nil, err
	}
	return layout, nil
}

// FindCatalogVariantCodes lists variants with any of the given internal references, including archived ones.
func (c *Client) FindCatalogVariantCodes(ctx context.Context, codes []string) ([]CatalogVariant, error) {
	if len(codes) == 0 {
		return nil, nil
	}
	return readAll[CatalogVariant](ctx, c, "product.product",
		[]string{"id", "default_code", "product_tmpl_id"}, []any{[]any{"default_code", "in", codes}}, true)
}

// CatalogAttributeAddition adds values to an existing attribute line, or creates a new line
// when LineID is zero. ValueIDs are product.attribute.value IDs.
type CatalogAttributeAddition struct {
	LineID, AttributeID int
	ValueIDs            []int
}

// AddCatalogAttributeOptions adds attribute options without removing existing values.
// When generate is false, Odoo creates the template values but defers generating variants.
func (c *Client) AddCatalogAttributeOptions(
	ctx context.Context, templateID int, additions []CatalogAttributeAddition, generate bool,
) error {
	var commands = make([]any, 0, len(additions))

	if templateID <= 0 {
		return invalidArgument("template ID must be positive")
	}
	for _, addition := range additions {
		links := make([]any, 0, len(addition.ValueIDs))
		for _, id := range addition.ValueIDs {
			if id <= 0 {
				return invalidArgument("attribute value ID must be positive")
			}
			links = append(links, []any{4, id})
		}
		if addition.LineID < 0 || addition.AttributeID <= 0 || len(links) == 0 {
			return invalidArgument("attribute addition requires an attribute and values")
		}
		vals := map[string]any{"value_ids": links}
		if addition.LineID == 0 {
			vals["attribute_id"] = addition.AttributeID
			commands = append(commands, []any{0, 0, vals})
		} else {
			commands = append(commands, []any{1, addition.LineID, vals})
		}
	}
	params := map[string]any{
		"ids": []int{templateID}, "vals": map[string]any{"attribute_line_ids": commands},
		"context": map[string]any{"create_product_product": generate},
	}
	var written bool
	if err := c.Call(ctx, "product.template", "write", params, &written); err != nil {
		return fmt.Errorf("add attribute options to template %d: %w", templateID, err)
	}
	if !written {
		return fmt.Errorf("%w: attribute options write returned false", ErrUnexpectedResponse)
	}
	return nil
}

// CreateCatalogVariantExclusions adds incompatible pairs of template attribute values in one call.
// Odoo generates the remaining combinations after the exclusion rules are saved.
func (c *Client) CreateCatalogVariantExclusions(ctx context.Context, templateID int, pairs [][2]int) error {
	var vals []any

	if templateID <= 0 {
		return invalidArgument("template ID must be positive")
	}
	for _, pair := range pairs {
		if pair[0] <= 0 || pair[1] <= 0 || pair[0] == pair[1] {
			return invalidArgument("an exclusion needs two different positive template attribute value IDs")
		}
		vals = append(vals, map[string]any{
			"product_tmpl_id": templateID, "product_template_attribute_value_id": pair[0],
			"value_ids": []any{[]any{4, pair[1]}},
		})
	}
	if len(vals) == 0 {
		return nil
	}
	_, err := c.createRecords(ctx, "product.template.attribute.exclusion", vals)
	return err
}
