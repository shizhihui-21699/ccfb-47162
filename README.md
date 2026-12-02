# 原产地判定服务（Rules of Origin Service）

外贸综合服务平台的原产地判定微服务：企业申报成品的物料清单（BOM，含每项料件的
来源国、价值、税则号）和加工工序，服务在多个自贸协定下并行判定该成品能否取得
原产资格、享受优惠关税，并给出逐项可追溯的判定理由。

## 一、判定模型

### 1.1 核心概念

| 概念 | 本服务的实现 |
| --- | --- |
| 税则归类改变（CTC/CTH） | 取 HS 前 4 位**品目号**比较：每项**非原产料件**的品目必须与成品品目不同。原产料件（含累积料件）不做改变要求 |
| 区域价值成分（RVC） | 扣减法（build-down）：`RVC = (FOB − VOM) / FOB × 100%`，VOM 为全部非原产料件价值之和，达到阈值即通过 |
| 成员国累积 | 国产料件（CN）与协定成员国料件一律视为原产，不计入 VOM、不要求品目改变；非成员国料件为非原产 |
| 微小加工 | 包装、贴标、分拆、分拣、储存等操作代码化清单；申报工序**全部**落在清单内则直接否决，存在任一清单外工序即放行；不申报工序则该闸门不触发 |
| 微小含量容忍（de minimis） | CTH 的放宽：未改变品目的非原产料件价值占 FOB 不超过容忍比例（RCEP 简化取 10%）时，视同满足归类改变；它是 CTH 的兜底，**单独通过不构成达标** |

### 1.2 单个协定的判定流程

```mermaid
flowchart TD
    A[申报：成品 HS/FOB + BOM + 工序] --> B[规范化 HS 编码，取成品品目号]
    B --> C[逐料件评估原产属性<br/>国产/成员国料件 → 原产（累积）<br/>非成员国料件 → 非原产，计入 VOM]
    C --> D{微小加工闸门}
    D -- 全部工序均为微小加工 --> X[否决：不能赋予原产资格]
    D -- 通过/未申报工序 --> E[实质性规则（或关系，任一通过即可）]
    E --> E1[CTH 品目改变]
    E --> E2[RVC 区域价值成分]
    E1 -.失败时由 de minimis 兜底.-> E3[微小含量容忍]
    E2 --> F{任一实质性路径通过?}
    E3 --> F
    F -- 是 --> G[具备原产资格，可享优惠关税]
    F -- 否 --> Y[不具备原产资格]
```

## 二、已配置的三个简化协定

选取三种典型规则形态，新增协定只需增加配置，无需改引擎：

| 协定代码 | 协定 | 成员（简化） | 规则组合 |
| --- | --- | --- | --- |
| `ACFTA` | 中国—东盟自贸协定 | 中国 + 东盟十国（11 方） | 微小加工闸门 + **RVC ≥ 40%** |
| `RCEP` | 区域全面经济伙伴关系协定 | 中国、日韩澳新 + 东盟十国（15 方） | 微小加工闸门 +（**CTH 或 RVC ≥ 40%**），CTH 失败时 **10% de minimis** 兜底 |
| `CSSFTA` | 中国—瑞士自贸协定 | 中国、瑞士（双边） | 微小加工闸门 + **CTH** |

> 同一料件在不同协定下结论可能不同。例如越南（VN）棉布在 ACFTA/RCEP 下凭累积
> 视为原产，在中瑞协定下则是非原产料件——响应的 `materials` 明细会逐项说明。

## 三、目录结构

```
.
├── cmd/server/main.go              # HTTP 服务入口
├── internal/
│   ├── origin/                     # 领域层：HS 工具 + 可组合规则（无外部依赖）
│   │   ├── types.go                # 入参/出参/规则接口
│   │   ├── hs.go                   # HS 规范化、品目/章号提取
│   │   ├── minimal.go              # 微小加工清单与闸门规则
│   │   ├── cth.go                  # 品目改变规则
│   │   ├── rvc.go                  # 区域价值成分规则（扣减法）
│   │   └── deminimis.go            # 微小含量容忍规则
│   ├── agreement/
│   │   ├── agreement.go            # 协定实体：累积评估 + 规则链编排
│   │   └── agreements.go           # 三个协定的成员与规则配置
│   ├── service/service.go          # 入参校验 + 多协定并行编排
│   └── httpapi/handler.go          # HTTP Handler
├── examples/                       # curl 用示例请求
└── go.mod
```

