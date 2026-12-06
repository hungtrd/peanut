import "@typespec/http";
import "@peanut/oapi-decorators";

using Http;
using Peanut;

namespace Peanut.Client;

alias CookieAuth = ApiKeyAuth<ApiKeyLocation.cookie, "sid">;

model LoginRequest {
  @oapiValidate("required,min=1,max=64")
  username: string;

  @oapiValidate("required")
  password: string;
}

@example(#{ user_id: "0195f3a2-7c4e-7b1a-9d3e-000000000001", username: "alice" })
model Principal {
  user_id: PublicId;
  username: string;
}

// Login answers with the session cookie and a redirect, the way a browser
// form login does.
model LoginRedirect {
  @statusCode _: 302;
  @header location: string;
  @header("Set-Cookie") setCookie: string;
}

@route("/api/v1/auth")
@tag("auth")
interface Auth {
  @post
  @route("/login")
  login(
    @header contentType: "application/x-www-form-urlencoded",
    @body body: LoginRequest,
  ): LoginRedirect | BadRequestError | UnauthorizedError | InternalServerError;

  @get
  @route("/me")
  @useAuth(CookieAuth)
  me(): Principal | UnauthorizedError | InternalServerError;
}
