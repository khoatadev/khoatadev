# TASKS — GitHub Profile README (`khoatadev`)

> **Trạng thái**: `[ ]` Chưa làm · `[~]` Đang làm · `[x]` Hoàn thành
> **Tài liệu liên quan**: [SPEC.md](./SPEC.md) · [AGENTS.md](./AGENTS.md)

### [x] T01 — Walking Skeleton: Config, CRT ASCII Banner SVG & README Assembly
- **Mô tả lát cắt**: Khởi tạo Go module (`go 1.24`, stdlib-only), file `profile.config.json`, bộ đọc & validate config (`internal/config`), bộ helper CRT SVG + renderer cho `assets/banner.svg` (FIGlet `"khoatadev"` + static MOTD + scanlines), renderer lắp ghép `README.md` (`internal/render`), và CLI `cmd/gen-profile` hỗ trợ cờ `--offline` (ghi file atomic) kèm unit/smoke tests.
- **SPEC refs**: `SPEC §3 Flow 1, §4 Stack & Folder Structure, §4 Data Model & Interfaces, §5 Edge Cases`
- **Depends on**: None
- **Files (~9 files)**: `[Create] go.mod`, `[Create] profile.config.json`, `[Create] internal/config/config.go`, `[Create] internal/config/config_test.go`, `[Create] internal/render/crt.go`, `[Create] internal/render/banner.go`, `[Create] internal/render/readme.go`, `[Create] internal/render/render_test.go`, `[Create] cmd/gen-profile/main.go`
- **Tier**: `Standard (Sonnet / model nhẹ)`
- **Review**: `Auto-Check`
- **Done when / Verify**:
  - **Kiểm thử luồng đầu-cuối (User Demo / E2E Check)**:
    - Chạy `go run ./cmd/gen-profile --offline` -> stdout báo sinh thành công `assets/banner.svg` và `README.md`.
    - Mở `assets/banner.svg` trên trình duyệt -> hiển thị chữ FIGlet `"khoatadev"` xanh phosphor `#33ff33` kèm MOTD amber `#ffb000` trên nền CRT `#0b0f0c` có scanlines, không vỡ bố cục.
    - Sửa thử `motd` trong `profile.config.json`, chạy lại `go run ./cmd/gen-profile --offline` -> `assets/banner.svg` cập nhật đúng nội dung mới (sau đó trả lại mặc định).
  - **Kiểm thử tự động (Automated Checks)**:
    - Targeted test: `go test -race ./internal/config/... ./internal/render/...` pass (bao gồm test validate config, XML escaping `<>&"'`, và parse `assets/banner.svg` hợp lệ bằng `encoding/xml`).
    - Chạy full verify suite (`test -z "$(gofmt -l .)" && go vet ./... && go test -race ./... && go build ./...`) 1 lần cuối task pass không lỗi.

### [x] T02 — Neofetch CRT Card, Live GitHub GraphQL Stats & Mini Language Bar Chart
- **Mô tả lát cắt**: Xây dựng GitHub GraphQL client (`internal/github`) hỗ trợ ưu tiên `PROFILE_TOKEN` -> fallback `GITHUB_TOKEN` -> chế độ `--offline` deterministic fixture; tổng hợp commits, stars, repos, followers, current/longest streak (kể cả khi hôm nay chưa commit) và top languages (đảm bảo tuyệt đối không lộ tên repo private); render `assets/neofetch.svg` (ASCII art bên trái + specs, live stats & mini terminal bar chart `[████████░░]` bên phải); nối vào CLI và cập nhật `README.md`.
- **SPEC refs**: `SPEC §3 Flow 2, §4 Data Model & Interfaces, §5 Edge Cases & Constraints`
- **Depends on**: T01
- **Files (~6 files)**: `[Create] internal/github/client.go`, `[Create] internal/github/client_test.go`, `[Create] internal/render/neofetch.go`, `[Modify] internal/render/readme.go`, `[Modify] internal/render/render_test.go`, `[Modify] cmd/gen-profile/main.go`
- **Tier**: `Complex (Opus / Neon)`
- **Review**: `High-Risk`
- **Done when / Verify**:
  - **Kiểm thử luồng đầu-cuối (User Demo / E2E Check)**:
    - Chạy offline: `go run ./cmd/gen-profile --offline` -> mở `assets/neofetch.svg` xác nhận bố cục 2 cột CRT (ASCII trái + specs, stats, mini bar chart phải) sắc nét, không tràn khung.
    - Chạy online: `GITHUB_TOKEN="$(gh auth token)" go run ./cmd/gen-profile` -> mở `assets/neofetch.svg` xác nhận số liệu thật của `khoatadev` và kiểm tra không có tên repo private nào xuất hiện trong `assets/` hay `README.md`.
    - Chạy online thiếu token (`env -u PROFILE_TOKEN -u GITHUB_TOKEN go run ./cmd/gen-profile`) -> trả exit code khác 0 với thông báo lỗi rõ ràng và không làm hỏng các file SVG hiện có.
  - **Kiểm thử tự động (Automated Checks)**:
    - Targeted test: `go test -race ./internal/github/... ./internal/render/...` pass (mock `httptest.Server` cho GraphQL success, token fallback, lỗi HTTP/GraphQL, streak hôm nay = 0 vẫn nối từ hôm qua, 0 bytes language không chia cho 0, privacy assertion không xuất tên repo private, `neofetch.svg` valid XML).
    - Chạy full verify suite (`test -z "$(gofmt -l .)" && go vet ./... && go test -race ./... && go build ./...`) 1 lần cuối task pass không lỗi.