依赖方向：`httpapi → service → agreement → origin`，领域层不依赖任何外层，
每条规则实现同一个 `origin.Rule` 接口：

```go
type Rule interface {
    Code() string
    Name() string
    Evaluate(ctx *EvalContext) RuleResult
}
```

## 四、HTTP API

### `POST /api/v1/origin/determine`

请求体（未知字段直接 400，避免字段名写错被静默忽略）：

```json
{
  "product_name": "棉质针织T恤",
  "hs_code": "6109.10",
  "fob": 100,
  "currency": "USD",
  "materials": [
    {"id": "M1", "name": "棉布",   "hs_code": "5208.31", "origin_country": "VN", "value": 40},
    {"id": "M2", "name": "缝纫线", "hs_code": "5402.62", "origin_country": "US", "value": 15},
    {"id": "M3", "name": "纽扣",   "hs_code": "9606.22", "origin_country": "CN", "value": 5}
  ],
  "processes": ["CUT", "SEW"]
}
```

| 字段 | 说明 |
| --- | --- |
| `hs_code` | 成品税则号，支持 `6109.10` 这类带分隔符写法，服务端规范化；至少 4 位 |
| `fob` | 成品离岸价，RVC 的分母，必须 > 0；与料件价值须为同一货币（服务不做汇率换算） |
| `materials[].origin_country` | ISO 两位国家代码，如 `CN`/`VN`/`US` |
| `materials[].value` | 料件价值，非负 |
| `processes` | 可选。加工工序代码；全为微小加工代码时否决，留空则不触发闸门 |

响应要点：

- `qualifying_agreements`：可享受优惠的协定代码列表；
- `results[]`：每个协定一条，含 `qualifies`、总体 `reason`、每条规则的
  `passed/detail/metrics`（含 RVC、VOM、占比等计算过程）、料件级原产属性明细、
  实际参与累积的成员国 `cumulation_members`。

错误：入参校验失败返回 `400` 与 `{"error": "..."}`。

### `GET /healthz`

存活探针，返回 `{"status":"ok"}`。

### 调用示例

```bash
go run ./cmd/server
curl -s -X POST http://localhost:8080/api/v1/origin/determine \
  -H 'Content-Type: application/json' \
  -d @examples/tshirt.json | jq .
```

`examples/` 下另含 `de_minimis.json`（微小含量容忍拯救 RCEP 路径）与
`minimal_processing.json`（纯包装分拆被三协定一致否决）两个场景。

## 五、简化与假设（交付业务方前需知悉）

1. **协定规则做了教学级简化**：真实协定按 HS 章节给产品特定规则（PSR），
   且 CTC 细分 CTS/CTH/CTSH、RVC 阈值与公式（扣减/累加法）因协定而异；
   本服务对每个协定使用一套统一规则，未接入产品级 PSR 表。
2. **RCEP de minimis 简化为 10% 且全局适用**；真实条款对部分章节排除适用，
   且成员间存在国别差异。
3. **累积只做料件层级原产累积**，未处理加工工序成本、累积成员国的原产地证
   证明要求、微小分歧（tolerance）等配套条款。
4. **微小加工清单为 5 项通用代码**（`PACK/LABEL/SPLIT/SORT/STORE`），真实
   协定清单更长且措辞有差异；未申报工序时闸门不触发（而非视为不通过）。
5. 价值一律采用申报币种、不做汇率换算；RVC 保留两位小数后与阈值比较。
6. 国家代码仅做两位格式校验，不校验是否真实存在的 ISO 代码；未知国家按
   非成员国处理。

## 六、扩展方式

- **新增协定**：在 `internal/agreement/agreements.go` 注册一个 `Agreement`，
  给出成员国集合与规则组合即可，引擎与接口无需改动。
- **新增规则**（如 CTSH 子目改变、累加法 RVC）：在 `internal/origin/` 下
  实现 `Rule` 接口，再挂到对应协定的 `Rules` 上。
- **产品特定规则（PSR）**：可在协定与规则之间增加一张按 HS 品目索引的
  PSR 配置表，评估时先按成品品目选规则再求值。

## 七、构建与测试

```bash
go build ./...          # 编译
go vet ./...            # 静态检查
go test ./... -race     # 全部单元测试（规则级 + 服务级表驱动用例）
go run ./cmd/server     # 本地启动，监听 :8080（LISTEN_ADDR 可改）
```
