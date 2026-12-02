package agreement

import (
	"fmt"
	"sort"
	"strings"

	"origin-service/internal/origin"
)

// Agreement 一个自贸协定的简化判定配置。
type Agreement struct {
	// Code 协定代码
	Code string
	// Name 协定中文名称
	Name string
	// Members 协定成员国（地区）ISO 两位代码集合，含中国 CN
	Members map[string]bool
	// Rules 规则链：
	//   1) 第一条固定为微小加工门槛，不通过即整体否决（short-circuit）；
	//   2) 其余实质性规则之间为"或"关系，任一通过即符合原产资格；
	//   3) RelaxationRules 中的规则（如 de minimis）是对 CTH 的放宽，
	//      单独通过不构成达标，仅在 CTH 失败时作为归类改变路径的兜底。
	Rules []origin.Rule
	// RelaxationRules 放宽规则代码集合（如 DE_MINIMIS），不参与独立达标判定
	RelaxationRules map[string]bool
}

// 累积规则中，中国国产料件始终视为原产。
const homeCountry = "CN"

// Evaluate 在该协定下评估一次成品申报。
func (a *Agreement) Evaluate(req *origin.ProductRequest) origin.AgreementResult {
	result := origin.AgreementResult{
		AgreementCode: a.Code,
		AgreementName: a.Name,
	}

	normalized := origin.NormalizeHS(req.HSCode)
	productHeading, err := origin.Heading(normalized)
	if err != nil {
		result.Qualifies = false
		result.Reason = "成品税则号无效：" + err.Error()
		return result
	}
	productChapter, _ := origin.Chapter(normalized)

	// 第一步：料件级原产属性评估（适用成员国累积）
	cumulationSet := map[string]bool{}
	ctx := &origin.EvalContext{
		Req:            req,
		ProductHeading: productHeading,
		ProductChapter: productChapter,
	}

	for _, m := range req.Materials {
		assessed := origin.MaterialAssessment{Material: m}
		country := strings.ToUpper(strings.TrimSpace(m.OriginCountry))
		assessed.OriginCountry = country

		switch {
		case country == homeCountry:
			assessed.Originating = true
			assessed.Reason = "国产料件（CN），视为原产"
		case a.Members[country]:
			assessed.Originating = true
			assessed.Reason = fmt.Sprintf("%s 为 %s 成员国，适用累积规则，视为原产", country, a.Code)
			cumulationSet[country] = true
		default:
			assessed.Originating = false
			assessed.Reason = fmt.Sprintf("%s 非 %s 成员国，为非原产料件，计入 VOM", country, a.Code)
		}
		ctx.Materials = append(ctx.Materials, assessed)
	}
	result.Materials = ctx.Materials
	result.CumulationApplied = len(cumulationSet) > 0
	for c := range cumulationSet {
		result.CumulationMembers = append(result.CumulationMembers, c)
	}
	sort.Strings(result.CumulationMembers)

	// 第二步：规则链求值。
	// 微小加工门槛为闸门规则；实质性规则为"或"关系；
	// 放宽规则（de minimis）不单独构成达标，只用于拯救 CTH 路径。
	var (
		substantivePassed, substantiveEvaluated bool
		cthPassed, deMinimisPassed              bool
		cthSeen, deMinimisSeen                  bool
	)
	for i, rule := range a.Rules {
		rr := rule.Evaluate(ctx)
		result.Rules = append(result.Rules, rr)

		if i == 0 && rule.Code() == "MINIMAL_OPS" && !rr.Passed {
			// 闸门未通过：直接否决，无需继续求值
			result.Qualifies = false
			result.Reason = "未通过微小加工门槛：" + rr.Detail
			return result
		}
		if rule.Code() == "MINIMAL_OPS" {
			continue
		}

		switch rule.Code() {
		case "CTH":
			cthSeen, cthPassed = true, rr.Passed
		case "DE_MINIMIS":
			deMinimisSeen, deMinimisPassed = true, rr.Passed
		}

		// 放宽规则不参与独立达标判定
		if a.RelaxationRules[rule.Code()] {
			continue
		}
		substantiveEvaluated = true
		if rr.Passed {
			substantivePassed = true
		}
	}

	// CTH 路径兜底：CTH 本身失败，但微小含量容忍通过
	if cthSeen && !cthPassed && deMinimisSeen && deMinimisPassed {
		substantivePassed = true
	}

	result.Qualifies = substantivePassed
	if substantivePassed {
		result.Reason = fmt.Sprintf("符合 %s 项下原产地标准，可享受优惠关税", a.Name)
	} else if substantiveEvaluated {
		result.Reason = fmt.Sprintf("不满足 %s 项下任一实质性改变规则（%s），不能享受优惠关税",
			a.Name, a.substantiveRuleNames())
	} else {
		result.Reason = "协定未配置实质性改变规则"
	}
	return result
}

func (a *Agreement) substantiveRuleNames() string {
	var names []string
	for _, r := range a.Rules {
		if r.Code() == "MINIMAL_OPS" {
			continue
		}
		names = append(names, r.Name())
	}
	return strings.Join(names, " 或 ")
}

// registry 已配置的自贸协定集合。
var registry = map[string]*Agreement{}

func register(a *Agreement) {
	registry[a.Code] = a
}

// All 返回全部已配置协定，顺序固定（按注册顺序）。
func All() []*Agreement {
	// 显式顺序，保证输出稳定
	order := []string{"ACFTA", "RCEP", "CSSFTA"}
	out := make([]*Agreement, 0, len(order))
	for _, code := range order {
		if a, ok := registry[code]; ok {
			out = append(out, a)
		}
	}
	return out
}

// Get 按代码获取协定。
func Get(code string) (*Agreement, bool) {
	a, ok := registry[code]
	return a, ok
}
