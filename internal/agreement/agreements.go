package agreement

import "origin-service/internal/origin"

func memberSet(codes ...string) map[string]bool {
	m := make(map[string]bool, len(codes))
	for _, c := range codes {
		m[c] = true
	}
	return m
}

func init() {
	// ---------------------------------------------------------------------------
	// 1. 中国—东盟自贸协定（ACFTA）—— 纯 RVC 型
	//    简化规则：微小加工闸门 + RVC ≥ 40%（扣减法）
	//    特点：成员国范围为东盟十国 + 中国，区域内料件全额累积
	// ---------------------------------------------------------------------------
	register(&Agreement{
		Code: "ACFTA",
		Name: "中国—东盟自贸协定",
		Members: memberSet(
			"CN",
			"BN", // 文莱
			"KH", // 柬埔寨
			"ID", // 印度尼西亚
			"LA", // 老挝
			"MY", // 马来西亚
			"MM", // 缅甸
			"PH", // 菲律宾
			"SG", // 新加坡
			"TH", // 泰国
			"VN", // 越南
		),
		Rules: []origin.Rule{
			origin.MinimalProcessingRule{},
			origin.RVCRule{Threshold: 40},
		},
	})

	// ---------------------------------------------------------------------------
	// 2. 区域全面经济伙伴关系协定（RCEP）—— 混合型
	//    简化规则：微小加工闸门 +（CTH 或 RVC ≥ 40%）+ 微小含量容忍（10%）
	//    特点：成员国最多、累积范围最大；de minimis 是对 CTH 的兜底放宽，
	//    因此本简化模型将"CTH 通过"或"de minimis 通过"视为归类改变路径成立。
	// ---------------------------------------------------------------------------
	register(&Agreement{
		Code: "RCEP",
		Name: "区域全面经济伙伴关系协定（RCEP）",
		Members: memberSet(
			"CN",
			"JP", // 日本
			"KR", // 韩国
			"AU", // 澳大利亚
			"NZ", // 新西兰
			"BN", "KH", "ID", "LA", "MY", "MM", "PH", "SG", "TH", "VN",
		),
		Rules: []origin.Rule{
			origin.MinimalProcessingRule{},
			origin.CTHRule{},
			origin.DeMinimisRule{Tolerance: 10},
			origin.RVCRule{Threshold: 40},
		},
		// DE_MINIMIS 是 CTH 的放宽：仅当 CTH 失败时兜底，单独通过不算达标
		RelaxationRules: map[string]bool{"DE_MINIMIS": true},
	})

	// ---------------------------------------------------------------------------
	// 3. 中国—瑞士自贸协定（CSSFTA）—— 纯税则归类改变型
	//    简化规则：微小加工闸门 + CTH（品目改变）
	//    特点：双边协定，累积仅在中瑞之间；只看归类改变，不计算价值成分
	// ---------------------------------------------------------------------------
	register(&Agreement{
		Code:    "CSSFTA",
		Name:    "中国—瑞士自贸协定",
		Members: memberSet("CN", "CH"),
		Rules: []origin.Rule{
			origin.MinimalProcessingRule{},
			origin.CTHRule{},
		},
	})
}
