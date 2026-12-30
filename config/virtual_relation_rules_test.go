package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/k1LoW/tbls/schema"
)

func TestVirtualRelationPriority(t *testing.T) {
	strategy, err := SelectNamingStrategy("fms")
	if err != nil {
		t.Fatal(err)
	}

	assetID := &schema.Column{Name: "id_", Type: "bigint", PK: true}
	staffID := &schema.Column{Name: "id_", Type: "bigint", PK: true}
	legacyStaffID := &schema.Column{Name: "id_", Type: "bigint", PK: true}
	projID := &schema.Column{Name: "id_", Type: "bigint", PK: true}
	assetRef := &schema.Column{Name: "asset_id", Type: "bigint"}
	createBy := &schema.Column{Name: "create_by", Type: "bigint"}
	projRef := &schema.Column{Name: "proj_id", Type: "bigint"}

	s := &schema.Schema{Tables: []*schema.Table{
		{Name: "eq_asset", Columns: []*schema.Column{assetID}},
		{Name: "pa_staff", Columns: []*schema.Column{staffID}},
		{Name: "legacy_staff", Columns: []*schema.Column{legacyStaffID}},
		{Name: "sys_proj", Columns: []*schema.Column{projID}},
		{Name: "sr_order", Columns: []*schema.Column{assetRef, createBy, projRef}},
	}}

	if err := mergeAdditionalRelations(s, []AdditionalRelation{{
		Table:         "sr_order",
		Columns:       []string{"create_by"},
		ParentTable:   "legacy_staff",
		ParentColumns: []string{"id_"},
		Def:           "Manual Relation",
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := mergeVirtualRelationRules(s, []VirtualRelationRule{
		{Columns: []string{"asset_id"}, ParentTable: "eq_asset", ParentColumn: "id_"},
		{Columns: []string{"create_by"}, ParentTable: "pa_staff", ParentColumn: "id_"},
	}, virtualRelationOptions{}); err != nil {
		t.Fatal(err)
	}
	mergeDetectedRelations(s, strategy, nil)

	if got, want := len(s.Relations), 3; got != want {
		t.Fatalf("got %d relations, want %d", got, want)
	}
	assertRelation(t, s, "create_by", "legacy_staff", "Manual Relation")
	assertRelation(t, s, "asset_id", "eq_asset", "Mapped Relation")
	assertRelation(t, s, "proj_id", "sys_proj", "Detected Relation")
}

func TestMergeVirtualRelationRulesConflict(t *testing.T) {
	staffTeamID := &schema.Column{Name: "id_", Type: "bigint", PK: true}
	legacyTeamID := &schema.Column{Name: "id_", Type: "bigint", PK: true}
	staffTeamRef := &schema.Column{Name: "staff_team_id", Type: "bigint"}
	s := &schema.Schema{Tables: []*schema.Table{
		{Name: "org_staff_structure", Columns: []*schema.Column{staffTeamID}},
		{Name: "legacy_team", Columns: []*schema.Column{legacyTeamID}},
		{Name: "sr_order", Columns: []*schema.Column{staffTeamRef}},
	}}

	_, err := mergeVirtualRelationRules(s, []VirtualRelationRule{
		{Columns: []string{"staff_team_id"}, ParentTable: "org_staff_structure", ParentColumn: "id_"},
		{Columns: []string{"staff_team_id"}, ParentTable: "legacy_team", ParentColumn: "id_"},
	}, virtualRelationOptions{})
	if err == nil || !strings.Contains(err.Error(), "conflicting virtual relation rules for sr_order.staff_team_id") {
		t.Fatalf("got error %v, want mapping conflict", err)
	}
	if len(s.Relations) != 0 {
		t.Fatalf("conflicting rules must not partially add relations")
	}
}

func TestMergeVirtualRelationRulesPreservesManualPolymorphicRelations(t *testing.T) {
	orderID := &schema.Column{Name: "id_", Type: "bigint", PK: true}
	assetID := &schema.Column{Name: "id_", Type: "bigint", PK: true}
	ownerID := &schema.Column{Name: "owner_id", Type: "bigint"}
	s := &schema.Schema{Tables: []*schema.Table{
		{Name: "sr_order", Columns: []*schema.Column{orderID}},
		{Name: "eq_asset", Columns: []*schema.Column{assetID}},
		{Name: "biz_attachment", Columns: []*schema.Column{ownerID}},
	}}

	if err := mergeAdditionalRelations(s, []AdditionalRelation{
		{Table: "biz_attachment", Columns: []string{"owner_id"}, ParentTable: "sr_order", ParentColumns: []string{"id_"}, Def: "owner_type = ORDER"},
		{Table: "biz_attachment", Columns: []string{"owner_id"}, ParentTable: "eq_asset", ParentColumns: []string{"id_"}, Def: "owner_type = ASSET"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := mergeVirtualRelationRules(s, []VirtualRelationRule{{
		Columns: []string{"owner_id"}, ParentTable: "eq_asset", ParentColumn: "id_",
	}}, virtualRelationOptions{}); err != nil {
		t.Fatal(err)
	}

	if got, want := len(s.Relations), 2; got != want {
		t.Fatalf("got %d relations, want %d manual polymorphic relations", got, want)
	}
}

func TestMergeVirtualRelationRulesTableScope(t *testing.T) {
	assetID := &schema.Column{Name: "id_", Type: "bigint", PK: true}
	srAssetRef := &schema.Column{Name: "asset_id", Type: "bigint"}
	historyAssetRef := &schema.Column{Name: "asset_id", Type: "bigint"}
	eqAssetRef := &schema.Column{Name: "asset_id", Type: "bigint"}
	s := &schema.Schema{Tables: []*schema.Table{
		{Name: "eq_asset", Columns: []*schema.Column{assetID, eqAssetRef}},
		{Name: "sr_order", Columns: []*schema.Column{srAssetRef}},
		{Name: "sr_history_order", Columns: []*schema.Column{historyAssetRef}},
	}}

	if _, err := mergeVirtualRelationRules(s, []VirtualRelationRule{{
		Tables:        []string{"sr_*"},
		ExcludeTables: []string{"sr_history_*"},
		Columns:       []string{"asset_id"},
		ParentTable:   "eq_asset",
		ParentColumn:  "id_",
	}}, virtualRelationOptions{}); err != nil {
		t.Fatal(err)
	}

	if got, want := len(s.Relations), 1; got != want {
		t.Fatalf("got %d scoped relations, want %d", got, want)
	}
	if s.Relations[0].Table.Name != "sr_order" {
		t.Fatalf("unexpected scoped child table %s", s.Relations[0].Table.Name)
	}
}

func TestMergeVirtualRelationRulesSkipsTypeMismatch(t *testing.T) {
	staffID := &schema.Column{Name: "id_", Type: "bigint(20)", PK: true}
	invalidCreateBy := &schema.Column{Name: "create_by", Type: "varchar(255)"}
	validCreateBy := &schema.Column{Name: "create_by", Type: "bigint(20)"}
	s := &schema.Schema{Tables: []*schema.Table{
		{Name: "pa_staff", Columns: []*schema.Column{staffID}},
		{Name: "fm_user_form_data", Columns: []*schema.Column{invalidCreateBy}},
		{Name: "sr_order", Columns: []*schema.Column{validCreateBy}},
	}}

	warnings, err := mergeVirtualRelationRules(s, []VirtualRelationRule{{
		Columns: []string{"create_by"}, ParentTable: "pa_staff", ParentColumn: "id_",
	}}, virtualRelationOptions{})
	if err != nil {
		t.Fatalf("type mismatch must not stop generation: %v", err)
	}
	if got, want := len(warnings), 1; got != want {
		t.Fatalf("got %d warnings, want %d", got, want)
	}
	if !strings.Contains(warnings[0], "字段类型不匹配：fm_user_form_data.create_by（varchar(255)）与 pa_staff.id_（bigint(20)），已跳过该关系") {
		t.Fatalf("unexpected warning: %s", warnings[0])
	}
	if got, want := len(s.Relations), 1; got != want {
		t.Fatalf("got %d relations, want valid matches to continue", got)
	}
	assertRelation(t, s, "create_by", "pa_staff", "Mapped Relation")
}

func TestSortRelationsByChildTablePreservesPriority(t *testing.T) {
	fmTable := &schema.Table{Name: "fm_user_form_data"}
	orderTable := &schema.Table{Name: "sr_order"}
	s := &schema.Schema{Relations: []*schema.Relation{
		{Table: orderTable, Def: "Manual Relation"},
		{Table: fmTable, Def: "Detected Relation"},
		{Table: orderTable, Def: "Mapped Relation"},
		{Table: orderTable, Def: "Detected Relation"},
	}}

	sortRelationsByChildTable(s)

	wantTables := []string{"fm_user_form_data", "sr_order", "sr_order", "sr_order"}
	wantOrderDefs := []string{"Manual Relation", "Mapped Relation", "Detected Relation"}
	for i, want := range wantTables {
		if got := s.Relations[i].Table.Name; got != want {
			t.Fatalf("relation %d table = %s, want %s", i, got, want)
		}
	}
	for i, want := range wantOrderDefs {
		if got := s.Relations[i+1].Def; got != want {
			t.Fatalf("sr_order relation %d def = %s, want %s", i, got, want)
		}
	}
}

func TestWriteVirtualRelationWarnings(t *testing.T) {
	baseDir := t.TempDir()
	c := &Config{DocPath: filepath.Join(baseDir, "docs", "database")}
	warnings := []string{
		"虚拟关系规则 1：字段类型不匹配，已跳过该关系",
		"虚拟关系规则 2：未找到父表 pa_staff，已跳过该规则",
	}

	logPath, err := c.writeVirtualRelationWarnings(warnings)
	if err != nil {
		t.Fatal(err)
	}
	wantPath := filepath.Join(baseDir, "docs", VirtualRelationWarningsFileName)
	if logPath != wantPath {
		t.Fatalf("log path = %s, want %s", logPath, wantPath)
	}
	content, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	wantContent := "警告：" + strings.Join(warnings, "\n警告：") + "\n"
	if string(content) != wantContent {
		t.Fatalf("log content = %q, want %q", content, wantContent)
	}

	if _, err := c.writeVirtualRelationWarnings(nil); err != nil {
		t.Fatal(err)
	}
	content, err = os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(content) != 0 {
		t.Fatalf("warning log must be empty when the latest run has no warnings: %q", content)
	}
}

func TestMergeDetectedRelationsFMSCrossModuleUniqueSuffix(t *testing.T) {
	strategy, err := SelectNamingStrategy("fms")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("unique candidate", func(t *testing.T) {
		assetID := &schema.Column{Name: "id_", Type: "bigint", PK: true}
		assetRef := &schema.Column{Name: "asset_id", Type: "bigint"}
		s := &schema.Schema{Tables: []*schema.Table{
			{Name: "eq_asset", Columns: []*schema.Column{assetID}},
			{Name: "sr_order", Columns: []*schema.Column{assetRef}},
		}}

		mergeDetectedRelations(s, strategy, nil)

		if got, want := len(s.Relations), 1; got != want {
			t.Fatalf("got %d relations, want %d", got, want)
		}
		assertRelation(t, s, "asset_id", "eq_asset", "Detected Relation")
	})

	t.Run("ambiguous candidates", func(t *testing.T) {
		eqAssetID := &schema.Column{Name: "id_", Type: "bigint", PK: true}
		fmAssetID := &schema.Column{Name: "id_", Type: "bigint", PK: true}
		assetRef := &schema.Column{Name: "asset_id", Type: "bigint"}
		s := &schema.Schema{Tables: []*schema.Table{
			{Name: "eq_asset", Columns: []*schema.Column{eqAssetID}},
			{Name: "fm_asset", Columns: []*schema.Column{fmAssetID}},
			{Name: "sr_order", Columns: []*schema.Column{assetRef}},
		}}

		mergeDetectedRelations(s, strategy, nil)

		if len(s.Relations) != 0 {
			t.Fatalf("ambiguous cross-module candidates must not create a relation")
		}
	})
}

func assertRelation(t *testing.T, s *schema.Schema, childColumn, parentTable, def string) {
	t.Helper()
	for _, relation := range s.Relations {
		if len(relation.Columns) == 1 && relation.Columns[0].Name == childColumn {
			if relation.ParentTable.Name != parentTable || relation.Def != def {
				t.Fatalf("relation for %s is %s (%s), want %s (%s)", childColumn, relation.ParentTable.Name, relation.Def, parentTable, def)
			}
			return
		}
	}
	t.Fatalf("relation for child column %s not found", childColumn)
}

func TestVirtualRelationIgnore(t *testing.T) {
	strategy, err := SelectNamingStrategy("fms")
	if err != nil {
		t.Fatal(err)
	}

	pk := func() *schema.Column { return &schema.Column{Name: "id_", Type: "bigint", PK: true} }
	ref := func(name string) *schema.Column { return &schema.Column{Name: name, Type: "bigint"} }
	s := &schema.Schema{Tables: []*schema.Table{
		{Name: "pa_staff", Columns: []*schema.Column{pk()}},
		{Name: "legacy_staff", Columns: []*schema.Column{pk()}},
		{Name: "eq_asset", Columns: []*schema.Column{pk()}},
		{Name: "eq_certificate", Columns: []*schema.Column{ref("asset_id"), ref("create_by")}},
		{Name: "eq_asset_bak", Columns: []*schema.Column{ref("asset_id"), ref("create_by")}},
		{Name: "sr_order", Columns: []*schema.Column{pk()}},
		{Name: "sr_order_hrs", Columns: []*schema.Column{ref("order_id"), ref("create_by")}},
		{Name: "sys_object", Columns: []*schema.Column{pk()}},
		{Name: "sys_mq_record", Columns: []*schema.Column{ref("object_id")}},
	}}
	if err := mergeAdditionalRelations(s, []AdditionalRelation{{
		Table: "sr_order_hrs", Columns: []string{"create_by"}, ParentTable: "legacy_staff", ParentColumns: []string{"id_"}, Def: "Manual Relation",
	}}); err != nil {
		t.Fatal(err)
	}

	ignores := newVirtualRelationIgnores(s, []VirtualRelationIgnore{
		{Tables: []string{"*_bak"}},
		{Tables: []string{"eq_certificate"}, Columns: []string{"asset_id"}},
		{ParentTable: "sys_object"},
		// Manual relations are never ignored, so this entry suppresses nothing.
		{Tables: []string{"sr_order_hrs"}, Columns: []string{"create_by"}},
	})
	warnings, err := mergeVirtualRelationRules(s, []VirtualRelationRule{
		{Columns: []string{"create_by"}, ParentTable: "pa_staff", ParentColumn: "id_"},
	}, virtualRelationOptions{ignores: ignores})
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected rule warnings: %v", warnings)
	}
	mergeDetectedRelations(s, strategy, ignores)

	got := relationKeys(s)
	want := []string{
		"sr_order_hrs.create_by -> legacy_staff.id_",
		"eq_certificate.create_by -> pa_staff.id_",
		"sr_order_hrs.order_id -> sr_order.id_",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("relations =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	unused := ignores.unusedWarnings()
	if len(unused) != 1 || unused[0] != "虚拟关系忽略项 4：未拦截任何关系，可能已过期" {
		t.Fatalf("unused ignore warnings = %v", unused)
	}
}

func TestVirtualRelationIgnoreStopsLowerPriorityDetection(t *testing.T) {
	strategy, err := SelectNamingStrategy("fms")
	if err != nil {
		t.Fatal(err)
	}
	s := &schema.Schema{Tables: []*schema.Table{
		{Name: "sr_order", Columns: []*schema.Column{{Name: "id_", Type: "bigint", PK: true}}},
		{Name: "legacy_order", Columns: []*schema.Column{{Name: "id_", Type: "bigint", PK: true}}},
		{Name: "sr_order_hrs", Columns: []*schema.Column{{Name: "order_id", Type: "bigint"}}},
	}}
	ignores := newVirtualRelationIgnores(s, []VirtualRelationIgnore{
		{Tables: []string{"sr_order_hrs"}, Columns: []string{"order_id"}, ParentTable: "legacy_order"},
	})
	if _, err := mergeVirtualRelationRules(s, []VirtualRelationRule{
		{Columns: []string{"order_id"}, ParentTable: "legacy_order", ParentColumn: "id_"},
	}, virtualRelationOptions{ignores: ignores}); err != nil {
		t.Fatal(err)
	}
	mergeDetectedRelations(s, strategy, ignores)

	if len(s.Relations) != 0 {
		t.Fatalf("an ignored rule match must not fall back to automatic detection: %v", relationKeys(s))
	}
	if unused := ignores.unusedWarnings(); len(unused) != 0 {
		t.Fatalf("unexpected unused ignore warnings: %v", unused)
	}
}

func TestVirtualRelationIgnoreSilencesTypeMismatch(t *testing.T) {
	s := &schema.Schema{Tables: []*schema.Table{
		{Name: "pa_staff", Columns: []*schema.Column{{Name: "id_", Type: "bigint(20)", PK: true}}},
		{Name: "fm_user_form_data", Columns: []*schema.Column{{Name: "create_by", Type: "varchar(255)"}}},
	}}
	ignores := newVirtualRelationIgnores(s, []VirtualRelationIgnore{
		{Tables: []string{"fm_user_form_data"}, Columns: []string{"create_by"}},
	})
	warnings, err := mergeVirtualRelationRules(s, []VirtualRelationRule{
		{Columns: []string{"create_by"}, ParentTable: "pa_staff", ParentColumn: "id_"},
	}, virtualRelationOptions{ignores: ignores})
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 || len(s.Relations) != 0 {
		t.Fatalf("warnings = %v, relations = %v; want both empty", warnings, relationKeys(s))
	}
	if unused := ignores.unusedWarnings(); len(unused) != 0 {
		t.Fatalf("an entry that silences a mismatch is in use: %v", unused)
	}
}

func TestMergeVirtualRelationRulesSelfReference(t *testing.T) {
	s := &schema.Schema{Tables: []*schema.Table{
		{Name: "org_location", Columns: []*schema.Column{
			{Name: "id_", Type: "bigint", PK: true},
			{Name: "parent_id", Type: "bigint"},
		}},
		{Name: "sys_menus", Columns: []*schema.Column{
			{Name: "id_", Type: "bigint", PK: true},
			{Name: "parent_id", Type: "bigint"},
		}},
		{Name: "sys_menus_root", Columns: []*schema.Column{{Name: "id_", Type: "bigint", PK: true}}},
		{Name: "sys_tree_node", Columns: []*schema.Column{
			{Name: "code", Type: "varchar(50)", PK: true},
			{Name: "parent_id", Type: "bigint"},
		}},
	}}
	if err := mergeAdditionalRelations(s, []AdditionalRelation{{
		Table: "sys_menus", Columns: []string{"parent_id"}, ParentTable: "sys_menus_root", ParentColumns: []string{"id_"}, Def: "Manual Relation",
	}}); err != nil {
		t.Fatal(err)
	}

	warnings, err := mergeVirtualRelationRules(s, []VirtualRelationRule{
		{Columns: []string{"parent_id"}, SelfReference: true, ParentColumn: "id_", Def: "上级 → 本表"},
	}, virtualRelationOptions{})
	if err != nil {
		t.Fatal(err)
	}

	got := relationKeys(s)
	want := []string{
		"sys_menus.parent_id -> sys_menus_root.id_",
		"org_location.parent_id -> org_location.id_",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("relations =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if s.Relations[1].Def != "上级 → 本表" {
		t.Fatalf("self reference def = %q", s.Relations[1].Def)
	}
	if len(warnings) != 1 || warnings[0] != "虚拟关系规则 1：sys_tree_node 没有主键字段 id_，已跳过该关系" {
		t.Fatalf("warnings = %v", warnings)
	}
}

func TestMergeVirtualRelationRulesSelfReferenceValidation(t *testing.T) {
	s := &schema.Schema{}
	tests := []struct {
		name string
		rule VirtualRelationRule
		want string
	}{
		{"parent table", VirtualRelationRule{Columns: []string{"parent_id"}, SelfReference: true, ParentTable: "org_location", ParentColumn: "id_"}, "parentTable must be empty when selfReference is true"},
		{"parent column", VirtualRelationRule{Columns: []string{"parent_id"}, SelfReference: true}, "parentColumn is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := mergeVirtualRelationRules(s, []VirtualRelationRule{tt.rule}, virtualRelationOptions{})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got error %v, want %q", err, tt.want)
			}
		})
	}
}

func TestSameColumnTypeIgnoreIntegerWidth(t *testing.T) {
	tests := []struct {
		child, parent string
		ignoreWidth   bool
		want          bool
	}{
		{"bigint(20)", "bigint(20)", false, true},
		{"bigint(25)", "bigint(20)", false, false},
		{"bigint(25)", "bigint(20)", true, true},
		{"BIGINT(20)", "bigint", true, true},
		{"int(11)", "int(10)", true, true},
		{"tinyint(1)", "tinyint(4)", true, true},
		{"bigint(20) unsigned", "bigint(25) unsigned", true, true},
		{"bigint(20) unsigned", "bigint(20)", true, false},
		{"int(11)", "bigint(11)", true, false},
		{"varchar(50)", "varchar(100)", true, false},
	}
	for _, tt := range tests {
		got := sameColumnType(&schema.Column{Type: tt.child}, &schema.Column{Type: tt.parent}, tt.ignoreWidth)
		if got != tt.want {
			t.Errorf("sameColumnType(%q, %q, %v) = %v, want %v", tt.child, tt.parent, tt.ignoreWidth, got, tt.want)
		}
	}
}

func TestModifySchemaVirtualRelationOptions(t *testing.T) {
	newSchema := func() *schema.Schema {
		return &schema.Schema{Tables: []*schema.Table{
			{Name: "eq_asset", Columns: []*schema.Column{{Name: "id_", Type: "bigint(20)", PK: true}}},
			{Name: "sr_order", Columns: []*schema.Column{
				{Name: "id_", Type: "bigint(20)", PK: true},
				{Name: "parent_id", Type: "bigint(25)"},
				// Only the unique suffix fallback could map this to eq_asset.
				{Name: "asset_id", Type: "bigint(20)"},
			}},
			{Name: "sr_order_hrs", Columns: []*schema.Column{{Name: "order_id", Type: "bigint(25)"}}},
			{Name: "sr_order_bak", Columns: []*schema.Column{{Name: "order_id", Type: "bigint(20)"}}},
		}}
	}
	newConfig := func(t *testing.T) *Config {
		t.Helper()
		c, err := New()
		if err != nil {
			t.Fatal(err)
		}
		c.DocPath = filepath.Join(t.TempDir(), "docs", "database")
		suffixMatch := false
		c.DetectVirtualRelations = DetectVirtualRelations{
			Enabled:            true,
			Strategy:           "fms",
			SuffixMatch:        &suffixMatch,
			IgnoreIntegerWidth: true,
			Rules: []VirtualRelationRule{
				{Columns: []string{"parent_id"}, SelfReference: true, ParentColumn: "id_"},
			},
			Ignore: []VirtualRelationIgnore{
				{Tables: []string{"*_bak"}},
				{Tables: []string{"retired_*"}},
			},
		}
		return c
	}
	readLog := func(t *testing.T, c *Config) string {
		t.Helper()
		content, err := os.ReadFile(filepath.Join(filepath.Dir(c.DocPath), VirtualRelationWarningsFileName))
		if err != nil {
			t.Fatal(err)
		}
		return string(content)
	}

	t.Run("relations and unused entries", func(t *testing.T) {
		c := newConfig(t)
		s := newSchema()
		if err := c.ModifySchema(s); err != nil {
			t.Fatal(err)
		}
		got := relationKeys(s)
		want := []string{
			"sr_order.parent_id -> sr_order.id_",
			"sr_order_hrs.order_id -> sr_order.id_",
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Fatalf("relations =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
		if got, want := readLog(t, c), "警告：虚拟关系忽略项 2：未拦截任何关系，可能已过期\n"; got != want {
			t.Fatalf("warning log = %q, want %q", got, want)
		}
	})

	t.Run("table filters skip the unused check", func(t *testing.T) {
		c := newConfig(t)
		c.Include = []string{"sr_order", "sr_order_hrs"}
		if err := c.ModifySchema(newSchema()); err != nil {
			t.Fatal(err)
		}
		if got := readLog(t, c); got != "" {
			t.Fatalf("warning log = %q, want empty", got)
		}
	})
}

func TestValidateVirtualRelationOptions(t *testing.T) {
	suffixMatch := false
	tests := []struct {
		name    string
		detect  DetectVirtualRelations
		wantErr string
	}{
		{"suffixMatch with fms", DetectVirtualRelations{Strategy: "fms", SuffixMatch: &suffixMatch}, ""},
		{"suffixMatch with another strategy", DetectVirtualRelations{Strategy: "default", SuffixMatch: &suffixMatch}, "suffixMatch is only supported by the fms strategy"},
		{"ignore by parent table", DetectVirtualRelations{Ignore: []VirtualRelationIgnore{{ParentTable: "sys_object"}}}, ""},
		{"empty ignore entry", DetectVirtualRelations{Ignore: []VirtualRelationIgnore{{Tables: []string{"tmp_*"}}, {}}}, "detectVirtualRelations.ignore[1] must specify tables, columns, or parentTable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := New()
			if err != nil {
				t.Fatal(err)
			}
			c.DetectVirtualRelations = tt.detect
			err = c.validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("got error %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func relationKeys(s *schema.Schema) []string {
	keys := make([]string, 0, len(s.Relations))
	for _, r := range s.Relations {
		keys = append(keys, r.Table.Name+"."+r.Columns[0].Name+" -> "+r.ParentTable.Name+"."+r.ParentColumns[0].Name)
	}
	return keys
}
