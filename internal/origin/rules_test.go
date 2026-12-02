package origin

import "testing"

func TestNormalizeHS(t *testing.T) {
	cases := map[string]string{
		"6109.10":  "610910",
		" 610910 ": "610910",
		"ab.cd":    "ABCD",
	}
	for in, want := range cases {
		if got := NormalizeHS(in); got != want {
			t.Errorf("NormalizeHS(%q)=%q，期望 %q", in, got, want)
		}
	}
}

func TestHeadingAndChapter(t *testing.T) {
	h, err := Heading("610910")
	if err != nil || h != "6109" {
		t.Errorf("Heading 异常: %q, %v", h, err)
	}
	c, err := Chapter("610910")
	if err != nil || c != "61" {
		t.Errorf("Chapter 异常: %q, %v", c, err)
	}
	if _, err := Heading("61"); err == nil {
		t.Error("不足 4 位的税则号应返回错误")
	}
}

func TestIsMinimalOperation(t *testing.T) {
	if !IsMinimalOperation("pack") || !IsMinimalOperation(" LABEL ") {
		t.Error("微小加工代码匹配应大小写不敏感并去除空白")
	}
	if IsMinimalOperation("SEW") {
		t.Error("缝纫不属于微小加工")
	}
}

// newCtx 构造规则单元测试用的求值上下文。
func newCtx(productHS string, fob float64, mats ...MaterialAssessment) *EvalContext {
	normalized := NormalizeHS(productHS)
	heading, _ := Heading(normalized)
	chapter, _ := Chapter(normalized)
	return &EvalContext{
		Req:            &ProductRequest{FOB: fob},
		ProductHeading: heading,
		ProductChapter: chapter,
		Materials:      mats,
	}
}

func TestCTHRule(t *testing.T) {
	rule := CTHRule{}

	t.Run("非原产料件全部改变品目_通过", func(t *testing.T) {
		ctx := newCtx("610910", 100,
			MaterialAssessment{
				Material:    Material{ID: "M1", HSCode: "540262", OriginCountry: "US", Value: 10},
				Originating: false,
			},
			MaterialAssessment{
				Material:    Material{ID: "M2", HSCode: "610990", OriginCountry: "CN", Value: 5},
				Originating: true, // 原产料件不要求品目改变
			},
		)
		if !rule.Evaluate(ctx).Passed {
			t.Error("应通过 CTH")
		}
	})

	t.Run("非原产料件品目未改变_否决", func(t *testing.T) {
		ctx := newCtx("610910", 100,
			MaterialAssessment{
				Material:    Material{ID: "M1", HSCode: "6109.90", OriginCountry: "US", Value: 10},
				Originating: false,
			},
		)
		rr := rule.Evaluate(ctx)
		if rr.Passed {
			t.Error("同品目非原产料件应导致 CTH 失败")
		}
	})
}

func TestRVCRule(t *testing.T) {
	rule := RVCRule{Threshold: 40}
	ctx := newCtx("610910", 100,
		MaterialAssessment{
			Material:    Material{ID: "M1", Value: 30},
			Originating: false, // VOM=30 → RVC=70%
		},
		MaterialAssessment{
			Material:    Material{ID: "M2", Value: 20},
			Originating: true,
		},
	)
	rr := rule.Evaluate(ctx)
	if !rr.Passed || rr.Metrics["rvc_percent"] != 70.0 {
		t.Errorf("RVC 判定异常: %+v", rr)
	}

	// 阈值边界：恰好 40% 应通过
	ctxBoundary := newCtx("610910", 100,
		MaterialAssessment{Material: Material{ID: "M1", Value: 60}, Originating: false},
	)
	if !rule.Evaluate(ctxBoundary).Passed {
		t.Error("RVC 恰好等于阈值时应通过")
	}
}

func TestDeMinimisRule(t *testing.T) {
	rule := DeMinimisRule{Tolerance: 10}

	t.Run("同品目料件占比8%_容忍通过", func(t *testing.T) {
		ctx := newCtx("610910", 100,
			MaterialAssessment{Material: Material{ID: "M1", HSCode: "610990", Value: 8}, Originating: false},
			MaterialAssessment{Material: Material{ID: "M2", HSCode: "540262", Value: 80}, Originating: false},
		)
		rr := rule.Evaluate(ctx)
		if !rr.Passed || rr.Metrics["offending_percent"] != 8.0 {
			t.Errorf("de minimis 判定异常: %+v", rr)
		}
	})

	t.Run("同品目料件占比15%_超出容忍", func(t *testing.T) {
		ctx := newCtx("610910", 100,
			MaterialAssessment{Material: Material{ID: "M1", HSCode: "610990", Value: 15}, Originating: false},
		)
		if rule.Evaluate(ctx).Passed {
			t.Error("超出容忍比例应失败")
		}
	})
}

func TestMinimalProcessingRule(t *testing.T) {
	rule := MinimalProcessingRule{}

	t.Run("未申报工序_闸门放行", func(t *testing.T) {
		ctx := newCtx("610910", 100)
		if !rule.Evaluate(ctx).Passed {
			t.Error("无工序申报时闸门应放行")
		}
	})

	t.Run("全部微小加工_否决", func(t *testing.T) {
		ctx := newCtx("610910", 100)
		ctx.Req.Processes = []string{"PACK", "LABEL"}
		if rule.Evaluate(ctx).Passed {
			t.Error("全部为微小加工时应否决")
		}
	})

	t.Run("含实质性加工_通过", func(t *testing.T) {
		ctx := newCtx("610910", 100)
		ctx.Req.Processes = []string{"PACK", "SEW"}
		if !rule.Evaluate(ctx).Passed {
			t.Error("存在实质性工序时应通过")
		}
	})
}