### [x] T03 — Retro Pixel Contribution Snake & GitHub Actions Daily Automation
- **Mô tả lát cắt**: Hoàn thiện tích hợp `assets/snake.svg` trong `README.md` kèm SVG placeholder CRT hợp lệ trước lần chạy Actions đầu tiên; tạo workflow `.github/workflows/update-profile.yml` chạy hàng ngày (`0 0 * * *` UTC) + `workflow_dispatch` + `push` có path-filter chống vòng lặp (chạy `Platane/snk@v3` với bảng màu CRT phosphor/amber, chạy Go generator với `PROFILE_TOKEN` -> `GITHUB_TOKEN` fallback, chạy full Go test guard, và auto-commit `[skip ci]` chỉ khi có `git diff`); bổ sung test xác nhận `README.md` và toàn bộ SVG assets hợp lệ.
- **SPEC refs**: `SPEC §3 Flow 3, §4 Stack & ADRs, §5 Edge Cases & Constraints, §6 Acceptance Criteria`
- **Depends on**: T02
- **Files (~5 files)**: `[Create] .github/workflows/update-profile.yml`, `[Create] assets/snake.svg`, `[Modify] internal/render/readme.go`, `[Modify] internal/render/render_test.go`, `[Modify] cmd/gen-profile/main.go`
- **Tier**: `Standard (Sonnet / model nhẹ)`
- **Review**: `Checkpoint (cuối MVP)`
- **Done when / Verify**:
  - **Kiểm thử luồng đầu-cuối (User Demo / E2E Check)**:
    - Chạy `go run ./cmd/gen-profile --offline` -> mở preview `README.md` thấy đủ 3 khối theo thứ tự: CRT Banner (`assets/banner.svg`) -> CRT Neofetch Card (`assets/neofetch.svg`) -> Retro Contribution Snake (`assets/snake.svg`), không broken image.
    - Xác nhận cú pháp YAML hợp lệ của `.github/workflows/update-profile.yml` và kiểm tra đủ cấu hình `permissions: contents: write`, `Platane/snk@v3` CRT palette, fallback `PROFILE_TOKEN || GITHUB_TOKEN`, và chống lặp `[skip ci]` + path-filter.
    - *(Sau khi push lên GitHub `khoatadev/khoatadev`)*: Chạy tay `workflow_dispatch` trên tab Actions -> workflow pass xanh, sinh `assets/snake.svg` động từ contribution thật và hiển thị đầy đủ trên `https://github.com/khoatadev`.
  - **Kiểm thử tự động (Automated Checks)**:
    - Targeted test: `go test -race ./internal/render/...` pass (xác nhận `README.md` nhúng đúng 3 assets và `assets/snake.svg` là valid XML SVG).
    - Chạy full verify suite (`test -z "$(gofmt -l .)" && go vet ./... && go test -race ./... && go build ./...`) 1 lần cuối task pass không lỗi.

---

## Ghi chú sai lệch so với SPEC (Deviations Log)
*(Session thực thi ghi lại tại đây nếu có thay đổi đã được user duyệt khác với `SPEC.md` ban đầu — định dạng: `- [Txx] Mô tả ngắn thay đổi & lý do`)*
- [T03] Added `internal/render/snake.go` (placeholder generator, create-if-missing) beyond the listed Files, to keep `readme.go`/`main.go` focused.
