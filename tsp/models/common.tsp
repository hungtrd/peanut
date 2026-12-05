import "@typespec/http";

using Http;

namespace Peanut;

// Externally visible row identifier (UUID). Internal bigint ids never leave
// the database.
@format("uuid")
scalar PublicId extends string;

// ---- success wrappers ----

model Created<T> {
  @statusCode _: 201;
  @body body: T;
}

model NoContent {
  @statusCode _: 204;
}

model ListResponse<T> {
  data: T[];
  total: int64;
  page: int32;
  page_size: int32;
}

// Spread into a list operation: `op list(...PageParams)`. The server clamps
// page_size to 100 (httpx.Paginate).
model PageParams {
  @query page?: int32 = 1;
  @query page_size?: int32 = 20;
}
