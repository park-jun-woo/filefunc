package parse

// tree-sitter S-expression queries for Rust structural extraction.
// Constants only — no func/type, so no //ff: annotation required (F5).
const (
	rustModQuery    = `(mod_item name: (identifier) @ns)`
	rustTypeQuery   = `[(struct_item name: (type_identifier) @t) (enum_item name: (type_identifier) @t) (trait_item name: (type_identifier) @t) (union_item name: (type_identifier) @t) (type_item name: (type_identifier) @t)]`
	rustConstQuery  = `[(const_item name: (identifier) @v) (static_item name: (identifier) @v)]`
	rustCallQuery   = `(call_expression function: (identifier) @c)`
	rustUseQuery    = `(use_declaration) @u`
)
