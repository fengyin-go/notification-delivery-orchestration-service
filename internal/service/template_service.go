package service

import (
	"sort"
	"time"

	"notification/internal/model"
	"notification/pkg/idgen"
)

// CreateTemplate 创建通知模板。
func (s *Service) CreateTemplate(name, typ, content, description string, enabled bool) (*model.Template, error) {
	now := time.Now()
	t := &model.Template{
		ID:          idgen.Hex(),
		Name:        name,
		Type:        typ,
		Content:     content,
		Description: description,
		Enabled:     enabled,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := t.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateTemplate(t); err != nil {
		return nil, err
	}
	return t, nil
}

// GetTemplate 获取模板详情。
func (s *Service) GetTemplate(id string) (*model.Template, error) {
	return s.store.GetTemplate(id)
}

// ListTemplates 分页查询模板。
func (s *Service) ListTemplates(filter model.TemplateFilter, page, size int) ([]*model.Template, int, error) {
	all := s.store.ListTemplates()
	matched := make([]*model.Template, 0, len(all))
	for _, t := range all {
		if filter.Match(t) {
			matched = append(matched, t)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Template{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateTemplate 更新模板。
func (s *Service) UpdateTemplate(id, name, typ, content, description string, enabled bool) (*model.Template, error) {
	existing, err := s.store.GetTemplate(id)
	if err != nil {
		return nil, err
	}
	existing.Name = name
	existing.Type = typ
	existing.Content = content
	existing.Description = description
	existing.Enabled = enabled
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateTemplate(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteTemplate 删除模板。
func (s *Service) DeleteTemplate(id string) error {
	return s.store.DeleteTemplate(id)
}

// RenderTemplate 渲染模板内容。
func (s *Service) RenderTemplate(id string, vars map[string]string) (string, error) {
	tpl, err := s.store.GetTemplate(id)
	if err != nil {
		return "", err
	}
	return tpl.Render(vars), nil
}
