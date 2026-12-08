package main

import (
	"cmp"
	"context"
	"fmt"
	"reflect"
	"slices"

	"github.com/d2jvkpn/odoo-go"
)

type variantChoice struct{ Attribute, Value string }
type excludedPair [2]variantChoice

type variantAdditionPlan struct {
	Layout        *odoo.CatalogVariantLayout
	Missing       []FileVariant
	Seed          map[string]string
	Existing      map[string]odoo.CatalogVariant // source combination -> existing target record
	NewExclusions []excludedPair
}

// Only read layouts for partial matches; ordinary imports need no extra Odoo fields or permissions.
func loadRepairLayouts(
	ctx context.Context, client *odoo.Client, f *CatalogFile, snap *Snapshot, opt importOptions,
) error {
	var (
		byCode = make(map[string][]int)
		layout *odoo.CatalogVariantLayout
		err    error
	)

	snap.VariantLayouts = make(map[int]*odoo.CatalogVariantLayout)
	for _, v := range snap.Variants {
		byCode[string(v.DefaultCode)] = append(byCode[string(v.DefaultCode)], v.Template.ID)
	}
	for _, t := range f.Templates {
		if (opt.SaleOK == saleOKOnly && !t.SaleOK) || len(uncodedVariants(t)) > 0 {
			continue
		}
		targetID, count := 0, 0
		for _, v := range t.Variants {
			ids := byCode[v.DefaultCode]
			if len(ids) > 1 || (len(ids) == 1 && targetID != 0 && ids[0] != targetID) {
				targetID = 0
				break
			}
			if len(ids) == 1 {
				targetID = ids[0]
				count++
			}
		}
		if targetID == 0 || count == len(t.Variants) || snap.VariantLayouts[targetID] != nil {
			continue
		}
		if layout, err = client.ReadCatalogVariantLayout(ctx, targetID); err != nil {
			return fmt.Errorf("read variant layout for target template %d: %w", targetID, err)
		}
		snap.VariantLayouts[targetID] = layout
	}
	return nil
}

func overlappingAdditions(templates []TemplatePlan) []string {
	var (
		counts   = make(map[int]int)
		problems []string
	)

	for _, t := range templates {
		counts[t.TargetID]++
	}
	for _, t := range templates {
		if t.AddVariants != nil && counts[t.TargetID] > 1 {
			problems = append(problems, fmt.Sprintf("target template %d is shared by multiple source templates", t.TargetID))
		}
	}
	return problems
}

