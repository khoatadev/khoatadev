# SPEC — GitHub Profile README (`khoatadev`)

## 1. Tổng quan & Mục tiêu (Problem & Goals)
- **Bối cảnh / Vấn đề**: Các giải pháp widget bên thứ 3 (như `github-readme-stats.vercel.app`) thường xuyên lỗi rate-limit/downtime, còn ASCII text dán thẳng vào Markdown dễ vỡ dòng trên mobile.
- **Mục tiêu cốt lõi**:
  - Xây dựng GitHub Profile README theo phong cách **cosmic dot-matrix**: nền không gian gần đen `#020306` + lưới chấm thưa, quả địa cầu wireframe với vòng quỹ đạo và vệ tinh phía sau các thẻ bento bo góc trong mờ, số liệu LED ma trận chấm 5×7, biểu đồ chấm, nhấn xanh băng (`acc`) cho trạng thái live/today/ngôn ngữ top và cam ember (`ember`) cho trạng thái khẩn cấp/ngày cao điểm. Mỗi SVG tự chuyển sang giao diện sáng khi người xem dùng OS Light mode.
  - Chuyển động nhẹ chỉ bằng CSS `@keyframes` (chấm sáng tuần tự, chấm live nhấp nháy, vòng quỹ đạo trôi), tự tắt dưới `prefers-reduced-motion`; khung hình tĩnh vẫn hoàn chỉnh khi không chạy animation.
  - Tự động hóa hoàn toàn việc kéo GitHub Stats + vẽ SVG (kể cả dot activity heatmap) hàng ngày qua GitHub Actions, không phụ thuộc dịch vụ thống kê bên thứ 3.
  - Quản lý nội dung cá nhân (header, specs) tập trung trong 1 file config duy nhất để chỉnh sửa mà không cần đụng code.

## 2. Phạm vi & Giới hạn (Scope & Non-goals)
### In-scope
- **Dashboard** (`assets/dashboard.svg`): khung bo góc 840px + lưới chấm + quả địa cầu wireframe/halo/2 vòng quỹ đạo/2 vệ tinh phía sau + header row (tên, subtitle, LED `DD.MM`, nhãn `UPDATED`) + Row A (hero `COMMITS` LED + live line 3 trạng thái + chuỗi 30 ngày; `WEEK` LED + ma trận 13×4; `THIS WEEK` cột chấm theo tuần bắt đầu Thứ 2) + Row B (4 thẻ nhỏ LED: `STARS`, `REPOS`, `FOLLOWERS`, `LONGEST`) + Row C (`SPECS` key/value, `LANGUAGES` 26 chấm/dòng, chiều cao co giãn theo số dòng).
- **Activity Heatmap** (`assets/activity.svg`): heatmap chấm 53 tuần × 7 ngày render bằng Go từ contribution calendar đã fetch (không đổi GraphQL query), trên cùng khung cosmic, ngày cao điểm `ember` phát sáng, ngày hôm nay `acc` nhấp nháy (hoặc vòng rỗng khi count = 0), nhãn tháng/thứ, tổng contribution, footer `PEAK` và chú giải `LESS`/`MORE`.
- **Go CLI Generator (stdlib-only)**: đọc `profile.config.json`, gọi GitHub GraphQL API (`PROFILE_TOKEN` để gộp đóng góp private, tự fallback `GITHUB_TOKEN`), render 2 SVG và lắp ghép `README.md` căn trái (`dashboard.svg` rồi `activity.svg`).
- **GitHub Actions Daily Automation**: cron hàng ngày + `workflow_dispatch`, chạy test guard + generator, chỉ commit khi output đổi, chống vòng lặp commit.

