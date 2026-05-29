package parse

// tree-sitter S-expression queries for Java structural extraction.
// Constants only — no func/type, so no //ff: annotation required (F5).
const (
	javaPackageQuery     = `(package_declaration (_) @ns)`
	javaClassQuery       = `[(class_declaration name: (identifier) @t) (enum_declaration name: (identifier) @t) (record_declaration name: (identifier) @t)]`
	javaInterfaceQuery   = `(interface_declaration name: (identifier) @t)`
	javaMethodQuery      = `(method_declaration name: (identifier) @n)`
	javaConstructorQuery = `(constructor_declaration name: (identifier) @n)`
	javaConstFieldQuery  = `(field_declaration (modifiers) @m (variable_declarator name: (identifier) @v) (#match? @m "final"))`
	javaCallQuery        = `(method_invocation name: (identifier) @c)`
	javaImportQuery      = `(import_declaration) @u`
)
