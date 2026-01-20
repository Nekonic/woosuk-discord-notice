Go 언어(Golang)는 언어 자체적으로 **"Go스러운(Idiomatic)"** 스타일을 매우 중요하게 생각합니다. Go는 자유도가 높은 다른 언어와 달리, 포맷팅과 스타일이 강제되는 편이라 협업과 유지보수에 아주 유리합니다.

초보자도 쉽게 따를 수 있으면서, Go의 표준 철학(`Effective Go`)을 반영한 **코딩 컨벤션**을 정리했습니다. 이 내용을 프로젝트 루트에 `CONVENTION.md`로 저장해두고 참고하면 좋습니다.

---

### 📄 파일명: `CONVENTION.md`

```markdown
# 프로젝트 코딩 컨벤션 (Coding Convention)

## 1. 기본 원칙 (General Principles)
- **Go 표준 준수:** `gofmt`와 `goimports`를 사용하여 코드 스타일을 자동으로 통일한다.
- **가독성 우선:** 코드는 작성하는 시간보다 읽는 시간이 훨씬 길다. 명확하고 단순하게 작성한다.
- **Happy Path:** 에러 처리는 먼저 하고, 정상 로직은 들여쓰기 없이 왼쪽 정렬 상태를 유지한다.

## 2. 네이밍 규칙 (Naming)

### 2.1. 변수 및 상수
- **CamelCase:** `snake_case`가 아닌 `CamelCase`를 사용한다.
- **Exported (공개):** 대문자로 시작 (예: `Scraper`, `GetNotice`). 다른 패키지에서 접근 가능.
- **Unexported (비공개):** 소문자로 시작 (예: `parseHTML`, `apiKey`). 패키지 내부에서만 사용.
- **단축어:** 로컬 변수는 짧게 쓴다. (예: index `i`, value `v`, context `ctx`, request `req`).
- **상수:** 모두 대문자로 쓰지 않는다. (Java `MAX_LIMIT` (X) -> Go `MaxLimit` (O)).

### 2.2. 패키지
- **소문자 한 단어:** `snake_case`나 `camelCase`를 피한다. (예: `notice_scraper` (X) -> `scraper` (O)).

## 3. 포맷팅 및 스타일 (Formatting)

### 3.1. 들여쓰기 및 줄바꿈
- **Tab 사용:** Go는 스페이스 대신 `Tab`을 사용하여 들여쓰기한다. (GoLand 기본 설정).
- **라인 길이:** 무리하게 줄바꿈하지 않는다. Go는 긴 라인을 허용하는 편이다.

### 3.2. Import 그룹화
- 표준 라이브러리, 서드파티 라이브러리, 내부 프로젝트 패키지를 빈 줄로 구분한다.
```go
import (
    "fmt"           // 표준 라이브러리
    "os"

    "[github.com/gocolly/colly](https://github.com/gocolly/colly)" // 서드파티

    "woosuk-discord-notice/internal/model" // 내부 패키지
)

```

## 4. 에러 처리 (Error Handling) - **가장 중요**

* **무시 금지:** 에러를 `_`로 받아서 무시하지 않는다. 반드시 체크한다.
* **Early Return:** 에러가 발생하면 즉시 리턴하여 `else` 사용을 줄인다.

```go
// Bad
if err == nil {
    // 정상 로직...
} else {
    return err
}

// Good (Happy Path)
if err != nil {
    return err // 에러 먼저 처리
}
// 정상 로직 (들여쓰기 없음)
doSomething()

```

## 5. 주석 (Comments)

* **Exported 함수 필수:** 외부로 공개되는(대문자 시작) 함수나 구조체에는 반드시 주석을 단다.
* **형식:** `// 함수명 + 동사` 형태로 시작한다.
* **언어:** 우리 프로젝트는 한글 주석을 허용한다.

```go
// GetNotices는 우석대학교 공지사항의 최신 목록을 가져옵니다.
func GetNotices() ([]Notice, error) { ... }

```

## 6. 프로젝트 구조 (Structure)

* `cmd/`: 메인 애플리케이션 진입점 (`main.go`). 로직을 이곳에 길게 쓰지 않는다.
* `internal/`: 우리 프로젝트 내부에서만 쓰이는 라이브러리 코드.
* `configs/`: 설정 파일 및 설정 로드 로직.

## 7. 커밋 메시지 (Git Commit)

* **형식:** `[태그] 설명`
* **태그 종류:**
* `feat`: 새로운 기능 추가
* `fix`: 버그 수정
* `docs`: 문서 수정 (README 등)
* `refactor`: 코드 리팩토링 (기능 변경 없음)
* `chore`: 설정 파일 변경, 패키지 매니저 관리 등



예시: `feat: 학사공지 크롤링 로직 추가`


---

### 🛠️ GoLand 설정 가이드 (필수)

GoLand가 이 컨벤션을 자동으로 지켜주도록 설정합시다. 이렇게 하면 코드를 저장할 때마다 알아서 정리해 줍니다.

1.  **File Watchers 설정 (자동 포맷팅):**
    * `Settings` (Mac은 `Preferences`) -> `Tools` -> `File Watchers`
    * `+` 버튼 클릭 -> `goimports` 선택 (없으면 `gofmt` 선택).
    * **효과:** 저장(Ctrl+S) 할 때마다 불필요한 import 제거, 필요한 import 추가, 줄 맞춤이 자동으로 됩니다.

2.  **Optimize Imports:**
    * `Settings` -> `Editor` -> `General` -> `Auto Import`
    * Go 섹션에서 `Optimize imports on the fly` 체크 (선택 사항이지만 추천).

3.  **Linter (golangci-lint) 연동:**
    * GoLand 마켓플레이스에서 `GolangCILint` 플러그인 설치를 추천합니다. 초보자가 범하기 쉬운 실수(에러 무시, 불필요한 코드 등)를 빨간 줄로 알려줍니다.
