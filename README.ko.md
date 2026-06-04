<div align="center">

# deepx-code

**멀티 모델 터미널 코딩 에이전트 —— 단일 바이너리, 캐시 친화적, 코드 그래프와 로컬 OCR 내장, 멀티 프로바이더 스마트 폴백**

[![Go](https://img.shields.io/badge/built%20with-Go-00ADD8?logo=go&logoColor=white)](https://go.dev) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE) [![Release](https://img.shields.io/github/v/release/chy3xyz/deepx-code?color=success)](https://github.com/chy3xyz/deepx-code/releases) [![Stars](https://img.shields.io/github/stars/chy3xyz/deepx-code?style=flat)](https://github.com/chy3xyz/deepx-code/stargazers) ![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey)

[简体中文](README.md) · [English](README.en.md) · [日本語](README.ja.md) · **한국어**

![deepx-code demo](assets/demo.gif)

</div>

> [!TIP]
> **⚡ 긴 세션에서 prompt-cache 적중률 ~99% 실측** -- 실제 세션: 41,591 토큰 중 41,472 적중. DeepSeek은 캐시 적중 입력을 캐시 미스의 수십분의 1로 과금하므로([공식 가격](https://api-docs.deepseek.com/quick_start/pricing)), 긴 실행에서도 반복되는 컨텍스트에 거의 과금되지 않습니다.

---

## ✨ 핵심 기능

- **🦫 단일 Go 바이너리** -- Node / Python 런타임 불필요, `curl` 한 줄 설치, macOS / Linux / Windows 지원.
- **🌐 멀티 프로바이더 스마트 라우팅** -- DeepSeek / Anthropic Claude / XiaoMi MiMo / MiniMax / Kimi 지원; 할당량 소진 또는 API 오류 시 자동 폴백; `/provider` 모달로 설정, `/switch`로 수동 전환.
- **💰 캐시 친화적, 긴 세션도 저렴** -- 프리픽스 캐시를 중심으로 설계(실측 ~99% 적중). 로컬 키워드 라우팅은 매 턴 지연 0·토큰 0으로 시작. `/cost`로 실시간 토큰 비용 확인.
- **🧭 코드 그래프 내장(codegraph)** -- 심볼 단위 정의 이동 / 호출자 / 인터페이스 구현 / 영향 범위 분석. Go는 `go/types`로 정확히 해석하여 저장소 전체 grep을 대체.
- **👀 로컬 이미지 OCR(PaddleOCR)** -- 스크린샷의 텍스트를 오프라인으로 읽고, 멀티모달 API 불필요.
- **💬 AskUserQuestion** -- LLM이 대화 중 질문 상자(단일 / 다중 선택)를 띄워 요구사항이나 접근 방식을 사용자에게 확인할 수 있어, 잘못된 방향으로 토큰을 낭비하지 않습니다.
- **🧠 듀얼 모델 자동 라우팅** -- 가벼운 작업은 flash, 복잡한 작업은 자동으로 pro 승격. `/auto` `/plan` `/review`로 수동 제어도 가능.
- **🗂️ 순차 Todo + 병렬 Plan DAG** -- 다단계 작업은 눈에 보이는 체크리스트로 한 단계씩 진행. 독립적인 병렬 작업은 동시 서브 에이전트로 팬아웃.
- **🧬 Skill 자기 진화** -- 도구 호출이 포함된 작업 완료 후, 재사용 가능한 패턴을 후보 skill로 자동 추출. `/evolve-review`로 검토 및 승인. 승인된 skill은 이후 대화에 자동 주입.
- **💾 무손실 세션 영속화** -- gob가 `tool_calls` / 도구 결과 / `reasoning_content`를 완전 보존해 재시작 후에도 매끄럽게 이어짐. 윈도가 차면 자동 계층 압축. `/clear`로 세션 초기화.
- **🔌 MCP + Skill 생태계** -- MCP 네이티브 지원. Claude의 skill 디렉터리와 호환되어 기존 skill을 그대로 재사용.
- **🛡️ 검토 모드** -- 파일 쓰기 / Shell 실행은 기본적으로 사람의 확인을 요구.

## 📊 Claude Code 비교

|                     | **deepx-code**                                                     | Claude Code              |
| :------------------ | :----------------------------------------------------------------- | :----------------------- |
| 배포                | 단일 Go 바이너리, `curl` 한 줄                                      | Node(npm)                |
| 오픈소스            | ✅ MIT                                                             | ❌ 비공개                |
| 모델                | DeepSeek / Anthropic Claude / XiaoMi MiMo / MiniMax / Kimi          | Anthropic Claude         |
| Anthropic 네이티브  | ✅ Native Messages API 스트리밍 지원                                | ✅ 비공개 소스           |
| AskUserQuestion     | ✅ LLM이 질문 상자를 띄워 요구사항 확인 가능                         | ✅                       |
| 비용                | 긴 세션 ~99% 캐시 적중                                              | 구독 / Claude API 사용량 |
| 코드 그래프 내장    | ✅ codegraph(Go는 `go/types`로 정확)                                | ❌(grep / 검색)          |
| 로컬·오프라인 OCR   | ✅ PaddleOCR                                                       | ❌(이미지는 클라우드 멀티모달) |
| MCP                 | ✅                                                                 | ✅                       |
| Skill 생태계        | ✅(Claude skill 디렉터리 재사용)                                    | ✅                       |

> [!NOTE]
> 이 표는 모델 품질 자체를 비교하지 않습니다. deepx-code의 선택은 **비용·오픈소스·단일 바이너리·내장 코드 그래프·오프라인 OCR**입니다.

## 🚀 빠른 시작

**1. 설치**

```bash
# macOS / Linux
curl -fsSL https://raw.githubusercontent.com/chy3xyz/deepx-code/main/scripts/install.sh | bash

# Windows (PowerShell)
irm https://raw.githubusercontent.com/chy3xyz/deepx-code/main/scripts/install.ps1 | iex
```

`~/.local/bin/deepx`에 설치됩니다. `deepx upgrade`로 언제든 업데이트.

**2. 프로젝트로 이동해 실행**

```bash
cd <당신의 프로젝트>
deepx
```

**3. 설정**

| 항목              | 방법                                                         |
| :---------------- | :----------------------------------------------------------- |
| 프로바이더 & 키   | 첫 실행 시 마법사로 입력해 `~/.deepx/model.yaml`에 저장(기본값 `deepseek-v4-flash` / `deepseek-v4-pro`, 1M 컨텍스트). `/provider`로 Anthropic, MiMo, Kimi, MiniMax 등 추가. `/config`로 재설정. |
| Skill             | `<워크스페이스>/.deepx/skills/`에 두거나 `~/.claude/skills/` 등 재사용. |
| MCP               | TUI에서 `/mcp-add`로 추가, `/mcp-list`로 목록 확인.          |

## 🧠 동작 원리

<details>
<summary><b>모델 라우팅(로컬, 지연 0, 토큰 0)</b></summary>

메시지가 도착하면 deepx는 로컬에서 키워드 매칭 + 길이 판정을 수행하여, 추가 LLM 토큰 없이 시작 모델을 즉시 결정합니다:

```
"리팩터링 / refactor / architecture / 디버깅 …" 포함 → 바로 pro
길이 < 100자                                         → flash
길이 > 500자                                         → pro
```

중국어(간체 / 번체) / 영어 / 일본어 / 한국어를 지원. 턴 도중에도 모델은 어려운 추론을 위해 `SwitchModel`로 pro 승격이 가능합니다.

</details>

<details>
<summary><b>세션 영속화(gob 바이너리, 무손실 복원)</b></summary>

```
~/.deepx/sessions/<sha1(workspace)[:16]>/
├── meta.json          # 워크스페이스 메타 정보
├── state.json         # 압축 상태 + 사용량 스냅샷
├── YYYY-MM-DD.jsonl   # 텍스트 로그(Memory 검색용)
└── history.gob        # 완전한 바이너리 히스토리
```

| 형식               | 저장 내용                                                               | 용도                          |
| :----------------- | :--------------------------------------------------------------------- | :---------------------------- |
| `history.gob`      | system + user + assistant(`tool_calls`·도구 결과·`reasoning_content` 포함) | **재시작 복원, 매끄러운 이어가기** |
| `YYYY-MM-DD.jsonl` | user / assistant 일반 텍스트                                            | Memory 도구 검색              |

재시작 시 gob를 우선 로드하고 실패하면 JSONL로 폴백. 업그레이드나 skill 변경으로 system prompt가 바뀌면 gob 복원 시 현재 버전으로 투명하게 교체하여 캐시 프리픽스를 안정적으로 유지합니다.

</details>

<details>
<summary><b>세션 압축(계층 + 요약 병합)</b></summary>

컨텍스트 윈도의 70%를 넘으면 자동 발동: 꼬리 부분에 약 20K 토큰을 계층적으로 남기고, 오래된 내용은 LLM이 일관된 요약으로 압축해 기존 요약과 병합합니다. gob도 갱신되어 재시작 후에도 일관됩니다.

</details>

<details>
<summary><b>작업 계획: Todo(순차) vs Plan DAG(병렬)</b></summary>

- **Todo** -- 다단계·순차·컨텍스트 의존 작업(예: 앱을 처음부터 구축): 모델이 보이는 체크리스트에 단계를 나열하고 하나씩 체크하며 스스로 실행해, 실시간 진행 상황을 보여줍니다.
- **CreatePlan(Plan DAG)** -- 진짜로 병렬·독립적인 팬아웃: DAG로 분해해 의존 순서대로 병렬 서브 에이전트를 실행하고, 각 노드가 flash / pro를 선택한 뒤 집계합니다.

```
CreatePlan
  ├─ plan-1: Read  (flash) ─────┐
  ├─ plan-2: Read  (flash) ─────┤
  ├─ plan-3: Grep  (flash) ─────┤
  └─ plan-4: Write (pro)   ─────┘ depends_on: [1,2,3]
```

</details>

<details>
<summary><b>로컬 OCR(이미지 읽기 보완)</b></summary>

이미지를 붙여넣거나 경로를 주면 LLM이 `OCR` 도구(PaddleOCR PP-OCRv5)로 텍스트를 읽습니다. 첫 호출 시 OCR 모델(~37MB)과 ONNX runtime을 내려받고, 이후에는 **오프라인으로 수 초 내** 응답. 멀티모달 API 없이도 에러 스크린샷이나 UI 목업을 에이전트가 "읽을" 수 있습니다.

</details>

### 🧭 코드 그래프(codegraph)

심볼 그래프 엔진을 내장하여, 저장소 전체 grep과 파일을 하나씩 여는 대신 모델이 심볼 단위 내비게이션 + 호출 관계 쿼리를 직접 수행합니다.

<details>
<summary><b>op 치트시트(12개)</b></summary>

| op             | 용도                       | 필수                       | 설명                                            |
| :------------- | :------------------------- | :------------------------- | :---------------------------------------------- |
| `def`          | 심볼 정의 위치              | `name`                    | 함수 / 타입 / 메서드 / 변수의 정의 위치         |
| `refs`         | 심볼 사용처                 | `name`                    | 모든 참조(정의 + 호출 + 읽기)                   |
| `symbols`      | 이름으로 퍼지 검색          | `name`(선택), `kind`(선택) | `kind`: func/method/type/var/const/field        |
| `outline`      | 파일 내 심볼 목록           | `path`                    | 파일 아웃라인                                   |
| `imports`      | 파일의 import 목록          | `path`                    | 의존성 개요                                     |
| `callers`      | 함수의 호출자               | `name`                    | **변경 시 영향 범위**, Go 암시적 인터페이스도 포함 |
| `callees`      | 함수가 호출하는 것          | `name`                    | 내부 흐름 이해                                  |
| `implementers` | 인터페이스 구현자           | `name`                    | Go 암시적 인터페이스를 **심볼 정밀도**로. grep 불가 |
| `subtypes`     | 타입을 상속 / 임베드하는 것 | `name`                    | 서브타입 추적                                   |
| `supertypes`   | 타입의 파생 원본            | `name`                    | 슈퍼타입 / 임베드 인터페이스                    |
| `impact`       | 변경의 하위 영향            | `name`, `depth`(기본 3)   | 전이 폐포, 영향 범위 분석                       |
| `reindex`      | 인덱스 강제 재구축          | --                        | 캐시 이상 시 수동 트리거                        |

</details>

**지원 언어**: Go(stdlib 정밀 파싱) + TypeScript / JavaScript / Python / Java / Rust / C / C++ / C# / Ruby / PHP / Kotlin / Swift / Scala / Dart / Vue / Svelte.

**동작**: 시작 시 백그라운드 `Prewarm`이 인덱스를 구축(`loading` → `ready`). Write/Update로 변경된 파일은 `stale`로 표시되어 다음 쿼리에서 증분 재구축. 결과는 `파일:행`(시그니처 / 호출자 포함)으로 표시되고 페이지네이션됩니다.

## 🌐 멀티 프로바이더 스마트 라우팅

여러 AI 프로바이더를 병렬로 구성 -- 우선순위, 할당량, 자동 폴백:

```
~/.deepx/model.yaml
  providers:
    deepseek:     (priority: 1)  api.deepseek.com              deepseek-v4-flash / deepseek-v4-pro
    anthropic:    (priority: 2)  api.anthropic.com             claude-sonnet-4-6 / claude-opus-4-7
    xiaomi-mimo:  (priority: 3)  token-plan-cn.xiaomimimo.com  mimo-v2.5 / mimo-v2.5-pro
    kimi:         (priority: 4)  api.kimi.com/coding/v1        kimi-for-coding / kimi-k2.6
    minimax:      (priority: 5)  api.minimaxi.com/v1           MiniMax-M2.7-highspeed / MiniMax-M2.7
```

**라우팅 로직**: 현재 활성 프로바이더를 우선순위 순으로 사용 → API 오류 또는 할당량 소진 → 다음 사용 가능한 프로바이더로 자동 폴백 → `/switch`로 수동 전환.

**설정**: TUI에서 `/provider` 실행 -- 모달에서 프로바이더를 선택하고 API 키를 입력하면 즉시 사용 가능. 또는 `/config`로 기본 DeepSeek 설정.

**Anthropic 네이티브 지원**: `protocol: anthropic`이 설정된 프로바이더는 Messages API(`/v1/messages`)를 SSE 스트리밍, 네이티브 `tool_use` 형식, thinking 블록과 함께 사용합니다. 그 외 프로바이더는 OpenAI 호환 프로토콜을 사용합니다.

**비용 투명성**: 프로바이더별 토큰 가격(`pricing: {input_per_1m, output_per_1m, cache_hit_per_1m}`)을 설정하고 `/cost`로 실시간 비용 분석을 확인할 수 있습니다.

## 🧬 Skill 자기 진화

에이전트는 성공적인 대화마다 자동으로 학습하여 점진적으로 전문 역량을 축적합니다:

```
대화 완료 (StreamDoneMsg)
  --> Observer가 스냅샷 캡처 (사용자 작업 + 도구 호출 체인 + 최종 출력)
  --> Crystallizer가 flash 모델로 분석, 재사용 가능한 패턴 추출
  --> 중복 검사 후 ~/.deepx/evolution/drafts/에 저장
  --> /evolve-review로 검토 모달 열기
  --> 승인됨 --> skills/evolved/에 기록 (표준 SKILL.md)
  --> 이후 대화에 주입: L1 디렉터리 목록 + L2 키워드 매칭 전문
```

- **자동 트리거**: 도구 호출 2회 이상, 시간당 최대 1회
- **수동 트리거**: `/evolve`로 현재 턴에서 강제 추출
- **중복 제거 및 병합**: 키워드 유사도가 기존 draft/evolved skill과 80% 초과 시 자동 병합
- **계층 저장**: `scope: global`은 `~/.deepx/skills/evolved/`에, `scope: project`는 `<ws>/.deepx/skills/evolved/`에 저장
- **7일 만료**: 검토되지 않은 draft는 자동 보관

## 🧰 도구

| 종류         | 도구                               |       plan | auto | review |
| :----------- | :--------------------------------- | ---------: | :--: | :----: |
| 읽기 전용    | `Read` `List` `Tree` `Glob` `Grep` |          ✓ |  ✓   |   ✓    |
| 코드 그래프  | `CodeGraph`                        |          ✓ |  ✓   |   ✓    |
| 파일 쓰기    | `Write` `Update`                   |          ✗ |  ✓   |   ⏳   |
| Shell        | `Bash`                             |          ✗ |  ✓   |   ⏳   |
| 웹           | `Search` `Fetch`                   |          ✓ |  ✓   |   ✓    |
| 메모리       | `Memory`                           |          ✓ |  ✓   |   ✓    |
| Skill        | `LoadSkill`                        |          ✓ |  ✓   |   ✓    |
| 이미지       | `OCR`                              |          ✓ |  ✓   |   ✓    |
| 계획         | `Todo` `CreatePlan`                | LLM이 호출 |     |        |
| 승격         | `SwitchModel`                      | LLM이 호출 |     |        |
| 상호작용     | `AskUserQuestion`                  | LLM이 호출 |     |        |

> ⏳ = 자동 실행되지만 사람의 확인이 필요.

## ⌨️ 슬래시 명령

| 명령                                 | 동작                                         |
| :----------------------------------- | :------------------------------------------- |
| `/plan` `/auto` `/review`            | 모드 전환(읽기 전용 / 자동 / 검토)            |
| `/compact`                           | 세션 수동 압축                                |
| `/lang`                              | UI 언어 전환(zh / en)                        |
| `/mcp-list` `/mcp-add` `/mcp-delete` | MCP 서버 관리                                 |
| `/provider` `/switch`                | 멀티 프로바이더 설정 / 프로바이더 전환         |
| `/evolve` `/evolve-review`           | 수동 진화 / 진화 후보 검토                    |
| `/clear` `/cost`                     | 세션 초기화 / 토큰 비용 확인                  |
| `/skills` `/config` `/mode`          | skill 목록 / 키 재설정 / 현재 모드 표시        |
| `/init` `/search` `/doctor` `/stats` | 프로젝트 초기화 / 웹 검색 / 진단 / 통계        |
| `/apply`                             | 마지막 Write/Update 결과를 디스크에 적용       |
| `/help`                              | 도움말                                        |

## 🛡️ 검토 모드

| 모드               | Write / Update / Bash | 기타 도구 | 명령      |
| :----------------- | :-------------------- | :-------- | :-------- |
| `review`(기본)     | 사람이 YES/NO 확인    | 자동 실행 | `/review` |
| `auto`             | 자동 실행             | 자동 실행 | `/auto`   |
| `plan`             | 비활성                | 자동 실행 | `/plan`   |

## 📦 Skill 생태계

```
워크스페이스  <wd>/.deepx/skills/
글로벌        ~/.agents/skills/ → ~/.claude/skills/ → ~/.deepx/skills/
```

- 워크스페이스 단위는 `git add`로 팀과 공유 가능
- 글로벌은 Claude Code 호환 -- 기존 skill을 그대로 재사용

**바이너리에 포함된 8개 내장 skill:**

| Skill                             | 용도                                                  |
| :-------------------------------- | :---------------------------------------------------- |
| `brainstorming`                   | 코딩 전에 의도, 요구사항, 설계 탐색                    |
| `test-driven-development`         | 구현 전에 테스트 먼저 작성                             |
| `systematic-debugging`            | 버그 진단을 위한 구조화된 접근 방식                     |
| `verification-before-completion`  | 완료 선언 전에 작업 검증                               |
| `safe-refactoring`                | 안전 점검 및 롤백 계획이 포함된 리팩터링                |
| `security-review`                 | 보안 취약점 코드 리뷰                                  |
| `frontend-design`                 | 차별화된 프로덕션급 프론트엔드 UI 제작                  |
| `karpathy-guidelines`             | Karpathy 스타일 코딩 모범 사례 준수                    |

## 🏗️ 아키텍처

<details>
<summary><b>데이터 흐름 펼치기</b></summary>

```
단일 턴:
  사용자 입력
    ↓
  RouteByKeyword (로컬) ─► flash 또는 pro
    ↓
  StartStream (메인 루프)
    ├─ 직접 답변
    ├─ 도구 호출 → review가 쓰기/Shell 게이트 → 실행 → 결과 회신 → 계속
    ├─ Todo → 눈에 보이는 체크리스트(메인 에이전트가 단계별 실행)
    ├─ SwitchModel → pro 승격
    └─ CreatePlan → DAG 스케줄러 → 병렬 서브 에이전트 → 집계

영속화:
  HistoryUpdateMsg → SaveGob (history.gob, 완전 충실)
  StreamDoneMsg    → Append JSONL (일반 텍스트, Memory 검색)
  재시작           → LoadGob (우선) / JSONL (폴백)

압축:
  tokens ≥ ctxWindow × 70% → runCompression (비동기)
    → 꼬리에 ~20K 토큰 유지 → LLM이 신·구 요약 병합 → gob + state.json 갱신
```

</details>

**디렉터리 구조**

```
deepx/
├── main.go
├── agent/      StartStream 도구 루프 + 라우팅 + DAG 스케줄러 + 서브 에이전트 + 프로바이더 관리 + Anthropic 프로토콜 + Skill 진화
├── config/     ~/.deepx/model.yaml 읽기/쓰기 (멀티 프로바이더 + 가격 + 할당량)
├── evolution/  Skill 자기 진화: Observer + Crystallizer + Draft 라이프사이클
├── session/    gob 영속화 + JSONL 로그 + 압축 상태
├── tools/      모든 도구 구현(읽기/쓰기 / 검색 / OCR / Memory / Skill / Plan / CodeGraph)
├── codegraph/  코드 그래프: 정의 / 호출 / 상속 구현 / 영향 범위
├── skill/      다중 경로 skill 탐색 및 로드
├── ocr/        PaddleOCR 래퍼(ONNX Runtime)
├── tui/        bubbletea TUI(입력 / 렌더 / 클립보드 / 선택 / 대시보드 / Ask 모달 / Tab 완성 / Evolution Review)
└── scripts/    설치 스크립트
```

## 💰 토큰 경제

- **라우팅 토큰 0**: 순수 로컬 키워드, LLM 호출 없음
- **도구 사전 주입 없음**: `Memory` / `LoadSkill`은 호출 시에만 context에 진입
- **system prompt 최소화**: 도구 공통 규약 + workspace만, 트리거 조건은 각 도구 description에
- **DeepSeek KV 캐시 친화**: tools 배열은 모드 / 역할로 바뀌지 않고, system prompt는 gob 복원 시 버전 인식
- **맹목적 검색보다 코드 그래프**: read / glob / grep 토큰 낭비를 근본부터 절감

## 🩹 삭제

```bash
# macOS / Linux
rm -f ~/.local/bin/deepx && rm -rf ~/.deepx

# Windows: %LOCALAPPDATA%\Programs\deepx 와 %USERPROFILE%\.deepx 삭제
```

## 📄 License

[MIT](LICENSE) (c) 2026 chy3xyz
