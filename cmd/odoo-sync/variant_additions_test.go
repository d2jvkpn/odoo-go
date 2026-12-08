package main

import (
	"context"
	"testing"

	"github.com/d2jvkpn/odoo-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type variantAdditionTarget struct {
	fakeTarget
	layouts []*odoo.CatalogVariantLayout
}

func (f *variantAdditionTarget) ReadCatalogVariantLayout(context.Context, int) (*odoo.CatalogVariantLayout, error) {
	result := f.layouts[0]
	f.layouts = f.layouts[1:]
	return result, nil
}

func (f *variantAdditionTarget) FindCatalogVariantCodes(context.Context, []string) ([]odoo.CatalogVariant, error) {
	return nil, nil
}

func (f *variantAdditionTarget) AddCatalogAttributeOptions(
	_ context.Context, id int, lines []odoo.CatalogAttributeAddition, generate bool,
) error {
	f.record("add-options:%d:%v:generate=%t", id, lines, generate)
	return nil
}

func (f *variantAdditionTarget) CreateCatalogVariantExclusions(_ context.Context, id int, pairs [][2]int) error {
	f.record("exclude:%d:%v", id, pairs)
	return nil
}

func TestAddMissingVariantsPreservesExistingSparseCombinations(t *testing.T) {
	var (
		ctx  = context.Background()
		size = odoo.Many2One{ID: 3, Name: "Size"}
		cut  = odoo.Many2One{ID: 4, Name: "Cut"}
		tmpl = odoo.Many2One{ID: 77, Name: "Product"}
		a    = odoo.CatalogVariant{ID: 81, Template: tmpl, Name: tmpl.Name, Active: true, DefaultCode: "A"}
		b    = odoo.CatalogVariant{ID: 82, Template: tmpl, Name: tmpl.Name, Active: true, ValueIDs: []int{32, 42}}
		file = &CatalogFile{Format: formatVersion, Section: "products", Templates: []FileTemplate{{
			SourceID: 20, Name: tmpl.Name,
			AttributeLines: []FileAttrLine{
				{Attribute: size.Name, Values: []FileAttrValue{{Name: "Small"}, {Name: "Large"}}},
				{Attribute: cut.Name, Values: []FileAttrValue{{Name: "Rough"}, {Name: "Fine"}}},
			},
			Variants: []FileVariant{
				{SourceID: 1, DefaultCode: "A", Active: true, Values: map[string]string{"Size": "Small", "Cut": "Rough"}},
				{SourceID: 2, DefaultCode: "B", Active: true, Values: map[string]string{"Size": "Large", "Cut": "Fine"}},
			},
		}}}
	)
	require.Empty(t, file.Validate())
	initial := &odoo.CatalogVariantLayout{Variants: []odoo.CatalogVariant{a}}
	a.ValueIDs = []int{31, 41}
	seeded := &odoo.CatalogVariantLayout{
		Lines: []odoo.CatalogAttributeLine{
			{ID: 10, Attribute: size, ValueIDs: []int{11}},
			{ID: 20, Attribute: cut, ValueIDs: []int{21}},
		},
		Variants: []odoo.CatalogVariant{a},
		Values: map[int]odoo.ProductAttributeValue{
			31: {ID: 31, Attribute: size, Value: "Small"},
			41: {ID: 41, Attribute: cut, Value: "Rough"},
		},
	}
	expanded := &odoo.CatalogVariantLayout{
		Lines: []odoo.CatalogAttributeLine{
			{ID: 10, Attribute: size, ValueIDs: []int{11, 12}},
			{ID: 20, Attribute: cut, ValueIDs: []int{21, 22}},
		},
		Variants: []odoo.CatalogVariant{a},
		Values: map[int]odoo.ProductAttributeValue{
			31: {ID: 31, Attribute: size, Value: "Small"},
			32: {ID: 32, Attribute: size, Value: "Large"},
			41: {ID: 41, Attribute: cut, Value: "Rough"},
			42: {ID: 42, Attribute: cut, Value: "Fine"},
		},
	}
	generated := *expanded
	generated.Variants = []odoo.CatalogVariant{a, b}
	coded := generated
	b.DefaultCode = "B"
	coded.Variants = []odoo.CatalogVariant{a, b}
	api := &variantAdditionTarget{
		layouts: []*odoo.CatalogVariantLayout{initial, seeded, expanded, &generated, &coded},
	}
	snap := &Snapshot{
		Attributes: map[string]SnapAttribute{
			"Size": {ID: 3, CreateVariant: "always", Values: map[string]int{"Small": 11, "Large": 12}},
			"Cut":  {ID: 4, CreateVariant: "always", Values: map[string]int{"Rough": 21, "Fine": 22}},
		},
		Variants: initial.Variants, VariantLayouts: map[int]*odoo.CatalogVariantLayout{tmpl.ID: initial},
	}

	plan, problems := buildPlan(file, snap, importOptions{AddMissingVariants: true})
	require.Empty(t, problems)
	result, err := applyPlan(ctx, api, snap, plan)
	require.NoError(t, err)
	require.Empty(t, result.Failures)
	assert.Equal(t, 1, result.Updated)
	assert.Equal(t, []MapRow{
		{DefaultCode: "A", SourceID: 1, TargetID: 81, TargetTemplateID: 77},
		{DefaultCode: "B", SourceID: 2, TargetID: 82, TargetTemplateID: 77},
	}, result.Map)
	require.Len(t, api.calls, 4)
	assert.Contains(t, api.calls, "add-options:77:[{0 3 [11]} {0 4 [21]}]:generate=true")
	assert.Contains(t, api.calls, "add-options:77:[{10 3 [12]} {20 4 [22]}]:generate=false")
	assert.Contains(t, api.calls, "exclude:77:[[42 31] [41 32]]")
	assert.Contains(t, api.calls[3], `update-variant:82:{"default_code":"B"`)

	snap.Variants, snap.Values = coded.Variants, coded.Values
	plan, problems = buildPlan(file, snap, importOptions{AddMissingVariants: true})
	require.Empty(t, problems)
	assert.False(t, plan.Templates[0].Changes())
}

func TestAddMissingVariantsRejectsExistingSKUWithDifferentCombination(t *testing.T) {
	var (
		attr = odoo.Many2One{ID: 3, Name: "Size"}
		row  = odoo.CatalogVariant{
			ID: 81, Template: odoo.Many2One{ID: 77, Name: "Product"}, DefaultCode: "A", ValueIDs: []int{12},
		}
		file = FileTemplate{
			AttributeLines: []FileAttrLine{{Attribute: attr.Name, Values: []FileAttrValue{{Name: "Small"}, {Name: "Large"}}}},
			Variants: []FileVariant{
				{DefaultCode: "A", Values: map[string]string{"Size": "Small"}},
				{DefaultCode: "B", Values: map[string]string{"Size": "Large"}},
			},
		}
		snap = &Snapshot{
			Attributes: map[string]SnapAttribute{
				"Size": {ID: 3, Values: map[string]int{"Small": 1, "Large": 2}},
			},
			VariantLayouts: map[int]*odoo.CatalogVariantLayout{77: {
				Variants: []odoo.CatalogVariant{row},
				Lines:    []odoo.CatalogAttributeLine{{ID: 8, Attribute: attr, ValueIDs: []int{1, 2}}},
				Values:   map[int]odoo.ProductAttributeValue{12: {ID: 12, Attribute: attr, Value: "Large"}},
			}},
		}
	)
	_, err := planVariantAdditions(file, []odoo.CatalogVariant{row, {}}, snap)
	require.ErrorContains(t, err, `target variant 81 ("A") has a different value for "Size"`)
}
