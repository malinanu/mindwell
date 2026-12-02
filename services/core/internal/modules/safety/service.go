package safety

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/notifications"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
)

const (
	TaskCrisisEscalate = "safety:escalate_flag"
	AckSLA             = 15 * time.Minute
)

var (
	ErrForbidden      = errors.New("forbidden for active role")
	ErrOutcomeMissing = errors.New("outcome is required to close a risk flag")
)

// HelpLine represents a verified crisis helpline entry.
type HelpLine struct {
	Number      string
	Label       string
	Description string
}

// HelpResources holds localised emergency notice and helplines.
type HelpResources struct {
	Locale             string
	NotEmergencyNotice string
	Lines              []HelpLine
}

// EscalationPayload is the asynq payload for 15-minute unacknowledged Level 3 escalation.
type EscalationPayload struct {
	FlagID uuid.UUID `json:"flag_id"`
}

// RosterProvider returns on-call supervisor and backup responder user IDs.
type RosterProvider interface {
	OnCallSupervisors(ctx context.Context) (primary uuid.UUID, backup []uuid.UUID)
}

// StaticRoster is a simple RosterProvider for config/tests.
// TODO(MW-Q-08): Wire live on-call supervisor schedule from oncall_roster table once staffing is confirmed.
type StaticRoster struct {
	Primary uuid.UUID
	Backup  []uuid.UUID
}

func (r StaticRoster) OnCallSupervisors(_ context.Context) (uuid.UUID, []uuid.UUID) {
	return r.Primary, r.Backup
}

// KeywordProvider supplies versioned crisis keywords per language without redeployment.
type KeywordProvider interface {
	Keywords(ctx context.Context, locale string) []string
}

// ConfigReader supplies dynamic platform configuration values (e.g. help_numbers).
type ConfigReader interface {
	GetConfigValue(ctx context.Context, key string) (map[string]any, bool)
}

// StaticKeywords is a default KeywordProvider.
type StaticKeywords struct {
	ByLocale map[string][]string
}

func (k StaticKeywords) Keywords(_ context.Context, locale string) []string {
	if k.ByLocale == nil {
		return nil
	}
	return k.ByLocale[locale]
}

// Service implements crisis flagging, paging, 15-min escalation, and keyword scanning.
type Service struct {
	store        Store
	audit        *audit.Writer
	notif        *notifications.Service
	enq          notifications.TaskEnqueuer
	roster       RosterProvider
	keywords     KeywordProvider
	configReader ConfigReader
}

// SetConfigReader attaches an optional ConfigReader for dynamic help_numbers lookup.
func (s *Service) SetConfigReader(r ConfigReader) {
	s.configReader = r
}

// NewService constructs a safety Service.
func NewService(
	store Store,
	auditWriter *audit.Writer,
	notifSvc *notifications.Service,
	enq notifications.TaskEnqueuer,
	roster RosterProvider,
	keywords KeywordProvider,
) *Service {
	if roster == nil {
		roster = StaticRoster{}
	}
	if keywords == nil {
		keywords = StaticKeywords{}
	}
	return &Service{
		store:    store,
		audit:    auditWriter,
		notif:    notifSvc,
		enq:      enq,
		roster:   roster,
		keywords: keywords,
	}
}

// GetHelpResources returns localised Sri Lanka crisis helplines (MW-SAFE-02).
func (s *Service) GetHelpResources(locale string) HelpResources {
	return s.GetHelpResourcesWithContext(context.Background(), locale)
}

// GetHelpResourcesWithContext reads help_numbers from platform_configs when configured,
// falling back to verified Sri Lanka defaults if unset or invalid.
func (s *Service) GetHelpResourcesWithContext(ctx context.Context, locale string) HelpResources {
	res := defaultHelpResources(locale)
	if s.configReader == nil {
		return res
	}
	raw, ok := s.configReader.GetConfigValue(ctx, "help_numbers")
	if !ok || raw == nil {
		return res
	}
	// Support either per-locale object (raw["en"|"si"|"ta"]) or flat {not_emergency_notice, lines}.
	section := raw
	if locVal, hasLoc := raw[res.Locale].(map[string]any); hasLoc {
		section = locVal
	}
	if notice, ok := section["not_emergency_notice"].(string); ok && strings.TrimSpace(notice) != "" {
		res.NotEmergencyNotice = strings.TrimSpace(notice)
	}
	if rawLines, ok := section["lines"].([]any); ok {
		parsed := make([]HelpLine, 0, len(rawLines))
		for _, item := range rawLines {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			num, _ := m["number"].(string)
			lbl, _ := m["label"].(string)
			desc, _ := m["description"].(string)
			num = strings.TrimSpace(num)
			lbl = strings.TrimSpace(lbl)
			if num == "" || lbl == "" {
				continue
			}
			parsed = append(parsed, HelpLine{
				Number:      num,
				Label:       lbl,
				Description: strings.TrimSpace(desc),
			})
		}
		if len(parsed) > 0 {
			res.Lines = parsed
		}
	}
	return res
}

