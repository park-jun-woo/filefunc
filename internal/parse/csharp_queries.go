package parse

// tree-sitter S-expression queries for C# structural extraction.
// Constants only — no func/type, so no //ff: annotation required (F5).
const (
	csharpNamespaceQuery   = `[(namespace_declaration name: (_) @ns) (file_scoped_namespace_declaration name: (_) @ns)]`
	csharpLocalFuncQuery   = `(local_function_statement name: (identifier) @n)`
	csharpClassQuery       = `[(class_declaration name: (identifier) @t) (struct_declaration name: (identifier) @t) (record_declaration name: (identifier) @t) (enum_declaration name: (identifier) @t)]`
	csharpInterfaceQuery   = `(interface_declaration name: (identifier) @t)`
	csharpMethodQuery      = `(method_declaration name: (identifier) @n)`
	csharpConstructorQuery = `(constructor_declaration name: (identifier) @n)`
	csharpConstFieldQuery  = `(field_declaration (modifier) @m (#eq? @m "const") (variable_declaration (variable_declarator name: (identifier) @v)))`
	csharpCallQuery        = `(invocation_expression function: (identifier) @c)`
	csharpUsingQuery       = `(using_directive) @u`
)