### Non-goals
- Không dùng service stats động bên thứ 3, không dùng Action bên thứ 3 để vẽ contribution graph.
- Không font/ảnh/script ngoài, không embedded font, không `<foreignObject>`, không JS, không SMIL (`<animate*>`).
- Không có 2 bộ asset Light/Dark riêng: mỗi SVG tự thích ứng bằng `prefers-color-scheme`.
- Không Featured Projects, socials, quote ngẫu nhiên, ASCII art.
- Không dùng thư viện Go bên thứ 3.

## 3. Luồng người dùng & Tính năng cốt lõi
1. **Flow 1 (Dashboard)**: `profile.config.json` + `GitHubStats` -> `render.Dashboard` (kèm `globe`) -> `assets/dashboard.svg` -> README nhúng đầu tiên.
2. **Flow 2 (Activity Heatmap)**: GraphQL calendar -> `GitHubStats.Days` -> `render.Activity` -> `assets/activity.svg` -> README nhúng thứ hai; workflow chạy test guard + generator + auto-commit `[skip ci]`.

### Chi tiết tính năng
- **Tokens (với alpha)**: phần tử mang giá trị dark làm presentation attribute fallback + class CSS để `<style>` ghi đè trong `@media (prefers-color-scheme: light)`.

  | token | dark | light | dùng cho |
  |---|---|---|---|
  | `bg` | `#020306` 1 | `#eef1f6` 1 | nền canvas |
  | `panel` | `#0e121c` .42 | `#ffffff` .40 | nền thẻ bento |
  | `line` | `#c8dcff` .09 | `#0a1e46` .10 | viền khung/thẻ |
  | `fg` | `#eef3fb` 1 | `#0a0f1a` 1 | chữ chính, chấm sáng |
  | `mute` | `#8b94a8` 1 | `#5d6678` 1 | nhãn, meta |
  | `dim` | `#c8dcff` .14 | `#0a1e46` .13 | chấm chưa sáng |
  | `acc` | `#8ec5ff` 1 | `#1f63d1` 1 | băng: live/today/current/ngôn ngữ top |
  | `ember` | `#ff7a45` 1 | `#c9461a` 1 | khẩn cấp: streak at risk, heatmap peak |
  | `grid` | `#d7e4ff` .16 | `#1e283c` .20 | lưới chấm nền |
  | `gf` | `#8ec5ff` .30 | `#1f63d1` .30 | nét trước địa cầu + viền |
  | `gb` | `#8ec5ff` .09 | `#1f63d1` .10 | nét sau địa cầu |
  | `orb` | `#8ec5ff` .50 | `#1f63d1` .45 | vòng quỹ đạo |
  | `l1..l4` | `#eef3fb` .28/.50/.75/1 | `#0a0f1a` .25/.45/.70/1 | các mức heatmap |