func planVariantAdditions(
	t FileTemplate, matches []odoo.CatalogVariant, snap *Snapshot,
) (*variantAdditionPlan, error) {
	var (
		targetID int
		coded    = make(map[string]FileVariant)
		wanted   = make(map[string]FileVariant)
		fLines   = make(map[string]FileAttrLine)
		lines    = make(map[string]odoo.CatalogAttributeLine)
		plan     = &variantAdditionPlan{Seed: make(map[string]string), Existing: make(map[string]odoo.CatalogVariant)}
		err      error
	)

	for i, m := range matches {
		v := t.Variants[i]
		wanted[variantKey(v.Values)] = v
		coded[v.DefaultCode] = v
		if m.ID == 0 {
			plan.Missing = append(plan.Missing, v)
		} else {
			targetID = m.Template.ID
		}
	}
	plan.Layout = snap.VariantLayouts[targetID]
	if plan.Layout == nil {
		return nil, fmt.Errorf("target template %d has no variant layout", targetID)
	}
	for _, line := range t.AttributeLines {
		attr := snap.Attributes[line.Attribute]
		if attr.DuplicateNames {
			return nil, fmt.Errorf("attribute %q matches multiple target attributes", line.Attribute)
		}
		for _, value := range line.Values {
			if attr.DuplicateValues[value.Name] {
				return nil, fmt.Errorf("attribute %q has multiple target values named %q", line.Attribute, value.Name)
			}
		}
		fLines[line.Attribute] = line
	}
	for _, line := range plan.Layout.Lines {
		src, ok := fLines[line.Attribute.Name]
		attr := snap.Attributes[line.Attribute.Name]
		if !ok || attr.ID != line.Attribute.ID || lines[line.Attribute.Name].ID != 0 {
			return nil, fmt.Errorf("target template %d has an unmatched or repeated attribute %q", targetID, line.Attribute.Name)
		}
		allowed := make(map[int]bool)
		for _, value := range src.Values {
			allowed[attr.Values[value.Name]] = true
		}
		for _, id := range line.ValueIDs {
			if !allowed[id] {
				return nil, fmt.Errorf("target template %d has an unlisted value on attribute %q", targetID, line.Attribute.Name)
			}
		}
		lines[line.Attribute.Name] = line
	}
	for _, row := range plan.Layout.Variants {
		actual, err := variantCombination(row, plan.Layout.Values)
		if err != nil {
			return nil, err
		}
		// A coded variant can be missing a whole attribute line. Its SKU identifies the
		// singleton choice that can be added without replacing the record.
		v, ok := coded[string(row.DefaultCode)]
		if row.DefaultCode == "" {
			v, ok = wanted[variantKey(actual)]
		}
		if !ok {
			return nil, fmt.Errorf("target variant %d (%q) has no matching source combination", row.ID, row.DefaultCode)
		}
		for attr, value := range actual {
			if v.Values[attr] != value || lines[attr].ID == 0 {
				return nil, fmt.Errorf("target variant %d (%q) has a different value for %q", row.ID, row.DefaultCode, attr)
			}
		}
		for attr := range lines {
			if _, ok := actual[attr]; !ok {
				return nil, fmt.Errorf("target variant %d has no choice for existing attribute %q", row.ID, attr)
			}
		}
		for attr, value := range v.Values {
			if lines[attr].ID != 0 {
				continue
			}
			if seed, ok := plan.Seed[attr]; ok && seed != value {
				return nil, fmt.Errorf("existing variants need different initial values for attribute %q", attr)
			}
			plan.Seed[attr] = value
		}
		key := variantKey(v.Values)
		if prior := plan.Existing[key]; prior.ID != 0 {
			return nil, fmt.Errorf("target variants %d and %d have the same combination %q", prior.ID, row.ID, key)
		}
		plan.Existing[key] = row
	}
	for i, row := range matches {
		if row.ID != 0 && plan.Existing[variantKey(t.Variants[i].Values)].ID != row.ID {
			return nil, fmt.Errorf("target variant %d changed while reading the catalog", row.ID)
		}
	}
	if plan.NewExclusions, err = planVariantExclusions(t, plan.Layout, wanted); err != nil {
		return nil, err
	}
	return plan, nil
}

func variantCombination(v odoo.CatalogVariant, values map[int]odoo.ProductAttributeValue) (map[string]string, error) {
	var combo = make(map[string]string)

	for _, id := range v.ValueIDs {
		value, ok := values[id]
		if !ok || combo[value.Attribute.Name] != "" {
			return nil, fmt.Errorf("target variant %d has an unknown or repeated attribute value %d", v.ID, id)
		}
		combo[value.Attribute.Name] = value.Value
	}
	return combo, nil
}

func planVariantExclusions(
	t FileTemplate, layout *odoo.CatalogVariantLayout, wanted map[string]FileVariant,
) ([]excludedPair, error) {
	var (
		total   = 1
		all     = make(map[excludedPair]bool)
		pending []excludedPair
	)

	for _, line := range t.AttributeLines {
		// Two-dimensional exclusions can describe the file exactly. For more dimensions
		// a missing tuple does not identify an incompatible pair.
		if len(line.Values) == 0 || (len(t.AttributeLines) != 2 && total > len(wanted)/len(line.Values)) {
			return nil, fmt.Errorf("cannot infer exclusions for incomplete variant combinations")
		}
		total *= len(line.Values)
	}
	if total != len(wanted) {
		if len(t.AttributeLines) != 2 {
			return nil, fmt.Errorf("cannot infer exclusions for incomplete variant combinations")
		}
		a, b := t.AttributeLines[0], t.AttributeLines[1]
		for _, av := range a.Values {
			for _, bv := range b.Values {
				if _, ok := wanted[variantKey(map[string]string{a.Attribute: av.Name, b.Attribute: bv.Name})]; !ok {
					all[orderPair(variantChoice{a.Attribute, av.Name}, variantChoice{b.Attribute, bv.Name})] = true
				}
			}
		}
	}
	for _, rule := range layout.Exclusions {
		for _, id := range rule.OtherIDs {
			a, aOK := layout.Values[rule.Value.ID]
			b, bOK := layout.Values[id]
			pair := orderPair(variantChoice{a.Attribute.Name, a.Value}, variantChoice{b.Attribute.Name, b.Value})
			if _, allowed := all[pair]; !aOK || !bOK || !allowed {
				return nil, fmt.Errorf("target exclusion %d/%d conflicts with the source combinations", rule.Value.ID, id)
			}
			all[pair] = false
		}
	}
	for pair, needed := range all {
		if needed {
			pending = append(pending, pair)
		}
	}
	slices.SortFunc(pending, comparePairs)
	return pending, nil
}

