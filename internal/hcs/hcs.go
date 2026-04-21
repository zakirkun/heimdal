// Package hcs implements the Heimdal Common Schema (HCS), the canonical
// in-memory representation of a normalized security event. HCS is inspired
// by Elastic Common Schema (ECS) and Open Cybersecurity Schema Framework
// (OCSF). All Heimdal services emit/consume HCS records over NATS and
// persist them to ClickHouse.
package hcs

import (
	"crypto/rand"
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
)

// Severity levels (mirroring proto definitions for code that works purely in Go).
type Severity uint8

const (
	SeverityUnspecified Severity = iota
	SeverityInfo
	SeverityLow
	SeverityMedium
	SeverityHigh
	SeverityCritical
)

func (s Severity) String() string {
	switch s {
	case SeverityInfo:
		return "info"
	case SeverityLow:
		return "low"
	case SeverityMedium:
		return "medium"
	case SeverityHigh:
		return "high"
	case SeverityCritical:
		return "critical"
	default:
		return "unspecified"
	}
}

// Outcome of an action.
type Outcome uint8

const (
	OutcomeUnspecified Outcome = iota
	OutcomeSuccess
	OutcomeFailure
	OutcomeUnknown
)

// Labels scope every event to a tenant & environment.
type Labels struct {
	TenantID    string            `json:"tenant_id"`
	Environment string            `json:"environment,omitempty"`
	Sensor      string            `json:"sensor,omitempty"`
	Custom      map[string]string `json:"custom,omitempty"`
}

// Geo enrichment.
type Geo struct {
	CountryISOCode string  `json:"country_iso_code,omitempty"`
	CountryName    string  `json:"country_name,omitempty"`
	CityName       string  `json:"city_name,omitempty"`
	RegionName     string  `json:"region_name,omitempty"`
	Latitude       float64 `json:"latitude,omitempty"`
	Longitude      float64 `json:"longitude,omitempty"`
	ASN            uint32  `json:"asn,omitempty"`
	ASNOrg         string  `json:"asn_org,omitempty"`
}

// Endpoint represents a network endpoint (source or destination).
type Endpoint struct {
	IP      string `json:"ip,omitempty"`
	Port    uint32 `json:"port,omitempty"`
	MAC     string `json:"mac,omitempty"`
	Domain  string `json:"domain,omitempty"`
	Bytes   uint64 `json:"bytes,omitempty"`
	Packets uint64 `json:"packets,omitempty"`
	Geo     *Geo   `json:"geo,omitempty"`
}

// User actor.
type User struct {
	ID     string   `json:"id,omitempty"`
	Name   string   `json:"name,omitempty"`
	Domain string   `json:"domain,omitempty"`
	Groups []string `json:"groups,omitempty"`
	Email  string   `json:"email,omitempty"`
	Type   string   `json:"type,omitempty"`
}

// Host/asset.
type Host struct {
	ID           string   `json:"id,omitempty"`
	Hostname     string   `json:"hostname,omitempty"`
	OSFamily     string   `json:"os_family,omitempty"`
	OSName       string   `json:"os_name,omitempty"`
	OSVersion    string   `json:"os_version,omitempty"`
	Architecture string   `json:"architecture,omitempty"`
	IPAddresses  []string `json:"ip_addresses,omitempty"`
}

// Process context.
type Process struct {
	PID         int64             `json:"pid,omitempty"`
	Name        string            `json:"name,omitempty"`
	CommandLine string            `json:"command_line,omitempty"`
	ParentPID   int64             `json:"parent_pid,omitempty"`
	ParentName  string            `json:"parent_name,omitempty"`
	Hash        map[string]string `json:"hash,omitempty"`
}

// File context.
type File struct {
	Path     string            `json:"path,omitempty"`
	Name     string            `json:"name,omitempty"`
	Size     int64             `json:"size,omitempty"`
	Hash     map[string]string `json:"hash,omitempty"`
	MimeType string            `json:"mime_type,omitempty"`
}

// HTTP context.
type HTTP struct {
	Method        string `json:"method,omitempty"`
	URL           string `json:"url,omitempty"`
	StatusCode    int32  `json:"status_code,omitempty"`
	UserAgent     string `json:"user_agent,omitempty"`
	Referrer      string `json:"referrer,omitempty"`
	RequestBytes  int64  `json:"request_bytes,omitempty"`
	ResponseBytes int64  `json:"response_bytes,omitempty"`
}

