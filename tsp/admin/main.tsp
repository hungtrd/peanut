import "@typespec/http";
import "@typespec/openapi";
import "@peanut/oapi-decorators";
import "../models/common.tsp";
import "../models/error.tsp";
import "../models/user.tsp";
import "./paths/users.tsp";
import "./paths/roles.tsp";

using OpenAPI;
using Peanut;

// The admin console API, served by cmd/admin on its own listener. Every
// operation needs the admin bearer token.
@service(#{ title: "Peanut - Admin" })
@info(#{ version: "1.0.0" })
namespace Peanut.Admin;