- **Frame & Type**: panel cố định `840px`, góc bo `rx="24"` (clipPath `frame`), nền + pattern lưới chấm `24×24`, viền 1px `line` inset `0.5` (`rx="23.5"`), padding ngoài `24`; thẻ bo `rx="20"`, viền inset `rx="19.5"`, padding trong `20`. Font stack hệ thống không tải ngoài: mono (`'Space Mono', 'JetBrains Mono', 'SFMono-Regular', Consolas, monospace`) cho nhãn/số/meta và sans (`'Be Vietnam Pro', 'Inter', system-ui, -apple-system, 'Segoe UI', sans-serif`) cho spec values/tên ngôn ngữ/câu ghi chú.
- **LED Glyphs & Motion CSS**: chữ số LED vẽ bằng `<circle>` từ bảng 5×7 trong Go (`0-9 K M / - . : space`); số vượt sức chứa (hero 6, thẻ nhỏ 5) tự rút gọn `K`/`M`. Hiệu ứng CSS `@keyframes blink`, `lit` (`backwards` fill + `animation-delay`), `flow` (vòng quỹ đạo); hero LED dùng lớp `.halo` (glow chỉ ở dark mode, tắt ở light mode); mọi animation tắt trong `@media (prefers-reduced-motion: reduce)`.
- **Globe & Orbits**: phép chiếu trực giao nghiêng 22° tâm cố định `(430, 318)` bán kính `205`, 8 kinh tuyến + 5 vĩ tuyến tách nét trước (`gf`)/sau (`gb`), halo gradient (`#halo`), 2 vòng quỹ đạo nét đứt có class `flow` và 2 vệ tinh `acc` nhấp nháy phát sáng, vẽ trước mọi thẻ bento trong vùng clip.
- **Privacy-Safe GitHub Stats Aggregator**: chỉ xuất số liệu tổng hợp; `GitHubStats.Days` chỉ chứa ngày + số đóng góp, không có dữ liệu cấp repo; tuyệt đối không ghi tên/URL repo private vào SVG hay log.
- **Heatmap**: khung cosmic cao `256px`, 1 thẻ `792×208`; cột = tuần (Chủ nhật đầu, tối đa 53), hàng = thứ, pitch `13.2`, chấm bán kính `4.6`; nhãn tháng bỏ qua `col >= 51`; mức L0 (`dim`) cho ngày 0, L1..L4 theo tứ phân vị của các ngày khác 0; ngày cao nhất (ngày gần nhất nếu hòa) tô `ember` + glow (ưu tiên hơn today); ngày hôm nay tô `acc` blink + glow khi count > 0, hoặc vòng `acc-s` bán kính `4` khi count = 0; dữ liệu rỗng toàn `dim`, không `PEAK`, tổng `0`.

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
│       ├── cosmic.go            # Alpha tokens, light/motion <style>, frame, card, text, LED glyphs, dot helpers
│       ├── dashboard.go         # assets/dashboard.svg (header row + bento cards)
│       ├── globe.go             # Orthographic wireframe globe, halo, orbit rings, satellites
│       ├── activity.go          # assets/activity.svg (dot heatmap)
│       ├── theme.go             # Generic helpers (escapeXML, truncate, writeFileAtomic, formatInt)
│       ├── readme.go            # README.md assembly
│       └── *_test.go            # Unit, XML, layout, globe, privacy and asset tests
├── assets/                      # Generated dashboard.svg, activity.svg
├── .github/workflows/update-profile.yml
├── profile.config.json
├── README.md                    # Generated
└── go.mod
```

### Key Architectural Decisions (ADRs)
- **ADR-1 (Go stdlib-only generator)**: strict static typing, zero dependency drift, single-binary build in CI.
- **ADR-2 (2 self-contained SVG panels)**: `dashboard.svg` + `activity.svg` keep alignment, palette and mobile readability without splitting the globe/grid across panels.
- **ADR-3 (Dual-token fallback `PROFILE_TOKEN` -> `GITHUB_TOKEN`)**: zero-config public stats, optional upgrade to private contributions.
- **ADR-4 (`go 1.24` directive)**: keeps `actions/setup-go` resolving a stable toolchain.
- **ADR-5 (5×7 LED circles in Go)**: avoids external font blocking (`camo`) and non-stdlib font subsetting.
- **ADR-6 (CSS-only `@keyframes` motion)**: works in `<img>` SVGs, disabled under `prefers-reduced-motion`, static frame stays complete via `backwards` fill.
- **ADR-7 (Alpha tokens + in-SVG `prefers-color-scheme`)**: one file per panel with dark presentation-attribute fallback and automatic light-mode override.
- **ADR-8 (Build-time globe projection)**: deterministic, testable orthographic projection sampled into front/back `<path>` elements.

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
- `render.Dashboard(cfg, stats)` and `render.Activity(stats)` return SVG strings (`stats` may be nil); `WriteDashboard` and `WriteActivity` write them atomically.
- `render.README(cfg)`: left-aligned, embeds `assets/dashboard.svg` then `assets/activity.svg`.
- **CLI (`gen-profile`)**: `go run ./cmd/gen-profile [--config profile.config.json] [--out-dir .] [--offline]`; env `PROFILE_TOKEN` (priority), `GITHUB_TOKEN` (fallback), `GITHUB_USERNAME` (override). Writes the two SVGs and `README.md`, printing one `generated <path>` line each (never tokens or private repo names). Exit `0` on success, non-zero with a clear stderr message on invalid config, missing token (online) or API/write failure.
- **GitHub GraphQL Query (`POST https://api.github.com/graphql`)**: `contributionsCollection` (contribution calendar + commit totals), `repositories` (first 100 owned non-fork repos: `stargazerCount`, `languages`), `followers.totalCount`; 15s timeout; errors never clobber existing assets.

