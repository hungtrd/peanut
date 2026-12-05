# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Tổng quan

`peanut` là boilerplate Go (1.27) cho REST API trên PostgreSQL. Hai lựa chọn được chốt lúc tạo project:

- **HTTP framework:** net/http (`std`), `echo` hoặc `gin`.
- **Tầng dữ liệu:** `sqlc` hoặc `gorm`.

Mục tiêu kiến trúc: về sau đổi một trong hai chỉ chạm phần rìa (adapter, store), không chạm domain, handler hay test. Repo hiện giữ **cả ba adapter và cả hai store** để `make matrix` chứng minh điều đó. Một project thật tạo từ boilerplate chỉ giữ một adapter và một store.

API chia **module**, mỗi module là một binary và một listener riêng (theo mẫu idp/admin của iam):

- **`client`** (`cmd/client`, `:8080`): API cho người dùng cuối, xác thực bằng session cookie `sid`.
- **`admin`** (`cmd/admin`, `:8081`): API quản trị, xác thực bằng `Authorization: Bearer $ADMIN_TOKEN`.

Hai module dùng chung domain, store và pool; khác nhau ở spec, handler, policy và cách xác thực.

Module: `github.com/hungtrd/peanut`. Code, comment, log viết tiếng Anh; tài liệu (`README.md`, file này) viết tiếng Việt.

## Lệnh

```sh
cd tsp && npm install && cd ..   # một lần
make generate FW=std             # tsp/<module> -> openapi/<module>.yaml -> gen/api/<module>/<tag> + sqlc
make vet FW=std
make test FW=std                 # go test -race, cần Docker (testcontainers)
make matrix                      # sinh lại gen/api cho std, echo, gin rồi vet + test từng cái; kết thúc ở std
make up
make run-client FW=echo STORE=gorm                  # :8080, MIGRATE=1 tự chạy goose
make run-admin ADMIN_TOKEN=<ít nhất 16 ký tự>         # :8081

# Một test
TESTCONTAINERS_RYUK_DISABLED=true go test -race -run 'TestClientHTTP/login' ./internal/bootstrap/
go test -tags=gin -run TestStack ./internal/bootstrap/     # gen/api phải đang là bản gin
go test -short ./...                                        # bỏ qua mọi test cần Docker (store + TestStack)
```

**`FW` phải khớp với code đang nằm trong `gen/api`.** Mỗi adapter có build tag riêng (`std.go`: không tag, `echo.go`: `echo`, `gin.go`: `gin`) và gọi hàm chỉ tồn tại trong code của generator tương ứng. Build với tag `gin` trong khi `gen/api` là bản std sẽ lỗi compile. Sau khi chạy với `FW` khác std, chạy `./scripts/gen-api.sh std` để trả về mặc định (`make matrix` tự làm việc này).

Khi chạy `go test` trực tiếp, nhớ đặt `TESTCONTAINERS_RYUK_DISABLED=true`. Không có biến này, hai package cùng khởi động reaper của testcontainers sẽ race và fail chập chờn. Container vẫn được dọn qua `t.Cleanup`.

## Sinh mã: không sửa tay `gen/` và `openapi/`

| Nguồn | Lệnh | Sinh ra |
| --- | --- | --- |
| `tsp/<module>/main.tsp` | `make generate-tsp` | `openapi/<module>.yaml` |
| `openapi/<module>.yaml` | `./scripts/gen-api.sh <fw>` | `gen/api/<module>/<tag>/gen.go`: strict server, một package một tag |
| `db/migrations/`, `db/queries/` | `sqlc generate` | `gen/sqlc/` |

Bố cục `tsp/`:

```
tsp/decorators/   @oapiValidate, @goType (chép từ iam; datasafe dùng bản giống hệt)
tsp/models/       model dùng chung mọi module: PublicId, ListResponse, lỗi, User
tsp/<module>/     main.tsp (@service), tspconfig.yaml (output-file), paths/<tag>.tsp
```

- **Validate khai trong TypeSpec bằng `@oapiValidate("...")`.** Không viết validate tay trong handler. Tag tự viết (`rolecode`, `phone`, `date`, `password`) đăng ký trong `pkg/validator`.
- **`ErrorResponse` được ghim về `internal/dto` bằng `@goType`**, để mọi tag và mọi module dùng chung một type.
- **operationId** do TypeSpec đặt là `<Namespace>_<op>` (ví dụ `AdminUsers_setRoles`); oapi-codegen đổi thành tên method Go `AdminUsersSetRoles`. Tên này là khoá của policy, nên namespace của hai module không được trùng nhau.
- **Đổi tên hoặc xoá một file `.sql` thì xoá luôn `gen/sqlc`** rồi sinh lại, vì sqlc không tự dọn file cũ.

