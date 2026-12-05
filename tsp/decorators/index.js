import { setExtension } from "@typespec/openapi";

/**
 * @param {import("@typespec/compiler").DecoratorContext} context
 * @param {import("@typespec/compiler").ModelProperty} target
 * @param {string} rule
 */
export function $oapiValidate(context, target, rule) {
  setExtension(context.program, target, "x-oapi-codegen-extra-tags", { validate: rule });
}

/**
 * Instructs oapi-codegen to use an existing Go type instead of generating a new struct.
 * Sets x-go-type and x-go-type-import extensions on the target model.
 *
 * @param {import("@typespec/compiler").DecoratorContext} context
 * @param {import("@typespec/compiler").Model | import("@typespec/compiler").Union} target
 * @param {string} qualifiedName - Fully qualified Go type, e.g. "dto.ErrorResponse", or a builtin such as "string"
 * @param {string} [importPath] - Go import path, e.g. "github.com/hungtrd/peanut/internal/dto"; omit for a builtin
 * @param {string} [importName] - Import alias; defaults to the package portion of qualifiedName
 */
export function $goType(context, target, qualifiedName, importPath, importName) {
  setExtension(context.program, target, "x-go-type", qualifiedName);
  if (!importPath) {
    return;
  }
  setExtension(context.program, target, "x-go-type-import", {
    name: importName ?? qualifiedName.split(".")[0],
    path: importPath,
  });
}
