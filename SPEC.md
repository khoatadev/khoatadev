# SPEC — GitHub Profile README (`khoatadev`)

## 1. Tổng quan & Mục tiêu (Problem & Goals)
- **Bối cảnh / Vấn đề**: Tài khoản GitHub `khoatadev` hiện chưa có repo profile `khoatadev/khoatadev`. Các giải pháp widget bên thứ 3 (như `github-readme-stats.vercel.app`) thường xuyên lỗi rate-limit/downtime, còn ASCII text dán thẳng vào Markdown dễ bị vỡ dòng trên mobile và thiếu bảng màu terminal đồng nhất.
- **Mục tiêu cốt lõi**:
  - Xây dựng GitHub Profile README đậm chất **Classic Hacker CRT** (nền đen `#0b0f0c`, xanh phosphor `#33ff33`, điểm nhấn amber `#ffb000`, hiệu ứng scanlines nhẹ) bằng tiếng Anh, hiển thị sắc nét trên cả desktop lẫn mobile (và vẫn nổi bật khi người xem dùng GitHub Light mode).
  - Tự động hóa hoàn toàn việc kéo GitHub Stats + vẽ SVG + cập nhật Retro Pixel Contribution Snake hàng ngày qua GitHub Actions, không phụ thuộc dịch vụ thống kê bên thứ 3.
  - Quản lý nội dung cá nhân (specs, MOTD/Quote, ASCII art) tập trung trong 1 file config duy nhất để dễ dàng chỉnh sửa mà không cần đụng code.

## 2. Phạm vi & Giới hạn (Scope & Non-goals)
### In-scope (MVP)
- **ASCII FIGlet Banner & Static MOTD/Quote** (`assets/banner.svg`): Chữ lớn `"khoatadev"` kiểu FIGlet kèm câu quote/MOTD tĩnh cấu hình được trong `profile.config.json`, render trên nền CRT.
- **Neofetch / Fastfetch CRT Card** (`assets/neofetch.svg`): Khung terminal CRT gồm ASCII art bên trái + thông tin cá nhân/môi trường (`OS`, `Shell`, `Editor`, `Location`, `Bio`, `Stack`, ...) + **Live GitHub Stats** (Total Commits, Stars, Repos, Followers, Streak) + **Mini Terminal Bar Chart** cho Top Languages bên phải.
- **Retro Pixel Contribution Snake** (`assets/snake.svg`): Rắn pixel ăn ô contribution tự động sinh qua GitHub Actions (`Platane/snk`) tùy biến bảng màu CRT phosphor green & amber.
- **Go CLI Generator (stdlib-only)**: Đọc `profile.config.json`, gọi GitHub GraphQL API (hỗ trợ `PROFILE_TOKEN` để gộp đóng góp private và tự fallback sang `GITHUB_TOKEN` zero-config cho public), render SVG và lắp ghép `README.md`.
- **GitHub Actions Daily Automation**: Workflow chạy tự động hàng ngày (cron), hỗ trợ chạy tay (`workflow_dispatch`), chỉ commit khi file output thực sự thay đổi và chống vòng lặp commit vô hạn.

### Non-goals (Ngoài phạm vi)
- Không dùng các service stats động bên thứ 3 (`github-readme-stats`, `readme-typing-svg`, v.v.).
- Không làm mục Featured Projects showcase, Codeforces rating stats, hay footer Contact/Man-page riêng.
- Không làm 2 bản theme Light/Dark riêng biệt (chỉ 1 phong cách Classic Hacker CRT Dark-first).
- Không làm cơ chế xoay vòng quote ngẫu nhiên mỗi ngày (MOTD/Quote tĩnh chỉnh qua config).
- Không dùng thư viện Go bên thứ 3 (thuần Go standard library).