## Kiến trúc

```
cmd/{client,admin} -> internal/bootstrap -> internal/transport/http/{server,handler,middleware,policy,httpx}
                              -> internal/store/{sqlcstore,gormstore}
        -> internal/domain/<name>  -> internal/platform/dberr, internal/appctx, pkg/apperr
```

### Đường đi của một request

```
net/http middleware (bọc NGOÀI framework):
  RequestContext -> Logging -> Recovery -> BodyLimit -> RequireContentType
  -> Authenticate (client: cookie) | AuthenticateBearer (admin: token)
-> framework (std mux | echo | gin) -> wrapper sinh ra (bind path/query/body)
-> OpHook: recordOperation -> policy.Hook -> httpx.Validate
-> handler/<module> (StrictServerInterface) -> domain service -> port Store -> sqlcstore | gormstore
```

- **Thứ tự middleware là hợp đồng** (`bootstrap.stack` trong `internal/bootstrap/http.go`, dùng chung cho mọi module). `Logging` đứng ngoài `Recovery`, nên panic vẫn có dòng access log status 500 kèm request id.
- **OpHook** (`httpx.OpHook`) là móc trung lập framework, chạy sau khi decode và trước handler. Nó biết `operationId` và request object đã có type. Mỗi adapter tự bọc OpHook vào kiểu strict middleware của framework mình.
- **Handler không bao giờ tự ghi lỗi.** Nó trả `error`; adapter đưa mọi lỗi (decode, hook, handler) qua `httpx.WriteError`, chỗ duy nhất biến lỗi thành JSON. Lỗi không phải `*apperr.Error` thành 500 trần, không lộ message.
- **Authenticate không bao giờ từ chối.** Nó chỉ gắn principal; route nào cần principal là việc của policy (`policy.Client`, `policy.Admin`, từ chối mặc định).
- **Handler chỉ biết request qua `ctx` và request object.** Request id, client IP, principal nằm trong `internal/appctx`, do middleware gắn vào.

### Store và transaction

- **Domain khai báo port** (`internal/domain/user/ports.go`): `Repos`, `UserRepo`, `Store{Repos(); WithTx(ctx, func(tx Repos) error)}`. Repo trả domain type, không bao giờ trả type của sqlc hay gorm.
- **`sqlcstore.Store[R]` và `gormstore.Store[R]` là generic.** Mỗi domain có một instance, dựng bằng hàm builder (`sqlcstore.UserRepos`, `gormstore.UserRepos`). Nhờ vậy store không phải biết domain.
- **Transaction luôn hiện trong chữ ký hàm:** code trong callback dùng `tx`, không dùng store ngoài. Không giấu tx trong `context`.
- **Store dịch lỗi driver sang `dberr.ErrNotFound` / `dberr.ErrConflict`.** Domain kiểm bằng `errors.Is`, rồi trả `apperr` cho phía HTTP. Write không khớp dòng nào cũng phải trả `ErrNotFound`.
- **gorm mở trên cùng `pgxpool`** (`gormstore.Open`), với `TranslateError: true`. Schema chỉ đến từ goose; không dùng `AutoMigrate`. Struct row của gorm phải khớp migration.

### Ranh giới, ép bằng `tools/archtest` (chạy trong `go test ./...`)

- **echo/gin:** chỉ `internal/transport/http/server` và `gen/api` được import.
- **sqlc và gorm:** `gen/sqlc` chỉ `sqlcstore` được dùng; gorm chỉ `gormstore` được dùng.
- **`internal/domain`:** không import net/http, `gen/`, pgx, gorm, framework, `internal/transport` hay `internal/store`.
- **Các ranh giới khác:**
  - `internal/transport` không chạm DB.
  - `pkg/` không import `internal/`.
  - `storetest` chỉ được dùng trong `_test.go`.

Archtest kiểm với cả ba bộ build tag. Khi nó báo lỗi, đẩy code về đúng tầng; đừng nới luật.

## Thêm endpoint

