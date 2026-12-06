import "./index.js";

using TypeSpec.Reflection;

extern dec oapiValidate(target: ModelProperty, rule: valueof string);
// goType pins a model (or a union) to an existing Go type. Without an import
// path the name is a builtin, e.g. @goType("string") for an open union.
extern dec goType(
  target: Model | Union,
  qualifiedName: valueof string,
  importPath?: valueof string,
  importName?: valueof string
);
