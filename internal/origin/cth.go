package origin

import (
	"fmt"
	"strings"
)

// CTHRule 税则归类改变规则：Change in Tariff Heading（品目改变，HS 前 4 位变化）。
//
// 规则要求：每一项【非原产】料件的品目号，都必须与成品品目号不同。
// 原产料件（国产或协定成员国累积料件）不做归类改变要求。
// 料件税则号不足 4 位无法核验的，按不满足处理。
type CTHRule struct{}

func (CTHRule) Code() string { return "CTH" }
func (CTHRule) Name() string { return "品目改变（CTH）" }

func (r CTHRule) Evaluate(ctx *EvalContext) RuleResult {
	res := RuleResult{
		RuleCode: r.Code(),
		RuleName: r.Name(),
		Metrics:  map[string]any{},
	}

	var offenders, changed []string
	for _, m := range ctx.Materials {
		if m.Originating {
			// 原产料件无需发生归类改变
			continue
		}
		h, err := Heading(NormalizeHS(m.HSCode))
		if err != nil {
			offenders = append(offenders, fmt.Sprintf("%s(税则号无效)", m.ID))
			continue
		}
		if h == ctx.ProductHeading {
			offenders = append(offenders, fmt.Sprintf("%s(品目 %s 未改变)", m.ID, h))
		} else {
			changed = append(changed, m.ID)
		}
	}

	res.Metrics["product_heading"] = ctx.ProductHeading
	res.Metrics["non_originating_heading_changed"] = changed

	if len(offenders) == 0 {
		res.Passed = true
		res.Detail = fmt.Sprintf("全部非原产料件的品目均不同于成品品目 %s，满足品目改变要求", ctx.ProductHeading)
		return res
	}

	res.Passed = false
	res.Detail = "以下非原产料件未发生品目改变：" + strings.Join(offenders, "、")
	return res
}
