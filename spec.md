# 프로젝트 명세서 (Specification)

## 1. 프로젝트 개요
- **프로젝트명:** woosuk-discord-notice
- **목적:** 우석대학교 홈페이지의 여러 공지사항 게시판을 주기적으로 크롤링하여, AI로 요약 및 분석 후 디스코드 채널로 알림을 전송함.
- **개발 언어:** Go (Golang) 1.23+
- **개발 도구 (IDE):** JetBrains GoLand

## 2. 핵심 기능 요구사항

### 2.1. 데이터 수집 (Crawling)
- **대상:** 우석대학교 홈페이지 내 다수 게시판 (예: 학사공지, 장학공지, 일반공지 등).
- **수집 주기:** 1시간 간격.
- **작동 시간 제한:** **09:00 ~ 20:00 (KST)** 사이에만 작동. (야간 및 심야 시간 중단).
- **중복 방지:** 이미 수집하여 전송한 게시글은 다시 전송하지 않음 (게시글 고유 ID 또는 URL 기반 필터링).

### 2.2. AI 데이터 가공 (Processing)
- **요약:** 수집된 공지 본문을 AI(LLM)에 전달하여 핵심 내용 3줄 요약.
- **분석:** 공지의 중요도 파악 또는 태그 생성 (예: #장학금, #필독).

### 2.3. 알림 전송 (Notification)
- **채널:** Discord Webhook 사용.
- **형식:** Rich Embed (제목, 요약 내용, 원문 링크, 작성일, 게시판 종류 포함).

## 3. 기술 스택 및 라이브러리 선정 (Go Ecosystem)

Go 입문자에게 적합하고 유지보수가 용이한 '표준적인' 라이브러리 위주로 선정했습니다.

| 구분 | 라이브러리 | 선정 이유 |
| :--- | :--- | :--- |
| **Scraper** | **`gocolly/colly`** | Go에서 가장 강력하고 사용하기 쉬운 스크래퍼. 콜백 방식(`OnHTML`)이라 로직 분리가 깔끔하여 유지보수가 매우 쉬움. |
| **HTML Parser** | **`goquery`** | jQuery와 문법이 유사하여, CSS Selector로 원하는 요소를 쉽게 찾을 수 있음. |
| **Scheduler** | **`robfig/cron/v3`** | 단순 Ticker보다 강력함. "매시 정각 9시-20시 사이"와 같은 복잡한 스케줄링 표현식(Cron Expression)을 쉽게 지원함. |
| **Config** | **`spf13/viper`** | 설정 파일(YAML, JSON, .env) 관리의 표준. API 키나 타겟 URL 관리에 용이. |
| **AI Client** | **`google/generative-ai-go`** | Google Gemini API를 Go에서 사용하기 위한 공식 SDK. |
| **Database** | **`mattn/go-sqlite3`** + **`GORM`** | 가볍게 파일 기반으로 상태를 저장(SQLite)하며, GORM(ORM)을 사용하여 SQL 쿼리 없이 Go 구조체로 DB 조작 가능. |

## 4. 데이터 흐름 (Architecture)

1. **Scheduler (Cron):** `0 9-20 * * *` (매일 9시~20시 매 정각) 트리거 발생.
2. **Target Iterator:** 설정 파일(`config.yaml`)에 정의된 게시판 URL 리스트 순회.
3. **Collector (Colly):**
    - 각 URL 접속 -> HTML 파싱.
    - 최신 게시글 목록 추출.
4. **Filter:**
    - 추출된 게시글 ID가 로컬 DB(SQLite)에 존재하는지 확인.
    - **없다면(New):** 상세 페이지 접속 -> 본문 스크래핑 -> 5번 단계로 이동.
    - **있다면(Old):** 스킵.
5. **AI Processor:** 본문 텍스트를 Gemini API로 전송 -> 요약문 및 태그 수신.
6. **Notifier:** Discord Webhook으로 Embed 메시지 전송.
7. **Save:** 전송 성공 시 해당 게시글 ID를 DB에 저장.

## 5. 프로젝트 구조 (예시)

GoLand의 기능을 100% 활용하기 좋은 표준 구조입니다.

```text
woosuk-discord-notice/
├── cmd/
│   └── app/
│       └── main.go       # 프로그램 진입점
├── configs/
│   └── config.yaml       # 설정 (URL, 토큰, 주기 등)
├── internal/
│   ├── scraper/          # Colly 관련 크롤링 로직
│   ├── ai/               # Gemini API 연동 로직
│   ├── discord/          # 디스코드 메시지 전송 로직
│   ├── model/            # 데이터 구조체 (DB 스키마)
│   └── repository/       # DB 저장/조회 로직 (SQLite)
├── go.mod                # 의존성 관리 파일
└── README.md
```

## 6. 개발 로드맵
1. `Colly`를 사용하여 우석대 공지사항 제목 가져오기 (콘솔 출력).
2. `SQLite`를 연동하여 '이미 본 글' 필터링 로직 구현.
3. `Cron`을 적용하여 9~20시 자동 실행 구현.
4. `Gemini` 및 `Discord` 연동하여 실제 알림 전송.

## 7. 마일스톤 (Milestones)

### ✅ Phase 1: 프로젝트 초기화 (완료)
- [x] 프로젝트 디렉토리 구조 생성
- [x] `go.mod` 초기화
- [x] `spec.md` 및 `CONVENTION.md` 작성
- [x] 기본 패키지 파일 생성 (`main.go`, `config.yaml` 등)

### ✅ Phase 2: 핵심 기능 구현 (완료)
- [x] **Scraper:** 우석대 공지사항 목록 크롤링 구현
- [x] **Repository:** SQLite DB 연동 및 스키마 정의
- [x] **Filter:** 중복 게시글 필터링 로직 구현
- [x] **AI:** Google Gemini API 연동 및 요약 프롬프트 작성
- [x] **Discord:** Webhook 연동 및 Embed 메시지 포맷팅

### 📅 Phase 3: 통합 및 배포
- [x] **Scheduler:** Cron 스케줄러 적용 (09:00 ~ 20:00)
- [x] **Config:** Viper 설정 파일 로드 및 환경변수 처리
- [ ] **Test:** 전체 통합 테스트 및 버그 수정
- [ ] **Deploy:** 서버 배포 및 모니터링 설정
