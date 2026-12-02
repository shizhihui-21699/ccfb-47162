package origin

import "strings"

// MinimalOperations 不能赋予货物原产资格的微小加工/操作清单（简化版）。
// 对应各协定"微小加工或处理"条款（如 RCEP 第 3.7 条），
// 清单内容在各协定中高度一致，这里抽取为公共定义。
var MinimalOperations = map[string]string{
	"PACK":  "包装、重新包装或换装容器",
	"LABEL": "贴标、加贴或更换标志及标签",
	"SPLIT": "货物的拆分或分装",
	"SORT":  "分拣、筛选、分类、挑选",
	"STORE": "储存、仓储等保持货物良好状态的操作",
}

// IsMinimalOperation 判断某工序代码是否属于微小加工。
func IsMinimalOperation(code string) bool {
	_, ok := MinimalOperations[strings.ToUpper(strings.TrimSpace(code))]
	return ok
}

// MinimalProcessingRule 微小加工门槛（判定顺序中的第一道闸门）。
//
// 规则：
//   - 企业未申报任何工序时，不触发本规则（无法判定，交由实质性改变规则处理）；
//   - 申报的全部工序都落在微小加工清单内时，判定不通过；
//   - 只要存在一道清单外工序，即视为经过实质性加工，判定通过。
type MinimalProcessingRule struct{}

func (MinimalProcessingRule) Code() string { return "MINIMAL_OPS" }
func (MinimalProcessingRule) Name() string { return "微小加工门槛" }

func (r MinimalProcessingRule) Evaluate(ctx *EvalContext) RuleResult {
	res := RuleResult{RuleCode: r.Code(), RuleName: r.Name()}

	if len(ctx.Req.Processes) == 0 {
		res.Passed = true
		res.Detail = "未申报加工工序，微小加工门槛不触发"
		return res
	}

	var minimal, substantive []string
	for _, p := range ctx.Req.Processes {
		code := strings.ToUpper(strings.TrimSpace(p))
		if IsMinimalOperation(code) {
			minimal = append(minimal, code)
		} else {
			substantive = append(substantive, code)
		}
	}

	if len(substantive) > 0 {
		res.Passed = true
		res.Detail = "申报工序中存在清单外的实质性加工：" + strings.Join(substantive, "、")
		return res
	}

	res.Passed = false
	res.Detail = "申报工序全部属于微小加工（" + strings.Join(minimal, "、") +
		"），微小加工不能赋予原产资格"
	return res
}
