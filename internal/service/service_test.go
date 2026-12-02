package service_test

import (
	"testing"

	"origin-service/internal/origin"
	"origin-service/internal/service"
)

// findResult 从判定响应中取出指定协定的结论。
func findResult(t *testing.T, resp *origin.DeterminationResponse, code string) origin.AgreementResult {
	t.Helper()
	for _, r := range resp.Results {
		if r.AgreementCode == code {
			return r
		}
	}
	t.Fatalf("响应中缺少协定 %s，实际有 %d 条", code, len(resp.Results))
	return origin.AgreementResult{}
}

func TestDetermine(t *testing.T) {
	svc := service.New()

	tests := []struct {
		name string
		req  *origin.ProductRequest
		// want: 协定代码 -> 是否预期具备原产资格
		want map[string]bool
		// wantQualified 最终可享受优惠的协定集合
		wantQualified []string
	}{
		{
			name: "东盟料件累积_RVC达标_三个协定全部通过",
			req: &origin.ProductRequest{
				ProductName: "棉质针织T恤",
				HSCode:      "6109.10",
				FOB:         100,
				Currency:    "USD",
				Materials: []origin.Material{
					{ID: "M1", Name: "棉布", HSCode: "5208.31", OriginCountry: "VN", Value: 40},
					{ID: "M2", Name: "缝纫线", HSCode: "5402.62", OriginCountry: "US", Value: 15},
					{ID: "M3", Name: "纽扣", HSCode: "9606.22", OriginCountry: "CN", Value: 5},
				},
				Processes: []string{"CUT", "SEW"},
			},
			// VOM 只有美国缝纫线 15：RVC=(100-15)/100=85%
			// 非原产料件品目 5402 与成品 6109 不同，CTH 也满足
			want: map[string]bool{
				"ACFTA":  true,
				"RCEP":   true,
				"CSSFTA": true,
			},
			wantQualified: []string{"ACFTA", "RCEP", "CSSFTA"},
		},
		{
			name: "同品目非原产料件_CTH失败但RVC达标_中瑞被否",
			req: &origin.ProductRequest{
				ProductName: "针织成衣",
				HSCode:      "610910",
				FOB:         100,
				Materials: []origin.Material{
					{ID: "M1", Name: "美国针织面料", HSCode: "610990", OriginCountry: "US", Value: 30},
					{ID: "M2", Name: "国产辅料", HSCode: "960622", OriginCountry: "CN", Value: 10},
				},
				Processes: []string{"SEW"},
			},
			// VOM=30，RVC=70% 达标；但 M1 品目 6109 未改变，CTH 失败
			want: map[string]bool{
				"ACFTA":  true,  // 纯 RVC，通过
				"RCEP":   true,  // RVC 路径通过
				"CSSFTA": false, // 只认 CTH，否决
			},
			wantQualified: []string{"ACFTA", "RCEP"},
		},
		{
			name: "微小含量容忍拯救RCEP_CTH与RVC均不达标",
			req: &origin.ProductRequest{
				ProductName: "混纺T恤",
				HSCode:      "610910",
				FOB:         100,
				Materials: []origin.Material{
					{ID: "M1", Name: "同品目小额美国料件", HSCode: "610990", OriginCountry: "US", Value: 8},
					{ID: "M2", Name: "大额美国面料", HSCode: "540262", OriginCountry: "US", Value: 80},
				},
				Processes: []string{"CUT", "SEW"},
			},
			// VOM=88，RVC=12% 不达标；同品目料件仅占 FOB 8% ≤10%，de minimis 通过
			want: map[string]bool{
				"ACFTA":  false,
				"RCEP":   true,
				"CSSFTA": false,
			},
			wantQualified: []string{"RCEP"},
		},
		{
			name: "微小含量超容忍_所有协定均否决",
			req: &origin.ProductRequest{
				ProductName: "混纺T恤",
				HSCode:      "610910",
				FOB:         100,
				Materials: []origin.Material{
					{ID: "M1", Name: "同品目美国料件", HSCode: "610990", OriginCountry: "US", Value: 15},
					{ID: "M2", Name: "美国面料", HSCode: "540262", OriginCountry: "US", Value: 80},
				},
				Processes: []string{"CUT", "SEW"},
			},
			// 同品目占 15% > 10%；RVC=(100-95)/100=5%
			want: map[string]bool{
				"ACFTA":  false,
				"RCEP":   false,
				"CSSFTA": false,
			},
			wantQualified: nil,
		},
		{
			name: "全部工序为微小加工_闸门直接否决",
			req: &origin.ProductRequest{
				ProductName: "分装茶叶",
				HSCode:      "090230",
				FOB:         100,
				Materials: []origin.Material{
					{ID: "M1", Name: "印度散装茶叶", HSCode: "090210", OriginCountry: "IN", Value: 60},
				},
				Processes: []string{"PACK", "LABEL", "SPLIT"},
			},
			want: map[string]bool{
				"ACFTA":  false,
				"RCEP":   false,
				"CSSFTA": false,
			},
			wantQualified: nil,
		},
		{
			name: "不申报工序_闸门不触发按实质规则判定",
			req: &origin.ProductRequest{
				ProductName: "针织成衣",
				HSCode:      "610910",
				FOB:         100,
				Materials: []origin.Material{
					{ID: "M1", Name: "越南面料", HSCode: "600632", OriginCountry: "VN", Value: 40},
					{ID: "M2", Name: "美国拉链", HSCode: "960719", OriginCountry: "US", Value: 10},
				},
			},
			// VOM=10，RVC=90%；非原产料件品目 9607 不同于 6109，CTH 满足
			want: map[string]bool{
				"ACFTA":  true,
				"RCEP":   true,
				"CSSFTA": true,
			},
			wantQualified: []string{"ACFTA", "RCEP", "CSSFTA"},
		},
		{
			name: "非成员国高价值料件_RVC不足_ACFTA否决",
			req: &origin.ProductRequest{
				ProductName: "电子组件",
				HSCode:      "854231",
				FOB:         100,
				Materials: []origin.Material{
					{ID: "M1", Name: "美国芯片", HSCode: "854231", OriginCountry: "US", Value: 70},
					{ID: "M2", Name: "国产基板", HSCode: "853400", OriginCountry: "CN", Value: 10},
				},
				Processes: []string{"SMT"},
			},
			// VOM=70，RVC=30% <40%；M1 同品目 CTH 也失败；de minimis 70% 远超 10%
			want: map[string]bool{
				"ACFTA":  false,
				"RCEP":   false,
				"CSSFTA": false,
			},
			wantQualified: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := svc.Determine(tt.req)
			if err != nil {
				t.Fatalf("判定返回错误: %v", err)
			}
			if len(resp.Results) != 3 {
				t.Fatalf("应返回 3 个协定的结论，实际 %d 个", len(resp.Results))
			}
			for code, wantQualify := range tt.want {
				r := findResult(t, resp, code)
				if r.Qualifies != wantQualify {
					t.Errorf("协定 %s Qualifies=%v，期望 %v；理由: %s",
						code, r.Qualifies, wantQualify, r.Reason)
				}
			}
			if !sameSet(resp.QualifyingAgreements, tt.wantQualified) {
				t.Errorf("QualifyingAgreements=%v，期望 %v",
					resp.QualifyingAgreements, tt.wantQualified)
			}
		})
	}
}