## 3. Luồng người dùng & Tính năng cốt lõi (User Flows & Core Features)
### Luồng dọc theo thứ tự ưu tiên (Prioritized Vertical Flows)
1. **Flow 1 (Walking Skeleton — Config, CRT ASCII Banner & README Assembly)**: Đọc `profile.config.json` -> render `assets/banner.svg` (FIGlet `"khoatadev"` + static MOTD trong khung CRT có scanlines) -> sinh `README.md` nhúng banner và các placeholder chuẩn -> chạy offline qua `go run ./cmd/gen-profile --offline` và mở kiểm tra trực quan SVG/Markdown.
2. **Flow 2 (Neofetch CRT Card, Live GitHub GraphQL Stats & Mini Language Bar Chart)**: Gọi GitHub GraphQL API bằng `PROFILE_TOKEN` (hoặc fallback `GITHUB_TOKEN`, hoặc fixture khi `--offline`) -> tổng hợp commits, stars, repos, followers, current/longest streak, top languages (tuyệt đối không lộ tên repo private) -> render đầy đủ `assets/neofetch.svg` (ASCII art bên trái + specs, live stats & mini terminal bar chart `[████████░░] 42.1%` bên phải) -> cập nhật `README.md`.
3. **Flow 3 (Retro Pixel Contribution Snake & GitHub Actions Automation)**: Cấu hình `.github/workflows/update-profile.yml` chạy `Platane/snk` với bảng màu CRT (sinh `assets/snake.svg`) + chạy Go generator + auto-commit có điều kiện (chỉ commit khi `git diff` thay đổi, gắn `[skip ci]`) -> nhúng `assets/snake.svg` vào `README.md` kèm ảnh fallback cục bộ hợp lệ trước lần chạy Actions đầu tiên.

### Chi tiết tính năng
- **Config-driven Content (Flow 1 & 2)**: File `profile.config.json` lưu `username`, `banner` (FIGlet lines + static `motd`), `neofetch` (ASCII art lines + key-value profile fields như `os`, `shell`, `editor`, `location`, `role`, `stack`), và `stats` (số lượng top languages tối đa, danh sách ngôn ngữ loại trừ nếu muốn).
- **CRT SVG Rendering Engine (Flow 1 & 2)**: Sinh SVG tự chứa (self-contained, không tải font ngoài để tương thích chặt với CSP của GitHub `camo`), dùng stack font monospace chuẩn (`'JetBrains Mono', 'Fira Code', 'SFMono-Regular', Consolas, monospace`), nền `#0b0f0c`, viền `#1f9d55`, chữ chính `#33ff33`, nhấn `#ffb000`, kèm `<pattern>` scanlines nhẹ và escape XML an toàn.
- **Privacy-Safe GitHub Stats Aggregator (Flow 2)**: Dùng GitHub GraphQL API (`viewer` hoặc `user(login: ...)`). Khi có `PROFILE_TOKEN`, gộp đóng góp và byte ngôn ngữ của cả repo private nhưng chỉ xuất số liệu tổng hợp (tuyệt đối không ghi tên/URL repo private vào SVG hay log). Khi chỉ có `GITHUB_TOKEN`, tự động chỉ lấy dữ liệu public mà không báo lỗi.
- **Retro Pixel Snake & Daily Sync (Flow 3)**: Workflow chạy `cron: "0 0 * * *"` (00:00 UTC mỗi ngày) + `workflow_dispatch`. `Platane/snk@v3` xuất `assets/snake.svg` với `color_snake=#ffb000` và `color_dots=#0f1912,#0e4429,#006d32,#26a641,#33ff33`.

## 4. Tech Stack & Architecture (Concise English Contracts)
### Stack & Dependencies
- **Runtime / Language**: Go (`go 1.24` in `go.mod` for broad GitHub Actions `setup-go` compatibility; runs on local Go 1.27+).
- **Framework / Libraries**: Go standard library only (`net/http`, `encoding/json`, `text/template` with explicit XML escaping or `html/template`, `flag`, `os`, `time`, `testing`). Zero external Go modules.
- **CI / Automation**: GitHub Actions (`actions/checkout@v4`, `actions/setup-go@v5`, `Platane/snk@v3`).
- **Tooling (Test / Lint / Build)**: `gofmt`, `go vet ./...`, `go test -race ./...`, `go build ./...`.

