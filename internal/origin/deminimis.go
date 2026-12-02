package origin

import (
	"fmt"
	"math"
)

// DeMinimisRule 微小含量容忍规则（de minimis）。
//
// 对税则归类改变规则的放宽：未发生品目改变的非原产料件，
// 只要其价值占成品 FOB 的比例不超过容忍比例（RCEP 简化取 10%），
// 仍可视为满足归类改变要求。
//
//	容忍比例 = 未发生品目改变的非原产料件价值之和 / FOB × 100%
type DeMinimisRule struct {
	// Tolerance 容忍比例百分比，如 10 表示 10%
	Tolerance float64
}

func (r DeMinimisRule) Code() string { return "DE_MINIMIS" }
func (r DeMinimisRule) Name() string {
	return fmt.Sprintf("微小含量容忍（≤%.0f%% FOB）", r.Tolerance)
}

func (r DeMinimisRule) Evaluate(ctx *EvalContext) RuleResult {
	res := RuleResult{
		RuleCode: r.Code(),
		RuleName: r.Name(),
		Metrics:  map[string]any{},
	}

	fob := ctx.Req.FOB
	if fob <= 0 {
		res.Passed = false
		res.Detail = "成品 FOB 必须大于 0，无法计算微小含量比例"
		return res
	}

	var offendingValue float64
	var offendingIDs []string
	for _, m := range ctx.Materials {
		if m.Originating {
			continue
		}
		h, err := Heading(NormalizeHS(m.HSCode))
		if err != nil || h == ctx.ProductHeading {
			offendingValue += m.Value
			offendingIDs = append(offendingIDs, m.ID)
		}
	}

	// 不存在未改变品目的非原产料件，自然满足
	if len(offendingIDs) == 0 {
		res.Passed = true
		res.Metrics["offending_percent"] = 0.0
		res.Metrics["tolerance_percent"] = r.Tolerance
		res.Detail = "不存在未发生品目改变的非原产料件，微小含量容忍规则自动满足"
		return res
	}

	pct := math.Round(offendingValue/fob*10000) / 100 // 保留两位小数
	res.Metrics["offending_value"] = round2(offendingValue)
	res.Metrics["offending_percent"] = pct
	res.Metrics["tolerance_percent"] = r.Tolerance
	res.Metrics["offending_materials"] = offendingIDs

	if pct <= r.Tolerance {
		res.Passed = true
		res.Detail = fmt.Sprintf("未改变品目的非原产料件价值占 FOB 的 %.2f%% ≤ %.0f%%，适用微小含量容忍",
			pct, r.Tolerance)
		return res
	}

	res.Passed = false
	res.Detail = fmt.Sprintf("未改变品目的非原产料件价值占 FOB 的 %.2f%% > %.0f%%，超出微小含量容忍范围",
		pct, r.Tolerance)
	return res
}
