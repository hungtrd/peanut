import "@typespec/http";
import "@peanut/oapi-decorators";

using Http;

namespace Peanut;

// Every error has the same body, whatever the status. The client maps `code`
// to its own translated text (errors.<code>) and interpolates `params`;
// `message` is an English fallback for logs and developers.
//
// The body is the one Go type dto.ErrorResponse: @goType stops oapi-codegen
// from emitting a struct per package. Each status still gets its own body
// model so that it carries its own @example in the OpenAPI.

/**
 * Every code the server sends; the client's i18n key is errors.<code>. Open:
 * a client treats a code it does not know by the response status. Each
 * variant is declared once in Go with apperr.Define, and
 * internal/bootstrap/errcodes_test.go fails when this list and the Go
 * registry differ.
 *
 * Pinned to a Go string: the server writes whatever apperr.Define declared.
 */
@goType("string")
union ErrorCode {
  // General codes (pkg/apperr).
  BAD_REQUEST: "BAD_REQUEST",
  VALIDATION_ERROR: "VALIDATION_ERROR",
  UNAUTHORIZED: "UNAUTHORIZED",
  FORBIDDEN: "FORBIDDEN",
  NOT_FOUND: "NOT_FOUND",
  CONFLICT: "CONFLICT",
  PAYLOAD_TOO_LARGE: "PAYLOAD_TOO_LARGE",
  UNSUPPORTED_MEDIA_TYPE: "UNSUPPORTED_MEDIA_TYPE",
  INTERNAL_ERROR: "INTERNAL_ERROR",

  // internal/domain/user.
  USER_EMAIL_TAKEN: "USER_EMAIL_TAKEN",
  USER_NOT_FOUND: "USER_NOT_FOUND",
  ROLE_UNKNOWN: "ROLE_UNKNOWN",

  string,
}

/**
 * One field's failure. code is the validator tag (required, min, email,
 * rolecode, unique...) or a business check (exists). params name the tag's
 * parameter where it has a meaning (min, max, len, values), else "param".
 * The value the user typed is never echoed.
 */
@example(#{ field: "roles[1]", code: "rolecode", params: #{ min: "2", max: "32" } })
@goType("dto.ErrorDetail", "github.com/hungtrd/peanut/internal/dto", "dto")
model ErrorDetail {
  field: string;
  code: string;
  params?: Record<string>;
}

/**
 * The body of every error, whatever the status. Translate code with params;
 * message is a fallback.
 */
@goType("dto.ErrorResponse", "github.com/hungtrd/peanut/internal/dto", "dto")
model ErrorResponse {
  code: ErrorCode;

  /** English, for logs and developers. Not meant for the end user. */
  message: string;

  /** Interpolation values of the top-level message. */
  params?: Record<string>;

  /** One entry per failing field (VALIDATION_ERROR, ROLE_UNKNOWN). */
  details?: ErrorDetail[];

  /** The X-Request-ID of the request, for the user to quote to support. */
  request_id?: string;
}

@example(#{
  code: "VALIDATION_ERROR",
  message: "roles[1] must start with a lower-case letter and contain only a-z, 0-9 and _ (2 to 32 characters)",
  details: #[#{ field: "roles[1]", code: "rolecode", params: #{ min: "2", max: "32" } }],
  request_id: "0195f3a2-7c4e-7b1a-9d3e-00000000abcd",
})
@goType("dto.ErrorResponse", "github.com/hungtrd/peanut/internal/dto", "dto")
model BadRequestBody is ErrorResponse;

@example(#{ code: "UNAUTHORIZED", message: "authentication required", request_id: "0195f3a2-7c4e-7b1a-9d3e-00000000abcd" })
@goType("dto.ErrorResponse", "github.com/hungtrd/peanut/internal/dto", "dto")
model UnauthorizedBody is ErrorResponse;

@example(#{ code: "USER_NOT_FOUND", message: "user not found", request_id: "0195f3a2-7c4e-7b1a-9d3e-00000000abcd" })
@goType("dto.ErrorResponse", "github.com/hungtrd/peanut/internal/dto", "dto")
model NotFoundBody is ErrorResponse;

@example(#{
  code: "USER_EMAIL_TAKEN",
  message: "email already registered",
  params: #{ email: "alice@example.com" },
  request_id: "0195f3a2-7c4e-7b1a-9d3e-00000000abcd",
})
@goType("dto.ErrorResponse", "github.com/hungtrd/peanut/internal/dto", "dto")
model ConflictBody is ErrorResponse;

@example(#{ code: "INTERNAL_ERROR", message: "internal server error", request_id: "0195f3a2-7c4e-7b1a-9d3e-00000000abcd" })
@goType("dto.ErrorResponse", "github.com/hungtrd/peanut/internal/dto", "dto")
model InternalErrorBody is ErrorResponse;

// ---- status-coded wrappers, used in operation return types ----
// They document which statuses an operation answers with; the body is the
// same everywhere.

@error
model BadRequestError {
  @statusCode _: 400;
  @body body: BadRequestBody;
}

@error
model UnauthorizedError {
  @statusCode _: 401;
  @body body: UnauthorizedBody;
}

@error
model NotFoundError {
  @statusCode _: 404;
  @body body: NotFoundBody;
}

@error
model ConflictError {
  @statusCode _: 409;
  @body body: ConflictBody;
}

@error
model InternalServerError {
  @statusCode _: 500;
  @body body: InternalErrorBody;
}
