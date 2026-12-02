package billing

import (
	"context"
	"crypto/md5" //nolint:gosec // PayHere protocol mandates MD5 md5sig verification
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/entitlements"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

var (
	ErrPlanNotFound   = errors.New("plan not found")
	ErrInvalidSig     = errors.New("invalid payhere md5sig")
	ErrOrderMismatch  = errors.New("payment amount or currency mismatch")
	ErrInvalidCode    = errors.New("invalid or expired concession code")
)

// Plan represents a purchasable session package or subscription (LKR int64 cents).
type Plan struct {
	ID         uuid.UUID
	Kind       string // "single", "package", "subscription"
	Credits    int
	PriceCents int64
	Currency   string
	Tier       string // "associate", "senior", "consultant"
	Active     bool
}

// Order represents a checkout order.
type Order struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	PlanID         uuid.UUID
	AmountCents    int64
	Currency       string
	PayHereOrderID string
	Status         string // "pending", "paid", "failed", "cancelled", "refunded"
	CreatedAt      time.Time
}

// ConcessionCode represents an admin-issued discount code (MW-PAY-07).
type ConcessionCode struct {
	Code          string
	DiscountType  string // "percent" or "fixed_cents"
	DiscountValue int64
	MaxUses       int
	UsedCount     int
	ExpiresAt     *time.Time
}

// Service implements plans, PayHere checkout signing, idempotent webhook, and discreet invoices.
type Service struct {
	mu             sync.Mutex
	plans          map[uuid.UUID]Plan
	orders         map[string]Order
	events         map[string]bool
	codes          map[string]ConcessionCode
	credits        *entitlements.Service
	audit          *audit.Writer
	merchantID     string
	merchantSecret string
	payhereURL     string
	nowFunc        func() time.Time
}

// NewService constructs a billing Service with default Sri Lanka LKR tier plans (MW-PAY-01).
// TODO(MW-Q-06): Confirm final LKR/USD pricing bands per tier.
func NewService(credits *entitlements.Service, auditWriter *audit.Writer, merchantID, merchantSecret, payhereURL string) *Service {
	if merchantID == "" {
		merchantID = "1210000"
	}
	if merchantSecret == "" {
		merchantSecret = "dev_only_fallback" //nolint:gosec // local dev fallback; production uses Docker secret
	}
	if payhereURL == "" {
		payhereURL = "https://sandbox.payhere.lk/pay/checkout"
	}
	s := &Service{
		plans:          make(map[uuid.UUID]Plan),
		orders:         make(map[string]Order),
		events:         make(map[string]bool),
		codes:          make(map[string]ConcessionCode),
		credits:        credits,
		audit:          auditWriter,
		merchantID:     merchantID,
		merchantSecret: merchantSecret,
		payhereURL:     payhereURL,
		nowFunc:        func() time.Time { return time.Now().UTC() },
	}
	for _, p := range []Plan{
		{ID: uuid.New(), Kind: "single", Credits: 1, PriceCents: 150000, Currency: "LKR", Tier: "associate", Active: true},
		{ID: uuid.New(), Kind: "single", Credits: 1, PriceCents: 300000, Currency: "LKR", Tier: "senior", Active: true},
		{ID: uuid.New(), Kind: "single", Credits: 1, PriceCents: 500000, Currency: "LKR", Tier: "consultant", Active: true},
		{ID: uuid.New(), Kind: "package", Credits: 4, PriceCents: 1120000, Currency: "LKR", Tier: "senior", Active: true},
	} {
		s.plans[p.ID] = p
	}
	return s
}

// ListPlans returns active plans.
func (s *Service) ListPlans() []Plan {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Plan
	for _, p := range s.plans {
		if p.Active {
			out = append(out, p)
		}
	}
	return out
}

// AddConcessionCode registers a discount code for testing/admin.
func (s *Service) AddConcessionCode(c ConcessionCode) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.codes[strings.ToUpper(strings.TrimSpace(c.Code))] = c
}

// Checkout builds an order and returns signed PayHere form fields (merchantSecret never leaves server).
func (s *Service) Checkout(_ context.Context, userID, planID uuid.UUID, concessionCode string) (Order, map[string]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	plan, ok := s.plans[planID]
	if !ok || !plan.Active {
		return Order{}, nil, ErrPlanNotFound
	}
	amount := plan.PriceCents
	if code := strings.ToUpper(strings.TrimSpace(concessionCode)); code != "" {
		cc, exists := s.codes[code]
		if !exists || cc.UsedCount >= cc.MaxUses || (cc.ExpiresAt != nil && !cc.ExpiresAt.After(s.nowFunc())) {
			return Order{}, nil, ErrInvalidCode
		}
		if cc.DiscountType == "percent" {
			amount -= (amount * cc.DiscountValue) / 100
		} else {
			amount -= cc.DiscountValue
		}
		if amount < 0 {
			amount = 0
		}
		cc.UsedCount++
		s.codes[code] = cc
	}

	orderCode := "MW-" + uuid.NewString()[:8]
	ord := Order{
		ID:             uuid.New(),
		UserID:         userID,
		PlanID:         plan.ID,
		AmountCents:    amount,
		Currency:       plan.Currency,
		PayHereOrderID: orderCode,
		Status:         "pending",
		CreatedAt:      s.nowFunc(),
	}
	s.orders[orderCode] = ord

	amountStr := formatCents(amount)
	hash := ComputeCheckoutHash(s.merchantID, orderCode, amountStr, plan.Currency, s.merchantSecret)
	fields := map[string]string{
		"merchant_id": s.merchantID,
		"order_id":    orderCode,
		"items":       "MindWell Wellness Services",
		"currency":    plan.Currency,
		"amount":      amountStr,
		"hash":        hash,
	}
	return ord, fields, nil
}

