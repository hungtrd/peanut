# peanut

Boilerplate Go backend trên PostgreSQL. HTTP framework (net/http, echo, gin) và tầng truy cập dữ liệu (sqlc, gorm) được chọn lúc tạo project. Kiến trúc giữ cho việc đổi một trong hai về sau chỉ chạm phần rìa, không chạm domain, handler hay các package phụ thuộc.

API chia module, mỗi module một binary và một cổng:

| Module | Lệnh | Cổng | Xác thực | Spec |
| --- | --- | --- | --- | --- |
| client | `cmd/client` | `:8080` | session cookie `sid` | `tsp/client` -> `openapi/client.yaml` |
| admin | `cmd/admin` | `:8081` | `Authorization: Bearer $ADMIN_TOKEN` | `tsp/admin` -> `openapi/admin.yaml` |

## Cần cài

- Go, Docker (Postgres cho dev và cho test qua testcontainers)
- Node.js + npm (TypeSpec)
- `sqlc`, `goose` (tuỳ chọn, migration cũng chạy được từ binary với `MIGRATE=1`)

```sh
cd tsp && npm install && cd ..
```

## Lệnh

```sh
make generate FW=std        # tsp/<module> -> openapi/<module>.yaml -> gen/api/<module>/<tag> + sqlc
make test FW=gin            # vet riêng: make vet FW=gin
make matrix                 # sinh lại gen/api cho std, echo, gin rồi vet + test -race từng cái; kết thúc ở std
make up                     # Postgres ở localhost:5432
make run-client FW=echo STORE=gorm          # :8080, tự migrate
make run-admin ADMIN_TOKEN=change-me-0123456 # :8081, token ít nhất 16 ký tự
```

