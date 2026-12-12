# GDG Golang Korea — Social Links

GDG Golang Korea의 공식 소셜 미디어 및 커뮤니티 채널 링크를 한곳에 모아둔 Linktree 스타일 GitHub Pages 사이트입니다.

- **라이브 페이지**: https://golangkorea.github.io/social/
- **기술 스택**: Go (표준 라이브러리 전용, 외부 의존성 없음) + GitHub Actions + GitHub Pages

## 포함된 채널

- **실시간 커뮤니티**: Discord, Slack, GitHub
- **소셜 미디어**: Instagram, Threads, X (Twitter), Facebook
- **링크드인 네트워킹**: LinkedIn 공식 페이지, LinkedIn 커뮤니티 그룹

## 링크 수정 및 추가 방법

[`data/site.json`](data/site.json) 파일을 수정하면 페이지가 자동으로 다시 빌드됩니다.

- `sections[].links[]`에 `title`, `subtitle`, `handle`, `url`, `icon`을 추가하거나 수정할 수 있습니다.
- 지원되는 `icon` 키: `discord`, `slack`, `github`, `instagram`, `threads`, `x`, `facebook`, `linkedin`
- `sections[].accent` 색상: `cyan`, `yellow`, `pink`, `green`

## 로컬 실행 & 정적 빌드

```sh
# 테스트 실행
go test -v ./...

# 로컬 미리보기 서버 (파일 수정 시 새로고침으로 즉시 반영)
go run . -serve :8080

# 정적 HTML 번들 생성 (dist/)
go run . -out dist
```

## 배포

`main` 브랜치에 푸시하면 `.github/workflows/deploy.yml` 워크플로우가 테스트를 실행하고 `dist/` 정적 파일을 빌드해 GitHub Pages에 자동 배포합니다.
