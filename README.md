<div align="center">

<img src="internal/site/assets/logo.jpg" alt="GDG Golang Korea Logo" width="140">

# GDG Golang Korea — Social

**GDG Golang Korea의 공식 소셜 미디어와 커뮤니티 채널을 한곳에 모은 Go 기반 Linktree 스타일 링크 허브**

[![Deploy GitHub Pages](https://github.com/golangkorea/social/actions/workflows/deploy.yml/badge.svg)](https://github.com/golangkorea/social/actions/workflows/deploy.yml)
[![Go Version](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Dependencies](https://img.shields.io/badge/dependencies-0-34A853)](go.mod)
[![Live Site](https://img.shields.io/badge/GitHub%20Pages-Live-1E1E1E?logo=githubpages&logoColor=white)](https://golangkorea.github.io/social/)

[🌐 **라이브 페이지 바로가기 (golangkorea.github.io/social)**](https://golangkorea.github.io/social/)

</div>

---

## 공식 소셜 & 커뮤니티 채널

### 운영진 모집

| 항목 | 설명 | 링크 |
| :--- | :--- | :--- |
| **GDG Golang Korea 운영진 상시모집** | 함께 Go 커뮤니티를 만들어갈 운영진 지원 폼 | https://forms.gle/jbKQ3msvkw945q1YA |

### 실시간 커뮤니티

| 플랫폼 | 설명 | 링크 |
| :--- | :--- | :--- |
| **Discord** | 실시간 대화 · Q&A · 스터디 | https://discord.gg/v75QvczKCh |
| **Slack** | Gophers Korea 워크스페이스 초대 | https://app.slack.com/t/golang-korea/join/Hc9Cghwdb6p |
| **GitHub** | 오픈소스 · 행사 자료 · 커뮤니티 프로젝트 | https://github.com/golangkorea |

### 소셜 미디어

| 플랫폼 | 설명 | 링크 |
| :--- | :--- | :--- |
| **Instagram** | 카드뉴스 · 행사 소식 · 현장 스케치 (`@golang.korea`) | https://www.instagram.com/golang.korea/ |
| **Threads** | Go 생태계 소식 · 짧은 기술 브리핑 (`@golang.korea`) | https://www.threads.com/@golang.korea?hl=ko |
| **X (Twitter)** | 실시간 공지 · 글로벌 Go 뉴스 (`@GolangKorea`) | https://x.com/GolangKorea |
| **Facebook** | 공식 페이지 · 커뮤니티 소식 | https://www.facebook.com/gdggo |
| **YouTube** | 세션 발표 영상 · 행사 다시보기 · 커뮤니티 콘텐츠 (`@golangkorea8237`) | https://www.youtube.com/@golangkorea8237 |

### 링크드인 네트워킹

| 플랫폼 | 설명 | 링크 |
| :--- | :--- | :--- |
| **LinkedIn 공식 페이지** | GDG Golang Korea 공식 페이지 | https://www.linkedin.com/company/gdg-golang-korea/ |
| **LinkedIn 커뮤니티 그룹** | 한국 Go 개발자 네트워킹 그룹 | https://www.linkedin.com/groups/14515625/ |

### 아카이브 & 한국어 문서

| 항목 | 설명 | 링크 |
| :--- | :--- | :--- |
| **소셜 포스트 & 카드뉴스 아카이브** | 공식 기술 블로그 큐레이션 · 카드뉴스 아카이브 | https://golangkorea.github.io/social-posts/ |
| **Golang News** | 월간 Go 생태계 기술 소식 한국어 큐레이션 | https://golangkorea.github.io/social-posts/news/ |
| **Effective Go 한국어판** | 효과적인 Go 프로그래밍 공식 가이드 한국어 번역 | https://golangkorea.github.io/effective-go/ |
| **Go 언어 명세 한국어판** | Go 프로그래밍 언어 공식 명세 (Go 1.27 한국어판) | https://golangkorea.github.io/golang-spec/ |

---

## 주요 특징

- **Zero-Dependency Go 1.27**: 외부 패키지 없이 순수 Go 표준 라이브러리(`encoding/json/v2`, `embed.FS`, `html/template`, `net/http`)만으로 정적 사이트 생성과 로컬 미리보기 서버를 제공합니다.
- **선언적 JSON 설정 & 엄격한 검증**: [`data/site.json`](data/site.json)에서 링크·섹션·브랜딩을 관리하며, HTTP/HTTPS URL 스킴, 아이콘 키, 섹션 액센트를 빌드 시점에 자동 검증합니다.
- **라이트/다크 모드 지원**: OS 테마(`prefers-color-scheme`)와 실시간으로 동기화되며, 상단 토글 버튼(`localStorage` 저장) 및 모바일 브라우저 `theme-color` 메타 태그까지 함께 전환됩니다.
- **모바일 우선 Linktree UI**: 빠른 이동 아이콘 독, 원클릭 링크 복사 토스트, 반응형 카드 레이아웃, Open Graph 및 Twitter Card 메타데이터를 기본 포함합니다.
- **GitHub Pages 자동 배포**: `main` 브랜치 푸시 시 GitHub Actions가 테스트 실행부터 정적 번들 생성·배포까지 자동으로 처리합니다.

---

## 프로젝트 구조

```text
.
├── .github/
│   └── workflows/
│       └── deploy.yml          # 테스트 · 빌드 · GitHub Pages 배포 워크플로우
├── data/
│   └── site.json               # 프로필, 섹션, 소셜 링크 선언적 설정
├── internal/
│   └── site/
│       ├── assets/
│       │   └── logo.jpg        # GDG Golang Korea 공식 로고
│       ├── templates/
│       │   ├── index.html      # 메인 Linktree 페이지 템플릿
│       │   └── 404.html        # 404 커스텀 페이지 템플릿
│       ├── icons.go            # 인라인 SVG 브랜드 아이콘 맵
│       ├── render.go           # 정적 파일 빌드 & HTTP 프리뷰 핸들러
│       ├── site.go             # 설정 파싱(json/v2) 및 유효성 검증
│       └── site_test.go        # 설정, 보안, 빌드, HTTP 핸들러 테스트
├── go.mod
├── main.go                     # CLI 진입점 (-out / -serve)
└── README.md
```

---

## 시작하기 & CLI 옵션

### 사전 요구사항

- **Go 1.27 이상**

### 로컬 실행 및 빌드

```sh
# 1. 저장소 클론
git clone https://github.com/golangkorea/social.git
cd social

# 2. 테스트 및 정적 분석 실행
go vet ./...
go test -race -v ./...

# 3. 로컬 미리보기 서버 실행 (data/site.json 수정 후 새로고침 시 즉시 반영)
go run . -serve :8080

# 4. 정적 HTML 번들 생성 (dist/ 출력)
go run . -out dist
```

### CLI 플래그

| 플래그 | 기본값 | 설명 |
| :--- | :--- | :--- |
| `-config` | `data/site.json` | 사이트 설정 JSON 파일 경로 |
| `-out` | `dist` | 정적 HTML 번들 출력 디렉터리 |
| `-serve` | `""` | 로컬 HTTP 미리보기 서버 리슨 주소 (예: `:8080`) |
| `-base-url` | `""` | 설정 파일의 `base_url` 임시 오버라이드 |

---

## 설정 및 링크 수정 방법

[`data/site.json`](data/site.json)의 `sections[].links[]` 배열에 항목을 추가하거나 수정하면 됩니다.

```json
{
  "title": "GitHub",
  "subtitle": "오픈소스 · 행사 자료 · 커뮤니티 프로젝트",
  "handle": "github.com/golangkorea",
  "url": "https://github.com/golangkorea",
  "icon": "github"
}
```

- **지원되는 `icon` 키**: `discord`, `slack`, `github`, `instagram`, `threads`, `x`, `facebook`, `linkedin`, `youtube`, `archive`, `news`, `book`, `spec`
- **지원되는 `accent` 색상**: `cyan`, `yellow`, `pink`, `green` (생략 가능)
- **URL 규칙**: `http://` 또는 `https://` 스킴과 유효한 호스트를 가진 URL만 허용됩니다.
- **상단 티커 & CTA 배너 (`announcement`)**: `badge`, `title`, `subtitle`, `button_text`, `url`, `ticker[]`를 설정하면 페이지 최상단 전광판 마퀴(Marquee)와 상단 지원 버튼 배너가 함께 렌더링됩니다.

---

## 배포

[`deploy.yml`](.github/workflows/deploy.yml) 워크플로우가 `main` 브랜치 푸시 또는 수동 실행(`workflow_dispatch`) 시 다음 단계를 자동으로 수행합니다.

1. `go test -v ./...`로 설정 및 렌더링 테스트 검증
2. `go run . -out dist`로 정적 사이트(`index.html`, `404.html`, `robots.txt`, `.nojekyll`, `assets/`) 생성
3. `actions/upload-pages-artifact` 및 `actions/deploy-pages`로 GitHub Pages 배포

---

## 기여하기

새로운 공식 채널 추가, 링크 정정, UI/접근성 개선 제안은 언제든 환영합니다!

1. 이 저장소를 Fork하고 작업 브랜치를 생성합니다. (`git checkout -b docs/update-links`)
2. 변경 사항을 반영한 뒤 `go test -race -v ./...`가 통과하는지 확인합니다.
3. 변경 내용을 담아 Pull Request를 열어주세요.