### Folder Structure
```text
khoatadev/
├── cmd/
│   └── gen-profile/
│       └── main.go              # CLI entrypoint (flags, wiring, exit codes)
├── internal/
│   ├── config/
│   │   ├── config.go            # Load & validate profile.config.json
│   │   └── config_test.go
│   ├── github/
│   │   ├── client.go            # GraphQL client, token fallback, stats/streak/language aggregation
│   │   └── client_test.go       # Unit tests with httptest mock GraphQL payloads
│   ├── render/
│   │   ├── crt.go               # Shared CRT palette, XML escaping, bar chart & layout helpers
│   │   ├── banner.go            # Render assets/banner.svg (FIGlet + static MOTD)
│   │   ├── neofetch.go          # Render assets/neofetch.svg (ASCII + specs + stats + lang bars)
│   │   ├── readme.go            # Render README.md from deterministic template
│   │   └── render_test.go       # SVG XML well-formedness & golden/content assertions
├── assets/
│   ├── banner.svg               # Generated CRT FIGlet banner + MOTD
│   ├── neofetch.svg             # Generated CRT Neofetch card + live stats + bar chart
│   └── snake.svg                # Generated by Platane/snk in GitHub Actions (placeholder initially)
├── .github/
│   └── workflows/
│       └── update-profile.yml   # Daily cron + workflow_dispatch + snake + Go gen + idempotent commit
├── profile.config.json          # User-editable profile metadata, ASCII art, static MOTD
├── README.md                    # Generated GitHub profile README
├── go.mod
├── SPEC.md
├── AGENTS.md
└── TASKS.md
```

### Key Architectural Decisions (ADRs)
- **ADR-1 (Go stdlib-only generator)**: Chose Go standard library over Python/Node with third-party packages because it gives strict static typing, zero dependency drift, instant single-binary compilation in CI, and matches the repo owner's systems/CLI stack.
- **ADR-2 (Self-contained CRT SVGs over raw Markdown ASCII)**: Chose generated SVGs over raw Markdown code blocks because GitHub wraps wide ASCII on mobile screens and strips custom colors/CSS from Markdown; self-contained SVGs preserve crisp monospace alignment, CRT scanlines, and phosphor/amber colors everywhere (including GitHub Light mode).
- **ADR-3 (Dual-token fallback `PROFILE_TOKEN` -> `GITHUB_TOKEN`)**: Chose optional PAT override over mandatory PAT so the workflow runs zero-config out of the box with public stats, while seamlessly upgrading to include private contributions if the owner adds `PROFILE_TOKEN` to repository secrets.
- **ADR-4 (`go 1.24` directive in `go.mod`)**: Chose `go 1.24` instead of bleeding-edge local toolchain version (`1.27`) so `actions/setup-go` on `ubuntu-latest` always resolves a supported stable toolchain cleanly.
- **ADR-5 (`Platane/snk@v3` for contribution snake + custom Go SVG for Neofetch/Banner)**: Chose `Platane/snk` for the animated contribution snake (battle-tested SVG animation with custom CRT color query options) while keeping banner/neofetch/language bars 100% custom Go-generated for total visual control.

### Data Model / Schema
- `ProfileConfig` (`profile.config.json`):
  - `username: string` (required, default `"khoatadev"`)
  - `banner: { asciiLines: []string (non-empty), motd: string, prompt: string }`
  - `neofetch: { title: string, asciiLines: []string (non-empty), fields: []{ key: string, value: string } }`
  - `stats: { topLanguagesLimit: int (default 5, 1..8), excludeLanguages: []string }`
- `GitHubStats` (runtime struct):
  - `TotalCommits: int`, `TotalStars: int`, `TotalRepos: int`, `Followers: int`
  - `CurrentStreak: int`, `LongestStreak: int`, `ActiveDays: int`
  - `TopLanguages: []{ Name: string, Bytes: int64, Percent: float64 }`
  - `IncludesPrivate: bool`, `FetchedAt: time.Time`

### Interfaces / API / CLI Contracts
- **CLI (`gen-profile`)**:
  - Command: `go run ./cmd/gen-profile [--config profile.config.json] [--out-dir .] [--offline]`
  - Env vars: `PROFILE_TOKEN` (optional, highest priority), `GITHUB_TOKEN` (fallback), `GITHUB_USERNAME` (optional override of `config.username`).
  - Output: Writes `assets/banner.svg`, `assets/neofetch.svg`, and `README.md` atomically; prints concise execution summary to stdout (never prints tokens or private repo names).
  - Exit codes: `0` on success, non-zero with clear stderr message on invalid config, missing token (in online mode), or API/write failure.