// HandleNotify verifies PayHere md5sig, enforces idempotency, and grants credits on status_code "2" (MW-PAY-03).
func (s *Service) HandleNotify(ctx context.Context, merchantID, orderID, paymentID, amountStr, currency, statusCode, md5sig string) error {
	expected := ComputeNotifySig(merchantID, orderID, amountStr, currency, statusCode, s.merchantSecret)
	if !strings.EqualFold(expected, strings.TrimSpace(md5sig)) {
		return ErrInvalidSig
	}

	s.mu.Lock()
	eventKey := paymentID + ":" + statusCode
	if s.events[eventKey] {
		s.mu.Unlock()
		return nil // idempotent
	}
	ord, ok := s.orders[orderID]
	if !ok {
		s.mu.Unlock()
		return ErrPlanNotFound
	}
	if formatCents(ord.AmountCents) != amountStr || ord.Currency != currency {
		s.mu.Unlock()
		return ErrOrderMismatch
	}
	plan := s.plans[ord.PlanID]
	s.events[eventKey] = true

	switch statusCode {
	case "2":
		ord.Status = "paid"
	case "0":
		ord.Status = "pending"
	case "-1":
		ord.Status = "cancelled"
	default:
		ord.Status = "failed"
	}
	s.orders[orderID] = ord
	s.mu.Unlock()

	if statusCode == "2" && s.credits != nil {
		_, err := s.credits.Grant(ctx, "user", ord.UserID, plan.Credits, "purchased", plan.Tier, "purchase", ord.PayHereOrderID, nil)
		if err != nil {
			return err
		}
	}
	return nil
}

// ListInvoices returns discreet receipts with zero clinical or practitioner wording (MW-PAY-05).
func (s *Service) ListInvoices(_ context.Context, userID uuid.UUID) []Order {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Order
	for _, o := range s.orders {
		if o.UserID == userID {
			out = append(out, o)
		}
	}
	return out
}

// ComputeCheckoutHash computes PayHere's uppercase MD5 checkout signature.
func ComputeCheckoutHash(merchantID, orderID, amountStr, currency, merchantSecret string) string {
	secHash := md5HexUpper(merchantSecret)
	return md5HexUpper(merchantID + orderID + amountStr + currency + secHash)
}

// ComputeNotifySig computes PayHere's uppercase MD5 notify_url signature.
func ComputeNotifySig(merchantID, orderID, amountStr, currency, statusCode, merchantSecret string) string {
	secHash := md5HexUpper(merchantSecret)
	return md5HexUpper(merchantID + orderID + amountStr + currency + statusCode + secHash)
}

func md5HexUpper(s string) string {
	sum := md5.Sum([]byte(s)) //nolint:gosec // PayHere protocol specification
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

func formatCents(cents int64) string {
	return fmt.Sprintf("%.2f", float64(cents)/100.0)
}

// Handler exposes billing HTTP endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates a billing Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetPlans(c *gin.Context) {
	plans := h.svc.ListPlans()
	out := make([]httpx.Plan, 0, len(plans))
	for _, p := range plans {
		out = append(out, httpx.Plan{
			Id:         p.ID,
			Kind:       p.Kind,
			Credits:    p.Credits,
			PriceCents: p.PriceCents,
			Currency:   p.Currency,
			Tier:       p.Tier,
		})
	}
	c.JSON(http.StatusOK, httpx.PlanListResponse{Plans: out})
}

func (h *Handler) PostCheckout(c *gin.Context, _ httpx.PostCheckoutParams) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.CheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	code := ""
	if req.ConcessionCode != nil {
		code = *req.ConcessionCode
	}
	ord, fields, err := h.svc.Checkout(c.Request.Context(), actor.UserID, req.PlanId, code)
	if err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
		return
	}
	c.JSON(http.StatusCreated, httpx.CheckoutResponse{
		OrderId:    ord.PayHereOrderID,
		PayhereUrl: h.svc.payhereURL,
		Fields:     fields,
	})
}

func (h *Handler) PostPayhereNotify(c *gin.Context) {
	var req httpx.PayHereNotifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid webhook payload", nil)
		return
	}
	if err := h.svc.HandleNotify(c.Request.Context(), req.MerchantId, req.OrderId, req.PaymentId, req.PayhereAmount, req.PayhereCurrency, req.StatusCode, req.Md5sig); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_notification", err.Error(), nil)
		return
	}
	c.JSON(http.StatusOK, httpx.StatusResponse{Status: "ok"})
}

func (h *Handler) GetInvoices(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	ords := h.svc.ListInvoices(c.Request.Context(), actor.UserID)
	out := make([]httpx.Invoice, 0, len(ords))
	for _, o := range ords {
		out = append(out, httpx.Invoice{
			OrderId:     o.PayHereOrderID,
			Description: "MindWell Wellness Services",
			AmountCents: o.AmountCents,
			Currency:    o.Currency,
			Status:      o.Status,
			IssuedAt:    o.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, httpx.InvoiceListResponse{Invoices: out})
}