func TestCumulationDetails(t *testing.T) {
	svc := service.New()
	resp, err := svc.Determine(&origin.ProductRequest{
		ProductName: "棉质针织T恤",
		HSCode:      "6109.10",
		FOB:         100,
		Materials: []origin.Material{
			{ID: "M1", Name: "越南棉布", HSCode: "520831", OriginCountry: "VN", Value: 40},
			{ID: "M2", Name: "瑞士纽扣", HSCode: "960622", OriginCountry: "CH", Value: 5},
			{ID: "M3", Name: "美国缝纫线", HSCode: "540262", OriginCountry: "US", Value: 10},
		},
		Processes: []string{"SEW"},
	})
	if err != nil {
		t.Fatalf("判定返回错误: %v", err)
	}

	acfta := findResult(t, resp, "ACFTA")
	// ACFTA 下：VN 累积、CH/US 非原产
	if !acfta.CumulationApplied || !sameSet(acfta.CumulationMembers, []string{"VN"}) {
		t.Errorf("ACFTA 累积标记异常: applied=%v members=%v",
			acfta.CumulationApplied, acfta.CumulationMembers)
	}
	for _, m := range acfta.Materials {
		switch m.ID {
		case "M1":
			if !m.Originating {
				t.Errorf("M1 越南料件在 ACFTA 下应视为原产")
			}
		case "M2", "M3":
			if m.Originating {
				t.Errorf("%s 非 ACFTA 成员国料件不应视为原产", m.ID)
			}
		}
	}

	cssfta := findResult(t, resp, "CSSFTA")
	// 中瑞协定下：CH 累积、VN 变成非原产
	if !cssfta.CumulationApplied || !sameSet(cssfta.CumulationMembers, []string{"CH"}) {
		t.Errorf("CSSFTA 累积标记异常: applied=%v members=%v",
			cssfta.CumulationApplied, cssfta.CumulationMembers)
	}

	rcep := findResult(t, resp, "RCEP")
	// RCEP 下 VN 累积；CH/US 非原产
	if !sameSet(rcep.CumulationMembers, []string{"VN"}) {
		t.Errorf("RCEP 累积成员异常: %v", rcep.CumulationMembers)
	}
}