func defaultHelpResources(locale string) HelpResources {
	switch strings.ToLower(strings.TrimSpace(locale)) {
	case "si":
		return HelpResources{
			Locale:             "si",
			NotEmergencyNotice: "MindWell හදිසි සේවාවක් නොවේ. ඔබ ක්ෂණික අනතුරක සිටී නම් පහත අංක අමතන්න.",
			Lines: []HelpLine{
				{Number: "1333", Label: "CCCline", Description: "පැය 24 නොමිලේ සහ රහස්\u200dය"},
				{Number: "1926", Label: "ජාතික මානසික සෞඛ්\u200dය උපකාරක සේවාව", Description: "දුරකථන සහ SMS"},
				{Number: "011 269 2909", Label: "ශ්\u200dරී ලංකා සුමිත්\u200dරයෝ", Description: "චිත්තවේගීය සහාය"},
				{Number: "1990", Label: "සුව සැරිය", Description: "හදිසි ගිලන් රථ සේවාව"},
				{Number: "119", Label: "පොලිස් හදිසි අංකය", Description: "හදිසි පොලිස් සහාය"},
			},
		}
	case "ta":
		return HelpResources{
			Locale:             "ta",
			NotEmergencyNotice: "MindWell ஒரு அவசர சேவை அல்ல. உடனடி ஆபத்தில் இருந்தால் கீழே உள்ள எண்களை அழைக்கவும்.",
			Lines: []HelpLine{
				{Number: "1333", Label: "CCCline", Description: "24/7 இலவசம் மற்றும் இரகசியம்"},
				{Number: "1926", Label: "தேசிய மனநல உதவி எண்", Description: "தொலைபேசி & SMS"},
				{Number: "011 269 2909", Label: "இலங்கை சுமித்ரயோ", Description: "உணர்ச்சி ஆதரவு"},
				{Number: "1990", Label: "சுவ செரிய", Description: "அவசர ஆம்புலன்ஸ் சேவை"},
				{Number: "119", Label: "காவல்துறை அவசர எண்", Description: "அவசர காவல்துறை உதவி"},
			},
		}
	default:
		return HelpResources{
			Locale:             "en",
			NotEmergencyNotice: "MindWell is not an emergency service. If you are in immediate danger, contact a 24/7 helpline below.",
			Lines: []HelpLine{
				{Number: "1333", Label: "CCCline", Description: "24/7 free & confidential"},
				{Number: "1926", Label: "National Mental Health Helpline", Description: "Phone & SMS"},
				{Number: "011 269 2909", Label: "Sri Lanka Sumithrayo", Description: "Emotional support"},
				{Number: "1990", Label: "Suwa Seriya", Description: "Emergency ambulance"},
				{Number: "119", Label: "Emergency Police", Description: "Police emergency"},
			},
		}
	}
}

// RaiseFlag creates a risk_flag, writes the initial crisis_event, pages on-call for Level 3, and schedules 15m escalation.
func (s *Service) RaiseFlag(ctx context.Context, actor authz.Actor, clientID uuid.UUID, source string, level int32, note, ipHash string) (RiskFlag, error) {
	primary, _ := s.roster.OnCallSupervisors(ctx)
	flag, err := s.store.CreateFlag(ctx, clientID, source, level, primary)
	if err != nil {
		return RiskFlag{}, err
	}
	_ = s.store.CreateCrisisEvent(ctx, clientID, flag.ID, CrisisAction{
		Action:      "flag.opened",
		Summary:     note,
		ResponderID: actor.UserID,
		At:          time.Now().UTC(),
	})
	s.recordAudit(ctx, actor, "safety.flag_open", "risk_flag", flag.ID.String(), source, ipHash)

	if level >= 3 {
		s.pageSupervisor(ctx, primary)
		if s.enq != nil {
			payload, _ := json.Marshal(EscalationPayload{FlagID: flag.ID})
			_, _ = s.enq.Enqueue(asynq.NewTask(TaskCrisisEscalate, payload), asynq.Queue("critical"), asynq.ProcessIn(AckSLA))
		}
	}
	return flag, nil
}

// ListFlags lists risk flags for the crisis console (audited).
func (s *Service) ListFlags(ctx context.Context, actor authz.Actor, status, ipHash string) ([]RiskFlag, error) {
	if !canAccessCrisisConsole(actor) {
		return nil, ErrForbidden
	}
	flags, err := s.store.ListFlags(ctx, status)
	if err != nil {
		return nil, err
	}
	s.recordAudit(ctx, actor, "safety.console_view", "risk_flag", "queue", status, ipHash)
	return flags, nil
}

