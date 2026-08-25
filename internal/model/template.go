package model

import (
	"regexp"
	"strings"
	"time"
)

var placeholderRe = regexp.MustCompile(`\{\{(\w+)\}\}`)

// Template 通知模板实体。
type Template struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Content     string    `json:"content"`
	Description string    `json:"description"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate 校验模板字段。
func (t *Template) Validate() error {
	t.Name = strings.TrimSpace(t.Name)
	t.Type = strings.TrimSpace(t.Type)
	t.Content = strings.TrimSpace(t.Content)
	t.Description = strings.TrimSpace(t.Description)
	if t.Name == "" {
		return NewValidationError("name", "模板名称不能为空")
	}
	if t.Content == "" {
		return NewValidationError("content", "模板内容不能为空")
	}
	if t.Type == "" {
		t.Type = ChannelEmail
	}
	return nil
}

// Render 使用占位符变量渲染模板内容。
func (t *Template) Render(vars map[string]string) string {
	return placeholderRe.ReplaceAllStringFunc(t.Content, func(m string) string {
		key := m[2 : len(m)-2]
		if v, ok := vars[key]; ok {
			return v
		}
		return m
	})
}

// Placeholders 提取模板中的占位符列表（去重）。
func (t *Template) Placeholders() []string {
	seen := make(map[string]bool)
	out := make([]string, 0)
	for _, m := range placeholderRe.FindAllStringSubmatch(t.Content, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}

// TemplateFilter 模板筛选条件。
type TemplateFilter struct {
	Type    string
	Keyword string
}

// Match 判断模板是否命中筛选条件。
func (f TemplateFilter) Match(t *Template) bool {
	if f.Type != "" && t.Type != f.Type {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(t.Name), k) &&
			!strings.Contains(strings.ToLower(t.Content), k) {
			return false
		}
	}
	return true
}
