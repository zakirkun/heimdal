package hcs

// NATS subject conventions used across Heimdal services.
//
// Subject scheme: <domain>.<stage>.<tenant>[.<dataset>]
//
//   events.raw.<tenant>.<dataset>          — ingested, unparsed
//   events.normalized.<tenant>.<dataset>   — parsed to HCS
//   events.enriched.<tenant>.<dataset>     — with geo/TI/asset context
//   events.dlq.<tenant>                    — dead letter (unparseable)
//   alerts.new.<tenant>                    — freshly created alert
//   alerts.updated.<tenant>                — lifecycle change
//   actions.notify.<tenant>                — SOAR notify requests
//   actions.exec.<tenant>                  — SOAR action requests
//   rules.updated                          — rule set changed, reload
const (
	SubjectEventsRaw        = "events.raw.>"
	SubjectEventsNormalized = "events.normalized.>"
	SubjectEventsEnriched   = "events.enriched.>"
	SubjectEventsDLQ        = "events.dlq.>"
	SubjectAlertsNew        = "alerts.new.>"
	SubjectAlertsUpdated    = "alerts.updated.>"
	SubjectActionsNotify    = "actions.notify.>"
	SubjectActionsExec      = "actions.exec.>"
	SubjectRulesUpdated     = "rules.updated"
)

// JetStream stream names.
const (
	StreamEvents  = "HEIMDAL_EVENTS"
	StreamAlerts  = "HEIMDAL_ALERTS"
	StreamActions = "HEIMDAL_ACTIONS"
)