// DNS context.
type DNS struct {
	QuestionName string   `json:"question_name,omitempty"`
	QuestionType string   `json:"question_type,omitempty"`
	Answers      []string `json:"answers,omitempty"`
	ResolvedIPs  []string `json:"resolved_ips,omitempty"`
	ResponseCode int32    `json:"response_code,omitempty"`
}

// MitreAttack mapping.
type MitreAttack struct {
	TacticID       string `json:"tactic_id,omitempty"`
	Tactic         string `json:"tactic,omitempty"`
	TechniqueID    string `json:"technique_id,omitempty"`
	Technique      string `json:"technique,omitempty"`
	SubtechniqueID string `json:"subtechnique_id,omitempty"`
	Subtechnique   string `json:"subtechnique,omitempty"`
}

// ThreatIndicator references a TI IoC hit.
type ThreatIndicator struct {
	Type       string    `json:"type,omitempty"`
	Value      string    `json:"value,omitempty"`
	Confidence string    `json:"confidence,omitempty"`
	Sources    []string  `json:"sources,omitempty"`
	Tags       []string  `json:"tags,omitempty"`
	FirstSeen  time.Time `json:"first_seen,omitempty"`
	LastSeen   time.Time `json:"last_seen,omitempty"`
}

// HeimdalMeta carries pipeline metadata.
type HeimdalMeta struct {
	RuleID      string   `json:"rule_id,omitempty"`
	RuleName    string   `json:"rule_name,omitempty"`
	RuleVersion string   `json:"rule_version,omitempty"`
	Pipeline    []string `json:"pipeline,omitempty"`
	Enrichments []string `json:"enrichments,omitempty"`
	RawRef      string   `json:"raw_ref,omitempty"`
	Score       int32    `json:"score,omitempty"`
}

// Event is the canonical HCS record.
type Event struct {
	ID          string    `json:"id"`
	Timestamp   time.Time `json:"@timestamp"`
	IngestedAt  time.Time `json:"ingested_at,omitempty"`
	Kind        string    `json:"event.kind,omitempty"`
	Category    string    `json:"event.category,omitempty"`
	Type        string    `json:"event.type,omitempty"`
	Action      string    `json:"event.action,omitempty"`
	Outcome     Outcome   `json:"event.outcome,omitempty"`
	Severity    Severity  `json:"event.severity,omitempty"`
	Dataset     string    `json:"event.dataset,omitempty"`

	Source      *Endpoint `json:"source,omitempty"`
	Destination *Endpoint `json:"destination,omitempty"`

	NetworkProtocol  string `json:"network.protocol,omitempty"`
	NetworkTransport string `json:"network.transport,omitempty"`
	NetworkDirection string `json:"network.direction,omitempty"`
	CommunityID      string `json:"network.community_id,omitempty"`

	User *User `json:"user,omitempty"`
	Host *Host `json:"host,omitempty"`

	Process *Process `json:"process,omitempty"`
	File    *File    `json:"file,omitempty"`
	HTTP    *HTTP    `json:"http,omitempty"`
	DNS     *DNS     `json:"dns,omitempty"`

	Mitre  []MitreAttack     `json:"threat.mitre,omitempty"`
	Threat []ThreatIndicator `json:"threat.indicators,omitempty"`

	Heimdal *HeimdalMeta `json:"heimdal,omitempty"`

	Labels *Labels  `json:"labels,omitempty"`
	Tags   []string `json:"tags,omitempty"`

	Message string `json:"message,omitempty"`
	Raw     string `json:"raw,omitempty"`

	Extra map[string]any `json:"extra,omitempty"`
}

// NewID returns a new ULID suitable for use as Event.ID.
func NewID() string {
	return ulid.MustNew(ulid.Timestamp(time.Now()), rand.Reader).String()
}

// Validate performs minimal sanity checks on an Event.
func (e *Event) Validate() error {
	if e.ID == "" {
		return fmt.Errorf("event.id is required")
	}
	if e.Timestamp.IsZero() {
		return fmt.Errorf("event.timestamp is required")
	}
	if e.Labels == nil || e.Labels.TenantID == "" {
		return fmt.Errorf("event.labels.tenant_id is required")
	}
	return nil
}

// WithDefaults fills sensible defaults.
func (e *Event) WithDefaults() *Event {
	if e.ID == "" {
		e.ID = NewID()
	}
	if e.IngestedAt.IsZero() {
		e.IngestedAt = time.Now().UTC()
	}
	if e.Kind == "" {
		e.Kind = "event"
	}
	return e
}