func orderPair(a, b variantChoice) excludedPair {
	if a.Attribute < b.Attribute {
		return excludedPair{a, b}
	}
	return excludedPair{b, a}
}

func comparePairs(a, b excludedPair) int {
	for i := range a {
		if n := cmp.Compare(a[i].Attribute, b[i].Attribute); n != 0 {
			return n
		}
		if n := cmp.Compare(a[i].Value, b[i].Value); n != 0 {
			return n
		}
	}
	return 0
}

func (a *applier) addMissingVariants(ctx context.Context, tp TemplatePlan) error {
	var (
		plan     = tp.AddVariants
		layout   *odoo.CatalogVariantLayout
		err      error
		seeds    []odoo.CatalogAttributeAddition
		updates  []odoo.CatalogAttributeAddition
		pairs    [][2]int
		fresh    TemplatePlan
		problems []string
		placed   map[string]odoo.CatalogVariant
	)

	if layout, err = a.api.ReadCatalogVariantLayout(ctx, tp.TargetID); err != nil {
		return err
	}
	if !reflect.DeepEqual(layout, plan.Layout) {
		return fmt.Errorf("variant layout changed since planning; run the import again to build a fresh plan")
	}
	for _, line := range tp.Template.AttributeLines {
		if seed, ok := plan.Seed[line.Attribute]; ok {
			seeds = append(seeds, odoo.CatalogAttributeAddition{
				AttributeID: a.attrIDs[line.Attribute], ValueIDs: []int{a.valIDs[line.Attribute][seed]},
			})
		}
	}
	if len(seeds) > 0 {
		if err = a.api.AddCatalogAttributeOptions(ctx, tp.TargetID, seeds, true); err != nil {
			return err
		}
		if layout, err = a.api.ReadCatalogVariantLayout(ctx, tp.TargetID); err != nil {
			return err
		}
		if _, err = matchAddedVariants(tp.Template, plan, layout, false); err != nil {
			return err
		}
	}
	for _, line := range tp.Template.AttributeLines {
		attrID := a.attrIDs[line.Attribute]
		i := slices.IndexFunc(layout.Lines, func(l odoo.CatalogAttributeLine) bool { return l.Attribute.ID == attrID })
		if i < 0 {
			return fmt.Errorf("attribute %q was not attached to target template %d", line.Attribute, tp.TargetID)
		}
		row := layout.Lines[i]
		addition := odoo.CatalogAttributeAddition{LineID: row.ID, AttributeID: attrID}
		for _, value := range line.Values {
			id := a.valIDs[line.Attribute][value.Name]
			if !slices.Contains(row.ValueIDs, id) {
				addition.ValueIDs = append(addition.ValueIDs, id)
			}
		}
		if len(addition.ValueIDs) > 0 {
			updates = append(updates, addition)
		}
	}

	// For a sparse two-attribute template, defer regeneration until the exclusion rules
	// are in place, so no unlisted variant is created (even temporarily).
	generate := len(plan.NewExclusions) == 0
	if len(updates) > 0 || (generate && len(layout.Variants) != len(tp.Variants)) {
		if err = a.api.AddCatalogAttributeOptions(ctx, tp.TargetID, updates, generate); err != nil {
			return err
		}
	}
	if !generate {
		if layout, err = a.api.ReadCatalogVariantLayout(ctx, tp.TargetID); err != nil {
			return err
		}
		ids := make(map[variantChoice]int)
		for id, value := range layout.Values {
			ids[variantChoice{value.Attribute.Name, value.Value}] = id
		}
		for _, pair := range plan.NewExclusions {
			pairs = append(pairs, [2]int{ids[pair[0]], ids[pair[1]]})
		}
		if err = a.api.CreateCatalogVariantExclusions(ctx, tp.TargetID, pairs); err != nil {
			return err
		}
	}
	if layout, err = a.api.ReadCatalogVariantLayout(ctx, tp.TargetID); err != nil {
		return err
	}
	placed, err = matchAddedVariants(tp.Template, plan, layout, true)
	if err != nil {
		return err
	}
	if err = a.checkVariantCodes(ctx, plan.Missing, placed); err != nil {
		return err
	}
	for _, v := range tp.Template.Variants {
		row := placed[variantKey(v.Values)]
		if row.DefaultCode == "" {
			if err = a.api.UpdateVariantFields(ctx, row.ID, variantPatch(v, nil)); err != nil {
				return fmt.Errorf("write variant %d (%q): %w", row.ID, v.DefaultCode, err)
			}
		}
	}
	if layout, err = a.api.ReadCatalogVariantLayout(ctx, tp.TargetID); err != nil {
		return err
	}
	if _, err = matchAddedVariants(tp.Template, plan, layout, true); err != nil {
		return err
	}
	byCode := make(map[string][]odoo.CatalogVariant)
	for _, row := range layout.Variants {
		byCode[string(row.DefaultCode)] = append(byCode[string(row.DefaultCode)], row)
	}
	for _, v := range tp.Template.Variants {
		found := byCode[v.DefaultCode]
		if len(found) != 1 || found[0].ID != placed[variantKey(v.Values)].ID {
			return fmt.Errorf("readback did not find variant %q on its expected target record", v.DefaultCode)
		}
	}
	fresh, problems = planTemplate(tp.Template, tp.Template.Name, byCode, &Snapshot{
		UoMs: a.uomIDs, Values: layout.Values,
	})
	if len(problems) > 0 {
		return fmt.Errorf("verify completed variants: %v", problems)
	}
	fresh.AddVariants = plan
	return a.updateTemplate(ctx, fresh)
}

