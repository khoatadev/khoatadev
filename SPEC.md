# SPEC — GitHub Profile README (`khoatadev`)

## 1. Tổng quan & Mục tiêu (Problem & Goals)
- **Bối cảnh / Vấn đề**: Các giải pháp widget bên thứ 3 (như `github-readme-stats.vercel.app`) thường xuyên lỗi rate-limit/downtime, còn ASCII text dán thẳng vào Markdown dễ vỡ dòng trên mobile. Giao diện terminal xanh phosphor trước đây quá giống template "AI-generated".
- **Mục tiêu cốt lõi**:
  - Xây dựng GitHub Profile README theo phong cách **"spec sheet" công nghiệp**: nền gần đen `#0d0d0d` + trắng ngà ấm `#e8e6e1`, MỘT màu nhấn cam `#ff5f1f`, góc vuông, đường kẻ mảnh, số liệu lớn, không glow/scanlines/ASCII art. Mỗi SVG tự chuyển sang giao diện paper/ink khi người xem dùng GitHub Light mode.
  - Tự động hóa hoàn toàn việc kéo GitHub Stats + vẽ SVG (kể cả activity heatmap) hàng ngày qua GitHub Actions, không phụ thuộc dịch vụ thống kê bên thứ 3.
  - Quản lý nội dung cá nhân (header, specs) tập trung trong 1 file config duy nhất để chỉnh sửa mà không cần đụng code.

## 2. Phạm vi & Giới hạn (Scope & Non-goals)
### In-scope
- **Header** (`assets/header.svg`): tên dạng typography cỡ lớn, thanh nhấn cam 48x4, role, tagline, `<LOCATION> / <YYYY>` và `UPDATED <YYYY-MM-DD>` căn phải.
- **Spec Sheet** (`assets/sheet.svg`): cột specs key/value (`01 SPEC`), lưới 3x2 số liệu lớn (`02 STATS`: COMMITS, STARS, REPOS, FOLLOWERS, STREAK, LONGEST), thanh ngôn ngữ dạng `<rect>` (`03 LANGUAGES`).
- **Activity Heatmap** (`assets/activity.svg`): heatmap 53 tuần x 7 ngày render bằng Go từ contribution calendar đã fetch (không đổi GraphQL query), thang xám + ngày cao điểm màu cam, nhãn tháng/thứ, tổng contribution, chú giải (`04 ACTIVITY`).
- **Go CLI Generator (stdlib-only)**: đọc `profile.config.json`, gọi GitHub GraphQL API (`PROFILE_TOKEN` để gộp đóng góp private, tự fallback `GITHUB_TOKEN`), render SVG và lắp ghép `README.md` căn trái với 3 panel cùng độ rộng.
- **GitHub Actions Daily Automation**: cron hàng ngày + `workflow_dispatch`, chỉ commit khi output đổi, chống vòng lặp commit.

### Non-goals
- Không dùng service stats động bên thứ 3, không dùng Action bên thứ 3 để vẽ contribution graph.
- Không font/ảnh/script ngoài, không animation (CSP của GitHub `camo`).
- Không có 2 bộ asset Light/Dark riêng: mỗi SVG tự thích ứng bằng `prefers-color-scheme`.
- Không Featured Projects, socials, quote ngẫu nhiên, ASCII art.
- Không dùng thư viện Go bên thứ 3.

## 3. Luồng người dùng & Tính năng cốt lõi
1. **Flow 1 (Theme + Header)**: config `header` -> `render.Header` -> `assets/header.svg` -> README nhúng đầu tiên.
2. **Flow 2 (Spec Sheet)**: config `specs` + `GitHubStats` -> `render.Sheet` -> `assets/sheet.svg` -> README nhúng thứ hai.
3. **Flow 3 (Activity Heatmap)**: GraphQL calendar -> `GitHubStats.Days` -> `render.Activity` -> `assets/activity.svg` -> README nhúng thứ ba; workflow chạy test guard + generator + auto-commit `[skip ci]`.

