package arara

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// TemplatesService handles the /v1/templates resource.
type TemplatesService struct {
	client *Client
}

// TemplateButton describes a template button.
type TemplateButton struct {
	Type        string         `json:"type"`
	Text        string         `json:"text"`
	URL         string         `json:"url,omitempty"`
	Phone       string         `json:"phone,omitempty"`
	ExtraConfig map[string]any `json:"extraConfig,omitempty"`
	// FlowID is the form a FLOW button opens.
	FlowID string `json:"flowId,omitempty"`
}

// TemplateCarouselCard is one card of a carousel template (2 to 10 cards, up to 2 buttons each).
type TemplateCarouselCard struct {
	MediaURL string           `json:"mediaUrl"`
	Body     string           `json:"body"`
	Buttons  []TemplateButton `json:"buttons,omitempty"`
}

// TemplateNumber is a number of the account a template can be sent from.
type TemplateNumber struct {
	ID          string `json:"id"`
	PhoneNumber string `json:"phoneNumber"`
	Label       string `json:"label"`
	IsDefault   bool   `json:"isDefault"`
}

// CreateTemplateRequest is the payload for creating a template.
type CreateTemplateRequest struct {
	Name             string           `json:"name"`
	Category         string           `json:"category"`
	Language         string           `json:"language,omitempty"`
	Body             string           `json:"body"`
	Header           string           `json:"header,omitempty"`
	HeaderType       string           `json:"headerType,omitempty"`
	Footer           string           `json:"footer,omitempty"`
	Buttons          []TemplateButton `json:"buttons,omitempty"`
	Samples          map[string]any   `json:"samples,omitempty"`
	VariableExamples []string         `json:"variableExamples,omitempty"`

	CarouselCards []TemplateCarouselCard `json:"carouselCards,omitempty"`
	// NumberID is the number whose WhatsApp account the template is created in.
	NumberID string `json:"numberId,omitempty"`
}

// Template is a WhatsApp message template, mirroring the API's TemplateResponse.
type Template struct {
	ID                  string            `json:"id"`
	Name                string            `json:"name"`
	FormattedName       string            `json:"formattedName"`
	Category            string            `json:"category"`
	OriginalCategory    *string           `json:"originalCategory"`
	Language            string            `json:"language"`
	ProviderName        string            `json:"providerName"`
	ProviderTemplateID  string            `json:"providerTemplateId"`
	ProviderStatus      string            `json:"providerStatus"`
	RejectionReason     *string           `json:"rejectionReason"`
	AvailableForSending bool              `json:"availableForSending"`
	UnavailableReason   *string           `json:"unavailableReason"`
	BodyPreview         *string           `json:"bodyPreview"`
	StructureJSON       json.RawMessage   `json:"structureJson"`
	UsageGuide          map[string]any    `json:"usageGuide"`
	VariablesSchema     map[string]string `json:"variablesSchema"`
	CreatedAt           string            `json:"createdAt"`
	UpdatedAt           *string           `json:"updatedAt"`

	WabaID  *string          `json:"wabaId"`
	Numbers []TemplateNumber `json:"numbers"`
}

// TemplateResponse is the response for a created template.
type TemplateResponse struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Category       string `json:"category"`
	ProviderStatus string `json:"providerStatus"`
}

// TemplateStatus reports the provider approval status of a template.
type TemplateStatus struct {
	Status          string  `json:"status"`
	RejectionReason *string `json:"rejectionReason"`
	Category        *string `json:"category"`
}

// TemplateAnalyticsSummary is the analytics of one template in a period. Rates are formatted text.
type TemplateAnalyticsSummary struct {
	TemplateName string `json:"templateName"`
	Period       string `json:"period"`
	Sent         int    `json:"sent"`
	Delivered    int    `json:"delivered"`
	Read         int    `json:"read"`
	Failed       int    `json:"failed"`
	DeliveryRate string `json:"deliveryRate"`
	ReadRate     string `json:"readRate"`
}