func TestRVCMetrics(t *testing.T) {
	svc := service.New()
	resp, err := svc.Determine(&origin.ProductRequest{
		ProductName: "测试成品",
		HSCode:      "610910",
		FOB:         200,
		Materials: []origin.Material{
			{ID: "M1", Name: "美国料件", HSCode: "540262", OriginCountry: "US", Value: 50},
			{ID: "M2", Name: "国产料件", HSCode: "960622", OriginCountry: "CN", Value: 30},
		},
		Processes: []string{"SEW"},
	})
	if err != nil {
		t.Fatalf("判定返回错误: %v", err)
	}
	acfta := findResult(t, resp, "ACFTA")
	for _, rr := range acfta.Rules {
		if rr.RuleCode == "RVC" {
			if rr.Metrics["rvc_percent"] != 75.0 { // (200-50)/200
				t.Errorf("RVC 指标异常: %v", rr.Metrics)
			}
			if rr.Metrics["vom"] != 50.0 {
				t.Errorf("VOM 指标异常: %v", rr.Metrics)
			}
			return
		}
	}
	t.Fatal("ACFTA 结果中未找到 RVC 规则")
}

func TestValidationErrors(t *testing.T) {
	svc := service.New()
	base := func() *origin.ProductRequest {
		return &origin.ProductRequest{
			ProductName: "成品",
			HSCode:      "610910",
			FOB:         100,
			Materials: []origin.Material{
				{ID: "M1", Name: "料件", HSCode: "540262", OriginCountry: "US", Value: 10},
			},
		}
	}

	t.Run("FOB非正数", func(t *testing.T) {
		req := base()
		req.FOB = 0
		if _, err := svc.Determine(req); err == nil {
			t.Error("FOB=0 应返回校验错误")
		}
	})
	t.Run("物料清单为空", func(t *testing.T) {
		req := base()
		req.Materials = nil
		if _, err := svc.Determine(req); err == nil {
			t.Error("空物料清单应返回校验错误")
		}
	})
	t.Run("国家代码非两位", func(t *testing.T) {
		req := base()
		req.Materials[0].OriginCountry = "USA"
		if _, err := svc.Determine(req); err == nil {
			t.Error("非法国家代码应返回校验错误")
		}
	})
	t.Run("料件ID重复", func(t *testing.T) {
		req := base()
		req.Materials = append(req.Materials, origin.Material{
			ID: "M1", Name: "重复", HSCode: "960622", OriginCountry: "CN", Value: 1,
		})
		if _, err := svc.Determine(req); err == nil {
			t.Error("重复料件 ID 应返回校验错误")
		}
	})
	t.Run("成品税则号过短", func(t *testing.T) {
		req := base()
		req.HSCode = "61"
		if _, err := svc.Determine(req); err == nil {
			t.Error("过短税则号应返回校验错误")
		}
	})
	t.Run("料件负价值", func(t *testing.T) {
		req := base()
		req.Materials[0].Value = -1
		if _, err := svc.Determine(req); err == nil {
			t.Error("负价值料件应返回校验错误")
		}
	})
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	m := map[string]int{}
	for _, s := range a {
		m[s]++
	}
	for _, s := range b {
		if m[s] == 0 {
			return false
		}
		m[s]--
	}
	return true
}
