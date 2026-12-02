package service

import (
	"fmt"
	"strings"
	"time"

	"origin-service/internal/agreement"
	"origin-service/internal/origin"
)

// Service 原产地判定服务，编排全部已配置协定的评估。
type Service struct {
	agreements []*agreement.Agreement
	now        func() time.Time
}

// New 创建服务，载入协定注册表中的全部协定。
func New() *Service {
	return &Service{
		agreements: agreement.All(),
		now:        time.Now,
	}
}

// Determine 对一次申报执行全部协定判定。
func (s *Service) Determine(req *origin.ProductRequest) (*origin.DeterminationResponse, error) {
	if err := validate(req); err != nil {
		return nil, err
	}

	resp := &origin.DeterminationResponse{
		ProductName: req.ProductName,
		HSCode:      origin.NormalizeHS(req.HSCode),
		FOB:         req.FOB,
		Currency:    req.Currency,
		EvaluatedAt: s.now().UTC().Format(time.RFC3339),
	}

	for _, a := range s.agreements {
		r := a.Evaluate(req)
		resp.Results = append(resp.Results, r)
		if r.Qualifies {
			resp.QualifyingAgreements = append(resp.QualifyingAgreements, a.Code)
		}
	}
	return resp, nil
}

// validate 申报数据的基础校验，规则与具体协定无关。
func validate(req *origin.ProductRequest) error {
	if req == nil {
		return fmt.Errorf("请求体不能为空")
	}
	if strings.TrimSpace(req.ProductName) == "" {
		return fmt.Errorf("成品名称 product_name 不能为空")
	}
	hs := origin.NormalizeHS(req.HSCode)
	if len(hs) < 4 {
		return fmt.Errorf("成品税则号 hs_code 规范化后至少需要 4 位，当前 %q", req.HSCode)
	}
	if req.FOB <= 0 {
		return fmt.Errorf("成品离岸价 fob 必须大于 0，当前为 %v", req.FOB)
	}
	if len(req.Materials) == 0 {
		return fmt.Errorf("物料清单 materials 不能为空")
	}

	seen := map[string]bool{}
	for i, m := range req.Materials {
		label := m.ID
		if label == "" {
			label = fmt.Sprintf("第 %d 项料件", i+1)
		}
		if strings.TrimSpace(m.ID) == "" {
			return fmt.Errorf("%s：料件编号 id 不能为空", label)
		}
		if seen[m.ID] {
			return fmt.Errorf("料件编号 id=%s 重复", m.ID)
		}
		seen[m.ID] = true

		if len(origin.NormalizeHS(m.HSCode)) < 4 {
			return fmt.Errorf("%s：料件税则号 hs_code 规范化后至少需要 4 位，当前 %q", label, m.HSCode)
		}
		country := strings.ToUpper(strings.TrimSpace(m.OriginCountry))
		if len(country) != 2 {
			return fmt.Errorf("%s：来源国 origin_country 须为 ISO 两位国家代码，当前 %q", label, m.OriginCountry)
		}
		if m.Value < 0 {
			return fmt.Errorf("%s：料件价值 value 不能为负数", label)
		}
	}
	return nil
}