// AcknowledgeFlag marks a flag acknowledged and appends a crisis_event entry.
func (s *Service) AcknowledgeFlag(ctx context.Context, actor authz.Actor, flagID uuid.UUID, ipHash string) (RiskFlag, error) {
	if !canAccessCrisisConsole(actor) {
		return RiskFlag{}, ErrForbidden
	}
	flag, err := s.store.AcknowledgeFlag(ctx, flagID, actor.UserID)
	if err != nil {
		return RiskFlag{}, err
	}
	_ = s.store.AppendCrisisAction(ctx, flagID, CrisisAction{
		Action:      "flag.acknowledged",
		ResponderID: actor.UserID,
		At:          time.Now().UTC(),
	})
	s.recordAudit(ctx, actor, "safety.flag_ack", "risk_flag", flagID.String(), "", ipHash)
	return flag, nil
}

// LogAction records a crisis response action on a flag.
func (s *Service) LogAction(ctx context.Context, actor authz.Actor, flagID uuid.UUID, action, summary, ipHash string) (RiskFlag, error) {
	if !canAccessCrisisConsole(actor) {
		return RiskFlag{}, ErrForbidden
	}
	flag, err := s.store.GetFlag(ctx, flagID)
	if err != nil {
		return RiskFlag{}, err
	}
	_ = s.store.AppendCrisisAction(ctx, flagID, CrisisAction{
		Action:      action,
		Summary:     summary,
		ResponderID: actor.UserID,
		At:          time.Now().UTC(),
	})
	s.recordAudit(ctx, actor, "safety.flag_action", "risk_flag", flagID.String(), action, ipHash)
	return flag, nil
}

// CloseFlag closes a flag; requires a non-empty outcome.
func (s *Service) CloseFlag(ctx context.Context, actor authz.Actor, flagID uuid.UUID, outcome, ipHash string) (RiskFlag, error) {
	if !canAccessCrisisConsole(actor) {
		return RiskFlag{}, ErrForbidden
	}
	if strings.TrimSpace(outcome) == "" {
		return RiskFlag{}, ErrOutcomeMissing
	}
	flag, err := s.store.CloseFlag(ctx, flagID, outcome)
	if err != nil {
		return RiskFlag{}, err
	}
	_ = s.store.AppendCrisisAction(ctx, flagID, CrisisAction{
		Action:      "flag.closed",
		Summary:     outcome,
		ResponderID: actor.UserID,
		At:          time.Now().UTC(),
	})
	s.recordAudit(ctx, actor, "safety.flag_close", "risk_flag", flagID.String(), outcome, ipHash)
	return flag, nil
}

// HandleEscalationTask runs at minute 15: if the flag is still open, escalates to backup & super admins.
func (s *Service) HandleEscalationTask(ctx context.Context, t *asynq.Task) error {
	var p EscalationPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}
	flag, err := s.store.GetFlag(ctx, p.FlagID)
	if err != nil {
		return err
	}
	if flag.Status != "open" {
		return nil // already acknowledged or closed
	}
	if _, err := s.store.EscalateFlag(ctx, p.FlagID); err != nil {
		return err
	}
	_ = s.store.AppendCrisisAction(ctx, p.FlagID, CrisisAction{
		Action:  "flag.escalated",
		Summary: "Unacknowledged after 15 minutes; paged second on-call and super admins",
		At:      time.Now().UTC(),
	})
	_, backup := s.roster.OnCallSupervisors(ctx)
	for _, responderID := range backup {
		s.pageSupervisor(ctx, responderID)
	}
	return nil
}

// MatchKeywords checks text against the current clinician-managed keyword list without logging text.
func (s *Service) MatchKeywords(ctx context.Context, locale, text string) bool {
	lower := strings.ToLower(text)
	for _, kw := range s.keywords.Keywords(ctx, locale) {
		if kw != "" && strings.Contains(lower, strings.ToLower(kw)) {
			return true
		}
	}
	return false
}

func (s *Service) pageSupervisor(ctx context.Context, supervisorID uuid.UUID) {
	if s.notif == nil || supervisorID == uuid.Nil {
		return
	}
	_, _ = s.notif.Queue(ctx, supervisorID, "sms", "crisis_page", "en", notifications.PriorityCrisis, "")
	_, _ = s.notif.Queue(ctx, supervisorID, "push", "crisis_page", "en", notifications.PriorityCrisis, "")
}

func (s *Service) recordAudit(ctx context.Context, actor authz.Actor, action, entity, entityID, reason, ipHash string) {
	if s.audit == nil {
		return
	}
	_, _ = s.audit.Record(ctx, audit.Input{
		ActorID:   actor.UserID,
		ActorRole: string(actor.ActiveRole),
		Action:    action,
		Entity:    entity,
		EntityID:  entityID,
		Reason:    reason,
		IPHash:    ipHash,
	})
}

func canAccessCrisisConsole(actor authz.Actor) bool {
	if !actor.HasStaffMFA() {
		return false
	}
	switch actor.ActiveRole {
	case authz.RoleClinicalSupervisor, authz.RolePractitioner, authz.RoleSuperAdmin:
		return true
	default:
		return false
	}
}