- **GitHub GraphQL Query (`POST https://api.github.com/graphql`)**:
  - Input: Bearer token (`PROFILE_TOKEN` or `GITHUB_TOKEN`), query fetching `contributionsCollection` (last 365 days contribution calendar + total commit contributions), `repositories` (paginated/first 100 owned non-fork repos for `stargazerCount` and `languages.edges`), and `followers.totalCount`.
  - Output: Parsed into `GitHubStats` (only aggregated counts & language percentages).
  - Errors: Non-200 HTTP, GraphQL `errors` array, timeout (15s HTTP client timeout) -> return structured error without clobbering existing generated SVGs.

## 5. Edge Cases & Ràng buộc (Edge Cases & Constraints)
- **Edge cases cần xử lý**:
  - **Ký tự đặc biệt XML trong ASCII art & MOTD** (`<`, `>`, `&`, `"`, `'`): Phải escape XML đúng chuẩn để file SVG luôn là valid XML (tránh hỏng ảnh trên GitHub).
  - **Không có token khi chạy local**: Hỗ trợ cờ `--offline` dùng dữ liệu mẫu deterministic để phát triển/kiểm thử SVG không cần mạng; ở chế độ online mà thiếu cả `PROFILE_TOKEN` lẫn `GITHUB_TOKEN`, báo lỗi hướng dẫn rõ ràng thay vì crash khó hiểu.
  - **GitHub API lỗi / rate-limit / timeout**: Không ghi đè làm hỏng các file SVG hiện có; trả exit code khác 0 để GitHub Actions báo lỗi rõ ràng.
  - **Người dùng chưa có commit hôm nay (Streak calculation)**: Tính `CurrentStreak` đúng cả khi hôm nay chưa commit (tính nối tiếp từ hôm qua nếu hôm qua có commit) và xử lý trường hợp 0 contribution không chia cho 0 khi tính `%` ngôn ngữ.
  - **Chuỗi dài / MOTD dài**: Tự động cắt gọn (truncate với `...`) hoặc tính chiều rộng/chiều cao SVG động theo độ dài dòng để chữ không bị tràn khung CRT.
  - **Vòng lặp vô hạn trong GitHub Actions**: Bot commit dùng `[skip ci]` và workflow chỉ trigger theo `cron`, `workflow_dispatch`, hoặc `push` vào code/config (`cmd/**`, `internal/**`, `profile.config.json`, `.github/workflows/**`) — bỏ qua `assets/**` và `README.md`.
- **Ràng buộc kỹ thuật / vận hành**:
  - **GitHub SVG CSP**: GitHub render SVG qua `camo.githubusercontent.com` với chính sách chặn `<script>` và chặn tải font/tài nguyên ngoài; mọi SVG phải thuần tĩnh (hoặc CSS inline nhẹ được phép) và self-contained.
  - **Bảo mật & Quyền riêng tư**: Không bao giờ log token, không commit `.env`/secret, và không bao giờ hiển thị tên/URL của bất kỳ private repo nào trong SVG hay README.
  - **Hiệu năng**: Generator chạy hoàn tất trong `< 3s` (online) và `< 200ms` (offline).

## 6. Tiêu chí hoàn thành tổng thể (Acceptance Criteria)
- [ ] Chạy `go run ./cmd/gen-profile --offline` sinh ra `assets/banner.svg`, `assets/neofetch.svg` (đều là XML SVG hợp lệ, chuẩn màu Classic Hacker CRT) và `README.md` tham chiếu đúng tất cả assets.
- [ ] Chạy chế độ online (dùng token GitHub thực tế) kéo thành công stats thật của `khoatadev`, tính đúng commits, stars, repos, followers, streak và mini terminal bar chart Top Languages mà không làm lộ tên repo private.
- [ ] File `profile.config.json` cho phép sửa nhanh MOTD/Quote, ASCII art và các trường Neofetch rồi chạy lại generator thấy cập nhật ngay.
- [ ] Workflow `.github/workflows/update-profile.yml` hợp lệ cú pháp YAML, tích hợp đủ `Platane/snk` (CRT palette) + Go generator + idempotent auto-commit chống lặp vô hạn.
- [ ] Toàn bộ kiểm tra tự động (`gofmt`, `go vet ./...`, `go test -race ./...`, `go build ./...`) đều pass không lỗi.
