package origin

// Material 报检成品物料清单（BOM）中的一项料件。
type Material struct {
	// ID 料件在本次申报中的唯一编号，便于在结果中逐项追溯
	ID string `json:"id"`
	// Name 料件名称
	Name string `json:"name"`
	// HSCode 料件税则号（HS 编码），至少 4 位
	HSCode string `json:"hs_code"`
	// OriginCountry 料件来源国，ISO 3166-1 alpha-2 两位国家代码（如 CN、VN、US）
	OriginCountry string `json:"origin_country"`
	// Value 料件价值，须与成品 FOB 使用同一种货币
	Value float64 `json:"value"`
}

// ProductRequest 企业申报的成品及物料清单。
type ProductRequest struct {
	// ProductName 成品名称
	ProductName string `json:"product_name"`
	// HSCode 成品税则号，至少 4 位（品目级）
	HSCode string `json:"hs_code"`
	// FOB 成品离岸价，RVC 计算的分母，必须大于 0
	FOB float64 `json:"fob"`
	// Currency 货币代码（如 USD、CNY），仅作标注，不参与换算；
	// 调用方须保证 FOB 与所有料件价值使用同一货币
	Currency string `json:"currency,omitempty"`
	// Materials 物料清单
	Materials []Material `json:"materials"`
	// Processes 申报的加工工序代码，取值见 MinimalOperations；
	// 留空表示不申报工序，微小加工门槛不触发
	Processes []string `json:"processes,omitempty"`
}

// MaterialAssessment 单项料件在某个协定下的原产属性评估结果。
type MaterialAssessment struct {
	Material
	// Originating 是否被视为原产料件（国产或适用累积规则的成员国料件）
	Originating bool `json:"originating"`
	// Reason 判定理由
	Reason string `json:"reason"`
}

// EvalContext 规则求值上下文，由协定评估器构建后传给各条规则。
type EvalContext struct {
	Req            *ProductRequest
	ProductHeading string
	ProductChapter string
	Materials      []MaterialAssessment
}

// RuleResult 单条规则的求值结果。
type RuleResult struct {
	RuleCode string         `json:"rule_code"`
	RuleName string         `json:"rule_name"`
	Passed   bool           `json:"passed"`
	Detail   string         `json:"detail"`
	Metrics  map[string]any `json:"metrics,omitempty"`
}

// Rule 一条可组合的原产地规则。
type Rule interface {
	Code() string
	Name() string
	Evaluate(ctx *EvalContext) RuleResult
}

// AgreementResult 成品在单个协定下的判定结论。
type AgreementResult struct {
	AgreementCode string `json:"agreement_code"`
	AgreementName string `json:"agreement_name"`
	// Qualifies 能否在该协定下享受优惠关税
	Qualifies bool `json:"qualifies"`
	// Reason 总体结论说明
	Reason string `json:"reason"`
	// Rules 各条规则的逐项求值过程
	Rules []RuleResult `json:"rules"`
	// Materials 料件级评估明细，便于向企业解释累积是如何适用的
	Materials []MaterialAssessment `json:"materials"`
	// CumulationApplied 是否实际用到了成员国累积
	CumulationApplied bool `json:"cumulation_applied"`
	// CumulationMembers 实际参与累积的成员国代码
	CumulationMembers []string `json:"cumulation_members,omitempty"`
}

// DeterminationResponse 一次申报在全部已配置协定下的判定响应。
type DeterminationResponse struct {
	ProductName string  `json:"product_name"`
	HSCode      string  `json:"hs_code"`
	FOB         float64 `json:"fob"`
	Currency    string  `json:"currency,omitempty"`
	// Results 每个协定一条结论
	Results []AgreementResult `json:"results"`
	// QualifyingAgreements 可以享受优惠关税的协定代码列表
	QualifyingAgreements []string `json:"qualifying_agreements"`
	EvaluatedAt          string   `json:"evaluated_at"`
}