Khi chạy, mỗi binary phục vụ Swagger UI tại `/swagger-ui/` và spec của chính nó tại `/openapi/<module>.yaml` (xem [Swagger UI](#swagger-ui)).

`FW` phải khớp giữa `generate`, `vet`, `test` và `run-*`: build tag của adapter phải đi cùng generator đã sinh `gen/api`.

## Cấu trúc

```
tsp/
  decorators/                 @oapiValidate, @goType
  models/                     model dùng chung các module
  client/, admin/             mỗi module: main.tsp + tspconfig.yaml + paths/<tag>.tsp
openapi/<module>.yaml         sinh từ tsp/<module>
openapi/embed.go, ui/         embed spec + Swagger UI vào binary
gen/api/<module>/<tag>/       oapi-codegen strict server, một package một tag; sinh ra, không sửa tay
gen/sqlc/                     sqlc; sinh ra, không sửa tay
db/migrations/                goose, nguồn duy nhất của schema (không AutoMigrate)
db/queries/                   query sqlc, một file một bảng
cmd/client/, cmd/admin/       entry point mỗi module
internal/
  bootstrap/                  composition root: chọn store, lắp HTTP stack từng module
  domain/<name>/              nghiệp vụ + port (interface store) khai báo ở phía dùng
  store/{sqlcstore,gormstore}/  implement port; storetest/ là contract test chung
  transport/http/
    handler/{client,admin}/   implement StrictServerInterface, không biết framework
    handler/view/             map domain -> dto dùng chung các module (dto.User)
    docs/                     phục vụ spec + Swagger UI, bật bằng SWAGGER_UI
    server/                   adapter: std.go | echo.go | gin.go, chọn bằng build tag
    middleware/               net/http middleware, bọc ngoài framework
    policy/                   chính sách route theo operationId, một map mỗi module
    httpx/                    ghi lỗi, validate, kiểu hook theo operation
  appctx/                     giá trị theo request (request id, principal)
  dto/                        type wire dùng chung, được ghim bằng @goType (ErrorResponse, User)
  platform/dberr/             từ vựng lỗi DB chung của các store
pkg/apperr/                   lỗi có mã: Define(code, kind), registry các mã
pkg/validator/                go-playground validator + tag tự viết (rolecode, phone, date, password)
tools/archtest/               ép ranh giới import
```

## Ranh giới (ép bằng `tools/archtest`)

- Chỉ `internal/transport/http/server` (và `gen/api`) biết echo/gin.
- Chỉ `sqlcstore` dùng `gen/sqlc`, chỉ `gormstore` dùng gorm.
- `internal/domain` không import net/http, `gen/`, pgx, gorm hay framework.
- `internal/transport` không chạm DB. `pkg/` không import `internal/`.

## Đổi framework

1. `make generate-api FW=<fw>`: cùng đường dẫn package, chỉ đổi generator.
2. Giữ `internal/transport/http/server/<fw>.go`, xoá adapter kia.
3. Đổi build tag trong lệnh build.

## Đổi store

Thêm hoặc giữ `internal/store/<impl>/`, sửa một nhánh trong `bootstrap.newUserStore`. Bộ `storetest` phải pass cho implement mới.

## Custom validator

`pkg/validator/rolecode.go` là mẫu: một regex, đăng ký tag `rolecode` trong `init()`, có message riêng. Dùng trong TypeSpec:

```tsp
model SetRolesRequest {
  @oapiValidate("required,max=10,unique,dive,rolecode")
  roles: string[];
}
```

Lỗi trả về có `details[].code` là tag, `params` là tham số của tag (xem [Lỗi trả về](#lỗi-trả-về)):

```json
{"code":"VALIDATION_ERROR","message":"roles[1] must start with a lower-case letter ...",
 "details":[{"field":"roles[1]","code":"rolecode","params":{"max":"32","min":"2"}}],
 "request_id":"6e01df6c-49dd-43a2-99db-57d7fb05e29c"}
```

Tag có tham số mang tên riêng khi có nghĩa: `min`, `max`, `len`, `gt`, `gte`, `lt`, `lte`, `eq`, `ne` giữ tên tag (`{"min":"8"}`), `oneof` thành `{"values":"a b"}`, còn lại là `{"param":"..."}`. Tag tự viết không có tham số có thể khai giới hạn cố định trong `fixedParams` (`rolecode` -> `{"min":"2","max":"32"}`). Giá trị người dùng nhập không bao giờ được trả lại, vì có thể là mật khẩu.

## Lỗi trả về

Mọi status dùng cùng một body (`dto.ErrorResponse`, khai trong `tsp/models/error.tsp`):

```json
{
  "code": "USER_EMAIL_TAKEN",
  "message": "email already registered",
  "params": {"email": "a@example.com"},
  "details": [{"field": "roles", "code": "exists", "params": {"value": "ghost"}}],
  "request_id": "smoke-409"
}
```

| Trường | Ý nghĩa |
| --- | --- |
| `code` | Bắt buộc, UPPER_SNAKE, ổn định. FE dùng làm khoá i18n (`errors.<code>`). Mã chung (`BAD_REQUEST`, `VALIDATION_ERROR`, `UNAUTHORIZED`, `FORBIDDEN`, `NOT_FOUND`, `CONFLICT`, `PAYLOAD_TOO_LARGE`, `UNSUPPORTED_MEDIA_TYPE`, `INTERNAL_ERROR`) hoặc mã của domain (`USER_EMAIL_TAKEN`, `USER_NOT_FOUND`, `ROLE_UNKNOWN`). |
| `message` | Tiếng Anh, cho log và developer. FE không hiển thị trực tiếp, chỉ dùng làm fallback. |
| `params` | Tuỳ chọn, `map[string]string`: giá trị nội suy vào thông báo của `code`. |
| `details` | Tuỳ chọn, một phần tử cho mỗi field lỗi: `{field, code, params}`. |
| `request_id` | Lấy từ `X-Request-ID`, để người dùng báo lại khi cần hỗ trợ. |

Lỗi 500 luôn là `{"code":"INTERNAL_ERROR","message":"internal server error","request_id":"..."}`; nguyên nhân thật chỉ nằm trong log. Union mở `ErrorCode` trong spec liệt kê mọi mã cho FE; FE gặp mã lạ thì xử lý theo status.

### Thêm mã lỗi

1. **Khai mã một lần** bằng `apperr.Define`, ngay trong package trả nó. Kind quyết định HTTP status (`httpx.WriteError`), domain không biết HTTP:
   ```go
   // internal/domain/user/user.go
   var ErrEmailTaken = apperr.Define("USER_EMAIL_TAKEN", apperr.KindConflict)

   return ErrEmailTaken.New("email already registered").WithParams(map[string]string{"email": p.Email})
   ```
   Mã sai định dạng hoặc trùng sẽ panic lúc khởi động. Kiểm lỗi bằng `apperr.Is(err, user.ErrEmailTaken)` hoặc `apperr.IsKind(err, apperr.KindConflict)`.
2. **Thêm biến thể vào `union ErrorCode`** trong `tsp/models/error.tsp`, rồi `make generate-tsp`.
3. **`internal/bootstrap/errcodes_test.go`** fail nếu registry Go và union trong spec lệch nhau. Domain mới phải được nối vào `bootstrap` thì mã của nó mới vào registry.

## Viết spec

Mỗi module có namespace riêng (`Peanut.Client`, `Peanut.Admin`); model dùng chung nằm trong `Peanut` (`tsp/models`). Mỗi tag là một `interface`: prefix đường dẫn và `@tag` chỉ khai một lần.

```tsp
@useAuth(BearerAuth)
@route("/api/v1/admin/users")
@tag("users")
interface AdminUsers {
  @get list(...PageParams): ListResponse<User> | UnauthorizedError | InternalServerError;

  @put @route("/{id}/roles")
  setRoles(@path id: PublicId, @body body: SetRolesRequest): User | BadRequestError | NotFoundError | InternalServerError;
}
```

- **Tên interface là prefix của operationId:** `AdminUsers_setRoles` -> method Go `AdminUsersSetRoles` -> khoá trong `policy.Admin`. Đổi tên interface là đổi policy.
- **`...PageParams`** (`tsp/models/common.tsp`) thêm `page` (mặc định 1) và `page_size` (mặc định 20). Handler vẫn gọi `httpx.Paginate`, hàm này kẹp `page_size` tối đa 100.
- **Wrapper lỗi theo status** (`BadRequestError`, `UnauthorizedError`, `NotFoundError`, `ConflictError`, `InternalServerError`) ghi vào spec các status mà operation có thể trả. Body thì giống nhau.
- **Model dùng ở nhiều module được ghim về `internal/dto` bằng `@goType`** (`User` -> `dto.User`). Nhờ vậy oapi-codegen không sinh mỗi package một bản, và handler của mọi module dùng chung một mapper `view.User`. `internal/dto/schema_test.go` kiểm từng type bị ghim khớp từng field với spec. Không dùng `@goType` cho model generic (`ListResponse<T>`).
- **Tên schema của model dùng chung có prefix namespace** (`Peanut.User`), vì chúng nằm ngoài namespace của service.

## Swagger UI

Mỗi binary chỉ phục vụ spec của chính nó:

| Binary | Spec | UI |
| --- | --- | --- |
| client | `/openapi/client.yaml` | `/swagger-ui/` |
| admin | `/openapi/admin.yaml` | `/swagger-ui/` |

Spec và Swagger UI (swagger-ui-dist 5.32.0, Apache-2.0, xem `openapi/ui/NOTICE`) được embed vào binary. Chúng đi qua chuỗi middleware (request id, access log, recovery) nhưng không đi qua strict server hay policy, nên không cần xác thực.

Bật/tắt bằng biến môi trường `SWAGGER_UI`: `cmd/*` mặc định `1` cho dev. **Ở production hãy đặt `SWAGGER_UI=0`.** Spec không chứa bí mật, nhưng nó vẽ ra toàn bộ bề mặt tấn công. Khi tắt, mọi đường dẫn trên trả `404 NOT_FOUND`.

## Bẫy đã biết

- **gin:** strict server truyền `*gin.Context` (bị pool, dùng lại) vào handler làm `context.Context`. `database/sql` (gorm) giữ ctx sau khi query trả về, nên sinh data race với request kế tiếp. Adapter truyền `c.Copy()` và bật `ContextWithFallback`. Test: `TestClientHTTP/a_context_kept...` chạy với `-race`.
- **Validate:** không strict server nào kiểm tag `validate:`. `httpx.Validate` chạy như hook trước handler.
- **Content-Type:** echo từ chối body thiếu `Content-Type`, std và gin thì nhận. `middleware.RequireContentType` quyết định chung cho cả ba.
- **Lỗi decode:** lỗi path, query, body mỗi framework báo một kiểu, đều gom về `BAD_REQUEST`.
- **testcontainers:** hai package cùng khởi động reaper thì race, nên test chạy với `TESTCONTAINERS_RYUK_DISABLED=true` (container được dọn bằng `t.Cleanup`).
- **Union mở trong TypeSpec** (`union X { a: "a", string }`) thành `anyOf` và oapi-codegen sinh một struct union cồng kềnh. `ErrorCode` được ghim về `string` bằng `@goType("string")` (decorator nhận cả union, không cần import path cho type builtin).
