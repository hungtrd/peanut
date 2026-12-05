import "@typespec/http";
import "@peanut/oapi-decorators";

using Http;
using Peanut;

namespace Peanut.Admin;

@example(#{ code: "admin", name: "Administrator" })
model Role {
  code: string;
  name: string;
}

@useAuth(BearerAuth)
@route("/api/v1/admin/roles")
@tag("roles")
interface AdminRoles {
  @get
  list(): ListResponse<Role> | UnauthorizedError | InternalServerError;
}