func (a *applier) checkVariantCodes(
	ctx context.Context, missing []FileVariant, placed map[string]odoo.CatalogVariant,
) error {
	var (
		expected = make(map[string]int, len(missing))
		codes    = make([]string, 0, len(missing))
		occupied []odoo.CatalogVariant
		err      error
	)

	for _, v := range missing {
		expected[v.DefaultCode] = placed[variantKey(v.Values)].ID
		codes = append(codes, v.DefaultCode)
	}
	if occupied, err = a.api.FindCatalogVariantCodes(ctx, codes); err != nil {
		return err
	}
	for _, row := range occupied {
		if row.ID != expected[string(row.DefaultCode)] {
			return fmt.Errorf("SKU %q was assigned to target variant %d since planning", row.DefaultCode, row.ID)
		}
	}
	return nil
}

func matchAddedVariants(
	t FileTemplate, plan *variantAdditionPlan, layout *odoo.CatalogVariantLayout, complete bool,
) (map[string]odoo.CatalogVariant, error) {
	var (
		placed = make(map[string]odoo.CatalogVariant)
		wanted = make(map[string]FileVariant)
	)

	for _, v := range t.Variants {
		wanted[variantKey(v.Values)] = v
	}
	for _, row := range layout.Variants {
		combo, err := variantCombination(row, layout.Values)
		if err != nil {
			return nil, err
		}
		key := variantKey(combo)
		v, listed := wanted[key]
		if !listed || placed[key].ID != 0 || (row.DefaultCode != "" && string(row.DefaultCode) != v.DefaultCode) {
			return nil, fmt.Errorf("Odoo returned an unexpected variant %d (%q, %s)", row.ID, row.DefaultCode, key)
		}
		placed[key] = row
	}
	for key, row := range plan.Existing {
		if placed[key].ID != row.ID || (row.DefaultCode != "" && placed[key].DefaultCode != row.DefaultCode) {
			return nil, fmt.Errorf("Odoo did not preserve existing variant %d (%q)", row.ID, row.DefaultCode)
		}
	}
	if complete && len(placed) != len(wanted) {
		return nil, fmt.Errorf("Odoo generated %d of %d source combinations", len(placed), len(wanted))
	}
	return placed, nil
}