1. **Khai operation trong `tsp/<module>/paths/<tag>.tsp`**, trong một `namespace` có `@tag`. Id dùng scalar `PublicId` (uuid); lỗi dùng các wrapper trong `tsp/models/error.tsp`.
2. **Chạy `make generate-api FW=<fw hiện tại>`.**
3. **Implement method mới** trên handler của tag (`internal/transport/http/handler/<module>`): gọi một method service, trả response object đã có type, hoặc trả `nil, err`.
4. **Thêm operationId vào map policy của module** (`policy.Client` hoặc `policy.Admin`). `policy_test.go` fail nếu có operation chưa phân loại, và policy từ chối mặc định.
5. **Nếu là tag mới:**
   - Thêm `<module>:<tag>` vào `targets` trong `scripts/gen-api.sh`.
   - Thêm field vào `server.ClientDeps` hoặc `server.AdminDeps`.
   - Thêm khối mount vào `mountClient`/`mountAdmin` của **cả ba** `std.go`, `echo.go`, `gin.go`.
   - Thêm interface vào danh sách module trong `policy_test.go`.
   - Wire handler trong `bootstrap.ClientHandler` hoặc `bootstrap.AdminHandler`.
6. **Thêm ca vào `internal/bootstrap/{client,admin}_http_test.go`**, rồi chạy `make matrix`.

## Thêm module

1. `tsp/<module>/{main.tsp,tspconfig.yaml,paths/}` (copy từ `tsp/admin`, đổi `@service` và `output-file`), thêm vào `MODULES` trong `Makefile` và các `<module>:<tag>` vào `scripts/gen-api.sh`.
2. `handler/<module>`, `policy.<Module>`, `server.<Module>Deps` + `New<Module>` + `mount<Module>` ở cả ba adapter.
3. `bootstrap.<Module>Handler` (chọn middleware xác thực), `App.<Module>Handler`, `cmd/<module>`.

## Thêm custom validator

Viết file trong `pkg/validator` (mẫu: `rolecode.go`), đăng ký trong `init()` của `validator.go`, thêm message trong `fieldErrorMessage`, thêm ca vào `validator_test.go`. Dùng trong TypeSpec: `@oapiValidate("required,dive,rolecode")`. Lỗi trả về là `VALIDATION_ERROR` với `error_details[]{field, tag, param, msg}`; FE dựng thông báo từ `field + tag + param`. Lỗi nghiệp vụ cùng loại (ví dụ role không tồn tại, `assignRoles`) dùng cùng shape với `tag` riêng (`exists`).

## Thêm bảng hoặc query

1. **Migration:** `goose -dir db/migrations create <name> sql`, viết đủ Up và Down. Không sửa migration đã áp.
2. **Query:** đặt trong `db/queries/<tên_bảng>.sql`, rồi `sqlc generate`.
3. **Port:** thêm method vào interface trong domain. Implement ở **cả** `sqlcstore` và `gormstore` (gorm cần struct row khớp schema).
4. **Contract test:** thêm ca vào `internal/store/storetest/contract.go`. Bộ này chạy trên Postgres thật cho cả hai store.

## Bẫy đã gặp (đừng gỡ phần sửa)

- **gin dùng lại `*gin.Context`, và strict server truyền nó vào handler làm `ctx`.** `database/sql` (gorm) giữ ctx sau khi query trả về, nên sinh data race với request kế tiếp. Vì vậy `gin.go` truyền `c.Copy()` và bật `ContextWithFallback = true`. Thiếu cờ này thì handler không đọc được `appctx`. Test bảo vệ: `TestClientHTTP/a_context_kept_after_the_request...` với `-race`.
- **Không strict server nào kiểm tag `validate:`.** Việc này do `httpx.Validate`, chạy như một OpHook.
- **echo từ chối body thiếu `Content-Type`, std và gin thì nhận.** `middleware.RequireContentType` quyết định chung cho cả ba.
- **Lỗi decode path, query, body mỗi framework báo một kiểu.** Tất cả gom về `BAD_REQUEST` qua `httpx.DecodeError`; echo đi qua `fromEcho`.
- **std `ServeMux` có route catch-all `/`** để trả JSON 404. Hệ quả là sai method trả 404 chứ không phải 405, và echo/gin được chỉnh cho giống.
- **`Set-Cookie` khai trong TypeSpec là một header chuỗi**, nên mỗi response chỉ đặt được một cookie.

## Phần đứng thay, cần thay khi làm project thật

- **`internal/bootstrap/session_auth.go`** (`SessionAuth`) thay cho domain định danh: mật khẩu `secret`, session là username ký HMAC.
- **`internal/bootstrap/admin_token.go`** (`AdminToken`) thay cho xác thực admin thật: một token chung từ `ADMIN_TOKEN`, so sánh hash constant-time. `cmd/admin` không có giá trị mặc định và từ chối khởi động nếu token ngắn hơn 16 ký tự.
- **`newUserStore` chọn store theo config `STORE`.** Một project tạo từ boilerplate chỉ giữ một nhánh.