## 5. Edge Cases & Ràng buộc
- XML special chars (`<`, `>`, `&`, `"`, `'`) in config text must be escaped so every SVG stays valid XML.
- Nil stats / zero `FetchedAt` render `--.--` date, `--` week and dim dots without errors.
- Huge LED numbers truncate compactly (`K`/`M`) within capacity (hero 6 chars, small cards 5 chars).
- Long name/role/tagline/spec values/language names are truncated with `...` (rune-based) to fit cards.
- 0 specs/languages show placeholders; up to 8 specs grow Row C and dashboard height cleanly.
- No token locally: `--offline` uses the deterministic fixture; online mode without any token prints a clear error.
- GitHub API errors, rate limits, timeouts or malformed calendar dates return non-zero without touching existing assets.
- Current streak handles today = 0 (`AT RISK TODAY` in `ember` when streak > 0; `NO ACTIVE STREAK` in `dim` when streak = 0); language percentages never divide by zero.
- Heatmap: partial first week, 365 vs 371 days and leap years lay out into at most 53 columns; peak wins over today; empty data renders all `dim` with no `PEAK` and no today marker.
- CI loop protection: bot commits carry `[skip ci]` and the workflow triggers only on `cron`, `workflow_dispatch`, or pushes to `cmd/**`, `internal/**`, `profile.config.json`, `.github/workflows/**` (not `assets/**` or `README.md`).
- GitHub SVG CSP: no `<script>`, external fonts, stylesheets, images, `<foreignObject>`, or SMIL; self-contained.
- Privacy: never log tokens, never commit secrets, never emit private repo names or URLs.
- Performance & size: generator finishes in under 3s online / 200ms offline; dashboard < 120 KB, activity < 80 KB.

## 6. Tiêu chí hoàn thành tổng thể (Acceptance Criteria)
- [x] `go run ./cmd/gen-profile --offline` sinh `assets/dashboard.svg`, `assets/activity.svg` (XML hợp lệ, rộng 840, có `prefers-color-scheme: light` và `prefers-reduced-motion: reduce`) và `README.md` nhúng đúng 2 asset theo thứ tự.
- [ ] Chế độ online kéo được stats thật (commits, stars, repos, followers, streak, languages, calendar) mà không lộ tên/URL repo private.
- [ ] Sửa `header.tagline` hoặc `specs` trong `profile.config.json` rồi chạy lại generator thì SVG cập nhật.
- [x] Dashboard hiển thị header row, hero/week/this-week, 4 thẻ nhỏ LED, specs/languages và globe/orbits phía sau thẻ bento.
- [x] Heatmap hiển thị 53 tuần dạng chấm đúng vị trí thứ, mức tứ phân vị, ngày cao điểm `ember`, ngày hôm nay `acc`, tổng và chú giải; dữ liệu rỗng vẫn render sạch.
- [x] Workflow `.github/workflows/update-profile.yml` hợp lệ, có test guard + generator + idempotent auto-commit `[skip ci]`, cập nhật tên bước sinh `dashboard`, `activity` và `README`.
- [ ] Toàn bộ kiểm tra (`gofmt`, `go vet ./...`, `go test -race ./...`, `go build ./...`) pass.
