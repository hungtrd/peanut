import "@typespec/http";
import "@peanut/oapi-decorators";

using Http;
using Peanut;

namespace Peanut.Admin;

// rolecode is a custom tag registered in pkg/validator: lower-case letter
// first, then lower-case letters, digits or underscores, 2 to 32 long.
@example(#{ roles: #["admin", "viewer"] })
model SetRolesRequest {
  @oapiValidate("required,max=10,unique,dive,rolecode")
  roles: string[];
}

// The interface name is the operationId prefix (AdminUsers_setRoles ->
// AdminUsersSetRoles), which is the key of policy.Admin.
@useAuth(BearerAuth)
@route("/api/v1/admin/users")
@tag("users")
interface AdminUsers {
  @get
  list(...PageParams): ListResponse<User> | UnauthorizedError | InternalServerError;

  @get
  @route("/{id}")
  get(@path id: PublicId): User | UnauthorizedError | NotFoundError | InternalServerError;

  @delete
  @route("/{id}")
  delete(@path id: PublicId): NoContent | UnauthorizedError | NotFoundError | InternalServerError;

  // Replaces the user's roles with exactly this set; an empty set clears them.
  // An unknown role is ROLE_UNKNOWN and changes nothing.
  @put
  @route("/{id}/roles")
  setRoles(@path id: PublicId, @body body: SetRolesRequest):
    | User
    | BadRequestError
    | UnauthorizedError
    | NotFoundError
    | InternalServerError;
}