// TemplateListParams are the optional filters for listing templates.
type TemplateListParams struct {
	Name   string
	Status string
	Page   int
	Size   int
}

const (
	templatesBase            = "/v1/templates"
	defaultTemplatesPageSize = 50
	defaultAnalyticsPeriod   = "30d"
)

// List lists templates, paginated. GET /v1/templates
func (s *TemplatesService) List(ctx context.Context, params TemplateListParams) (*Paginated[Template], error) {
	q := PageParams{Page: params.Page, Size: params.Size}.values(defaultTemplatesPageSize)
	if params.Name != "" {
		q.Set("name", params.Name)
	}
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	var out Paginated[Template]
	err := s.client.do(ctx, request{method: http.MethodGet, path: templatesBase, query: q}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// FindByName returns the first template on the first page whose name matches exactly, using
// List with the name filter. It returns a 404 NOT_FOUND *APIError when there is no match.
func (s *TemplatesService) FindByName(ctx context.Context, name string) (*Template, error) {
	page, err := s.List(ctx, TemplateListParams{Name: name})
	if err != nil {
		return nil, err
	}
	for i := range page.Data {
		if page.Data[i].Name == name {
			return &page.Data[i], nil
		}
	}
	return nil, &APIError{StatusCode: http.StatusNotFound, Code: "NOT_FOUND", Message: "template not found: " + name}
}

// Create creates a new template for Meta approval. POST /v1/templates
func (s *TemplatesService) Create(ctx context.Context, req *CreateTemplateRequest) (*TemplateResponse, error) {
	var out TemplateResponse
	err := s.client.do(ctx, request{method: http.MethodPost, path: templatesBase, body: req}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Get retrieves a template by id (UUID). GET /v1/templates/{id}
func (s *TemplatesService) Get(ctx context.Context, id string) (*Template, error) {
	var out Template
	err := s.client.do(ctx, request{method: http.MethodGet, path: templatePath(id)}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetStatus retrieves a template's provider status by id (UUID). GET /v1/templates/{id}/status
func (s *TemplatesService) GetStatus(ctx context.Context, id string) (*TemplateStatus, error) {
	var out TemplateStatus
	err := s.client.do(ctx, request{method: http.MethodGet, path: templatePath(id) + "/status"}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a template by id (UUID). DELETE /v1/templates/{id}
func (s *TemplatesService) Delete(ctx context.Context, id string) error {
	return s.client.do(ctx, request{method: http.MethodDelete, path: templatePath(id)}, nil)
}

// ListAnalytics returns the analytics of every template. GET /v1/templates/analytics
// Period is 7d, 30d or 90d and defaults to "30d".
func (s *TemplatesService) ListAnalytics(ctx context.Context, period string) ([]TemplateAnalyticsSummary, error) {
	var out []TemplateAnalyticsSummary
	err := s.client.do(ctx, request{method: http.MethodGet, path: templatesBase + "/analytics", query: periodQuery(period)}, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Analytics returns the same list as ListAnalytics under the "data" key.
//
// Deprecated: use ListAnalytics, which is typed.
func (s *TemplatesService) Analytics(ctx context.Context, period string) (map[string]any, error) {
	var out []any
	err := s.client.do(ctx, request{method: http.MethodGet, path: templatesBase + "/analytics", query: periodQuery(period)}, &out)
	if err != nil {
		return nil, err
	}
	return map[string]any{"data": out}, nil
}

// TemplateAnalytics returns analytics for one template by id (UUID). GET /v1/templates/{id}/analytics
func (s *TemplatesService) TemplateAnalytics(ctx context.Context, id, period string) (map[string]any, error) {
	var out map[string]any
	err := s.client.do(ctx, request{method: http.MethodGet, path: templatePath(id) + "/analytics", query: periodQuery(period)}, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func periodQuery(period string) url.Values {
	if period == "" {
		period = defaultAnalyticsPeriod
	}
	return url.Values{"period": {period}}
}

func templatePath(id string) string {
	return templatesBase + "/" + url.PathEscape(id)
}