### Chi tiết tính năng
- **Theme**: token palette dùng CSS class (`bg`, `rule`, `fg`, `mute`, `acc`, heatmap `l0`..`l4`); giá trị dark là mặc định và cũng là presentation attribute fallback, giá trị light nằm trong `@media (prefers-color-scheme: light)`.

  | token | dark | light |
  |---|---|---|
  | `bg` | `#0d0d0d` | `#f2f0eb` |
  | `rule` | `#2a2a2a` | `#d4d1ca` |
  | `fg` | `#e8e6e1` | `#111111` |
  | `mute` | `#6b6b6b` | `#75716a` |
  | `acc` | `#ff5f1f` | `#ff5f1f` |

  Heatmap ramp L0..L4 dark: `#1a1a1a #3a3a3a #6b6b6b #a8a6a1 #e8e6e1`; light: `#e4e1da #c4c0b8 #8f8b84 #55524d #111111`. Màu nhấn không dùng cho chữ nhỏ.
- **Frame & Type**: panel cố định `840px`, góc vuông, viền 1px `rule`, padding 32; font stack mono (`'JetBrains Mono', 'Fira Code', 'SFMono-Regular', Consolas, monospace`), thang cỡ chữ display 44 / numeral 28 / body 14 / label 11.
- **Privacy-Safe GitHub Stats Aggregator**: chỉ xuất số liệu tổng hợp; `GitHubStats.Days` chỉ chứa ngày + số đóng góp, không có dữ liệu cấp repo; tuyệt đối không ghi tên/URL repo private vào SVG hay log.
- **Heatmap**: cột = tuần (bắt đầu Chủ nhật, như GitHub), hàng = thứ trong tuần, cell 11 gap 3; mức L0 cho ngày 0, L1..L4 theo tứ phân vị của các ngày khác 0; ngày cao nhất (ngày gần nhất nếu hòa) tô `acc`; dữ liệu rỗng hoặc toàn 0 -> toàn L0, không có dòng PEAK, tổng `0`.

## 4. Tech Stack & Architecture (Concise English Contracts)
### Stack & Dependencies
- **Runtime / Language**: Go (`go 1.24` in `go.mod`), standard library only. Zero external Go modules.
- **CI / Automation**: GitHub Actions (`actions/checkout@v4`, `actions/setup-go@v5`).
- **Tooling**: `gofmt`, `go vet ./...`, `go test -race ./...`, `go build ./...`.

### Folder Structure
```text
khoatadev/
├── cmd/gen-profile/main.go      # CLI entrypoint (flags, wiring, exit codes)
├── internal/
│   ├── config/                  # Load & validate profile.config.json
│   ├── github/                  # GraphQL client, token fallback, stats/streak/language/Days aggregation
│   └── render/
│       ├── theme.go             # Palette tokens, light-mode <style>, panel frame, text/bar/XML/atomic-write helpers
│       ├── header.go            # assets/header.svg
│       ├── sheet.go             # assets/sheet.svg
│       ├── activity.go          # assets/activity.svg (heatmap)
│       ├── readme.go            # README.md assembly
│       └── render_test.go
├── assets/                      # Generated header.svg, sheet.svg, activity.svg
├── .github/workflows/update-profile.yml
├── profile.config.json
├── README.md                    # Generated
└── go.mod
```

### Key Architectural Decisions (ADRs)
- **ADR-1 (Go stdlib-only generator)**: strict static typing, zero dependency drift, single-binary build in CI.
- **ADR-2 (Self-contained SVG panels over raw Markdown)**: SVGs keep alignment, palette and typography everywhere, including GitHub mobile and Light mode.
- **ADR-3 (Dual-token fallback `PROFILE_TOKEN` -> `GITHUB_TOKEN`)**: zero-config public stats, optional upgrade to private contributions.
- **ADR-4 (`go 1.24` directive)**: keeps `actions/setup-go` resolving a stable toolchain.
- **ADR-5 (Custom Go heatmap over a third-party contribution-graph Action)**: reuses the calendar data already fetched (no query change), removes a third-party Action, matches the palette exactly, static output. Trade-off: no animation (intended).
- **ADR-6 (In-SVG `prefers-color-scheme`)**: one file per panel; elements also carry dark presentation attributes so renderers that ignore `<style>` still show the dark version.
- **ADR-7 (Geometric `<rect>` bars)**: crisper and font-independent compared to block characters.

### Data Model / Schema
- `ProfileConfig` (`profile.config.json`):
  - `username: string` (default `"khoatadev"`)
  - `header: { name: string (default upper(username)), role: string, location: string, tagline: string }`
  - `specs: []{ key: string (non-empty), value: string }` (max 8)
  - `stats: { topLanguagesLimit: int (1..8, default 5), excludeLanguages: []string }`
