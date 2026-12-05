import "@typespec/http";
import "@peanut/oapi-decorators";

namespace Peanut;

@example(#{
  id: "0195f3a2-7c4e-7b1a-9d3e-000000000001",
  email: "alice@example.com",
  display_name: "Alice",
  roles: #["viewer"],
  created_at: utcDateTime.fromISO("2026-01-01T08:00:00Z"),
})
// Shown by both modules, so pinned to one Go type: dto.User.
@goType("dto.User", "github.com/hungtrd/peanut/internal/dto", "dto")
model User {
  id: PublicId;
  email: string;
  display_name: string;
  roles: string[];
  created_at: utcDateTime;
}
