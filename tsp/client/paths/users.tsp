import "@typespec/http";
import "@peanut/oapi-decorators";

using Http;
using Peanut;

namespace Peanut.Client;

@example(#{ email: "alice@example.com", display_name: "Alice" })
model CreateUserRequest {
  @oapiValidate("required,email,max=254")
  email: string;

  @oapiValidate("required,min=1,max=64")
  display_name: string;
}

@route("/api/v1/users")
@tag("users")
interface Users {
  // Self sign-up. Roles are granted by an admin, never here. A registered
  // email is USER_EMAIL_TAKEN.
  @post
  create(@body body: CreateUserRequest): Created<User> | BadRequestError | ConflictError | InternalServerError;

  @get
  @route("/{id}")
  get(@path id: PublicId): User | NotFoundError | InternalServerError;

  // Binary download: the shape every file or stream endpoint takes.
  @get
  @route("/{id}/avatar")
  avatar(@path id: PublicId):
    | {
        @header contentType: "image/png";
        @body body: bytes;
      }
    | NotFoundError
    | InternalServerError;
}