- `GitHubStats` (runtime struct):
  - `TotalCommits`, `TotalStars`, `TotalRepos`, `Followers`, `CurrentStreak`, `LongestStreak`, `ActiveDays: int`
  - `TopLanguages: []{ Name, Bytes, Percent }`
  - `Days: []{ Date (UTC midnight), Count }` ordered oldest to newest
  - `IncludesPrivate: bool`, `FetchedAt: time.Time`
- `OfflineFixture` returns 371 deterministic days ending `FetchedAt` (formula-based, no randomness, zero days and one clear peak).

### Interfaces / API / CLI Contracts
- `render.Header(cfg, stats)`, `render.Sheet(cfg, stats)`, `render.Activity(stats)` return SVG strings; `WriteHeader`, `WriteSheet`, `WriteActivity` write them atomically.
- `render.README(cfg)`: left-aligned, embeds `assets/header.svg`, `assets/sheet.svg`, `assets/activity.svg` in that order.
- **CLI (`gen-profile`)**: `go run ./cmd/gen-profile [--config profile.config.json] [--out-dir .] [--offline]`; env `PROFILE_TOKEN` (priority), `GITHUB_TOKEN` (fallback), `GITHUB_USERNAME` (override). Writes the three SVGs and `README.md`, printing one `generated <path>` line each (never tokens or private repo names). Exit `0` on success, non-zero with a clear stderr message on invalid config, missing token (online) or API/write failure.
- **GitHub GraphQL Query (`POST https://api.github.com/graphql`)**: `contributionsCollection` (contribution calendar + commit totals), `repositories` (first 100 owned non-fork repos: `stargazerCount`, `languages`), `followers.totalCount`; 15s timeout; errors never clobber existing assets.

## 5. Edge Cases & Ràng buộc
- XML special chars (`<`, `>`, `&`, `"`, `'`) in config text must be escaped so every SVG stays valid XML.
- Long name/role/tagline/spec values are truncated with `...` (rune-based) to fit the 840px panel.
- No token locally: `--offline` uses the deterministic fixture; online mode without any token prints a clear error.
- GitHub API errors, rate limits, timeouts or a malformed calendar date return a non-zero exit without touching existing generated files.
- Current streak is correct when today has no contribution yet; language percentages never divide by zero.
- Heatmap: partial first week, 365 vs 371 days and leap years are laid out by date into at most 53 columns; empty or all-zero data renders cleanly.
- CI loop protection: bot commits carry `[skip ci]` and the workflow triggers only on `cron`, `workflow_dispatch`, or pushes to `cmd/**`, `internal/**`, `profile.config.json`, `.github/workflows/**` (not `assets/**` or `README.md`).
- GitHub SVG CSP: no `<script>`, external fonts, stylesheets or images; everything static and self-contained.
- Privacy: never log tokens, never commit secrets, never emit private repo names or URLs.
- Performance: generator finishes in under 3s online and under 200ms offline.

## 6. Tiêu chí hoàn thành tổng thể (Acceptance Criteria)
- [ ] `go run ./cmd/gen-profile --offline` sinh `assets/header.svg`, `assets/sheet.svg`, `assets/activity.svg` (XML hợp lệ, rộng 840, có khối `prefers-color-scheme: light`) và `README.md` nhúng đúng 3 asset theo thứ tự.
- [ ] Chế độ online kéo được stats thật (commits, stars, repos, followers, streak, languages, calendar) mà không lộ tên repo private.
- [ ] Sửa `header.tagline` hoặc `specs` trong `profile.config.json` rồi chạy lại generator thì SVG cập nhật.
- [ ] Heatmap hiển thị 53 tuần đúng vị trí thứ, mức tứ phân vị, ngày cao điểm màu cam, tổng và chú giải; dữ liệu rỗng vẫn render sạch.
- [ ] Workflow `.github/workflows/update-profile.yml` hợp lệ, có test guard + generator + idempotent auto-commit `[skip ci]`, không còn bước Action bên thứ 3 vẽ contribution graph.
- [ ] Toàn bộ kiểm tra (`gofmt`, `go vet ./...`, `go test -race ./...`, `go build ./...`) pass.
