package origin

import (
	"fmt"
	"math"
)

// round2 保留两位小数，避免浮点误差影响阈值比较。
func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// RVCRule 区域价值成分规则（Regional Value Content）。
//
// 采用多数中国自贸协定使用的【扣减法 / build-down】：
//
//	RVC = (FOB - VOM) / FOB × 100%
//
// 其中 VOM（Value of Non-originating Materials）为全部非原产料件价值之和；
// 协定成员国料件凭累积规则视为原产，不计入 VOM。
// RVC 达到阈值（如 40%）即通过。
type RVCRule struct {
	// Threshold 区域价值成分门槛百分比，如 40 表示 40%
	Threshold float64
}

func (r RVCRule) Code() string { return "RVC" }
func (r RVCRule) Name() string {
	return fmt.Sprintf("区域价值成分（RVC≥%.0f%%，扣减法）", r.Threshold)
}

func (r RVCRule) Evaluate(ctx *EvalContext) RuleResult {
	res := RuleResult{
		RuleCode: r.Code(),
		RuleName: r.Name(),
		Metrics:  map[string]any{},
	}

	fob := ctx.Req.FOB
	if fob <= 0 {
		res.Passed = false
		res.Detail = "成品 FOB 必须大于 0，无法计算 RVC"
		return res
	}

	var vom float64
	var nonOriginatingIDs []string
	for _, m := range ctx.Materials {
		if !m.Originating {
			vom += m.Value
			nonOriginatingIDs = append(nonOriginatingIDs, m.ID)
		}
	}

	rvc := round2((fob - vom) / fob * 100)
	res.Metrics["fob"] = fob
	res.Metrics["vom"] = round2(vom)
	res.Metrics["rvc_percent"] = rvc
	res.Metrics["threshold_percent"] = r.Threshold
	res.Metrics["non_originating_materials"] = nonOriginatingIDs

	if rvc >= r.Threshold {
		res.Passed = true
		res.Detail = fmt.Sprintf("RVC=%.2f%%（=(%.2f-%.2f)/%.2f×100%%）≥ %.0f%%，满足区域价值成分要求",
			rvc, fob, vom, fob, r.Threshold)
		return res
	}

	res.Passed = false
	res.Detail = fmt.Sprintf("RVC=%.2f%%（=(%.2f-%.2f)/%.2f×100%%）< %.0f%%，未达到区域价值成分门槛",
		rvc, fob, vom, fob, r.Threshold)
	return res
}
