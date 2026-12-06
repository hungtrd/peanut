import "@typespec/http";
import "@typespec/openapi";
import "@peanut/oapi-decorators";
import "../models/common.tsp";
import "../models/error.tsp";
import "../models/user.tsp";
import "./paths/users.tsp";
import "./paths/auth.tsp";

using OpenAPI;
using Peanut;

// The end-user API, served by cmd/client. Callers authenticate with the
// session cookie that POST /api/v1/auth/login sets.
@service(#{ title: "Peanut - Client" })
@info(#{ version: "1.0.0" })
namespace Peanut.Client;
