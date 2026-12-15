package laravelresend

import "encoding/json"

// WebhookEvent is implemented by the typed Resend webhook events.
// PHP equivalent: the Resend\Laravel\Events classes.
type WebhookEvent interface {
	// EventType returns the discriminator, such as "email.sent".
	// PHP equivalent: the type field used by WebhookController::handleWebhook.
	EventType() string
}

// WebhookPayload contains the delivery data shared by all event types.
// PHP equivalent: the constructor data of the Resend\Laravel\Events classes.
type WebhookPayload struct {
	// Payload contains the decoded webhook object. JSON numbers are json.Number.
	// PHP equivalent: the event's payload property.
	Payload map[string]any
	// RawPayload preserves the exact serialized body.
	// PHP equivalent: Laravel Request::getContent().
	RawPayload json.RawMessage
	// Headers holds the three Svix delivery headers.
	// PHP equivalent: the event's headers property.
	Headers WebhookHeaders
}

// ContactCreated carries a contact.created webhook.
// PHP equivalent: Resend\Laravel\Events\ContactCreated.
type ContactCreated struct {
	// WebhookPayload is the data passed to PHP's ContactCreated constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for ContactCreated.
func (ContactCreated) EventType() string { return "contact.created" }

// ContactDeleted carries a contact.deleted webhook.
// PHP equivalent: Resend\Laravel\Events\ContactDeleted.
type ContactDeleted struct {
	// WebhookPayload is the data passed to PHP's ContactDeleted constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for ContactDeleted.
func (ContactDeleted) EventType() string { return "contact.deleted" }

// ContactTopicsUpdated carries a contact.topics.updated webhook.
// PHP equivalent: Resend\Laravel\Events\ContactTopicsUpdated.
type ContactTopicsUpdated struct {
	// WebhookPayload is the data passed to PHP's ContactTopicsUpdated constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for ContactTopicsUpdated.
func (ContactTopicsUpdated) EventType() string { return "contact.topics.updated" }

// ContactUpdated carries a contact.updated webhook.
// PHP equivalent: Resend\Laravel\Events\ContactUpdated.
type ContactUpdated struct {
	// WebhookPayload is the data passed to PHP's ContactUpdated constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for ContactUpdated.
func (ContactUpdated) EventType() string { return "contact.updated" }

// DomainCreated carries a domain.created webhook.
// PHP equivalent: Resend\Laravel\Events\DomainCreated.
type DomainCreated struct {
	// WebhookPayload is the data passed to PHP's DomainCreated constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for DomainCreated.
func (DomainCreated) EventType() string { return "domain.created" }

// DomainDeleted carries a domain.deleted webhook.
// PHP equivalent: Resend\Laravel\Events\DomainDeleted.
type DomainDeleted struct {
	// WebhookPayload is the data passed to PHP's DomainDeleted constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for DomainDeleted.
func (DomainDeleted) EventType() string { return "domain.deleted" }

// DomainUpdated carries a domain.updated webhook.
// PHP equivalent: Resend\Laravel\Events\DomainUpdated.
type DomainUpdated struct {
	// WebhookPayload is the data passed to PHP's DomainUpdated constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for DomainUpdated.
func (DomainUpdated) EventType() string { return "domain.updated" }

// EmailBounced carries a email.bounced webhook.
// PHP equivalent: Resend\Laravel\Events\EmailBounced.
type EmailBounced struct {
	// WebhookPayload is the data passed to PHP's EmailBounced constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for EmailBounced.
func (EmailBounced) EventType() string { return "email.bounced" }

// EmailClicked carries a email.clicked webhook.
// PHP equivalent: Resend\Laravel\Events\EmailClicked.
type EmailClicked struct {
	// WebhookPayload is the data passed to PHP's EmailClicked constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for EmailClicked.
func (EmailClicked) EventType() string { return "email.clicked" }

// EmailComplained carries a email.complained webhook.
// PHP equivalent: Resend\Laravel\Events\EmailComplained.
type EmailComplained struct {
	// WebhookPayload is the data passed to PHP's EmailComplained constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for EmailComplained.
func (EmailComplained) EventType() string { return "email.complained" }

// EmailDelivered carries a email.delivered webhook.
// PHP equivalent: Resend\Laravel\Events\EmailDelivered.
type EmailDelivered struct {
	// WebhookPayload is the data passed to PHP's EmailDelivered constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for EmailDelivered.
func (EmailDelivered) EventType() string { return "email.delivered" }

// EmailDeliveryDelayed carries a email.delivery_delayed webhook.
// PHP equivalent: Resend\Laravel\Events\EmailDeliveryDelayed.
type EmailDeliveryDelayed struct {
	// WebhookPayload is the data passed to PHP's EmailDeliveryDelayed constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for EmailDeliveryDelayed.
func (EmailDeliveryDelayed) EventType() string { return "email.delivery_delayed" }

// EmailFailed carries a email.failed webhook.
// PHP equivalent: Resend\Laravel\Events\EmailFailed.
type EmailFailed struct {
	// WebhookPayload is the data passed to PHP's EmailFailed constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for EmailFailed.
func (EmailFailed) EventType() string { return "email.failed" }

// EmailOpened carries a email.opened webhook.
// PHP equivalent: Resend\Laravel\Events\EmailOpened.
type EmailOpened struct {
	// WebhookPayload is the data passed to PHP's EmailOpened constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for EmailOpened.
func (EmailOpened) EventType() string { return "email.opened" }

// EmailReceived carries a email.received webhook.
// PHP equivalent: Resend\Laravel\Events\EmailReceived.
type EmailReceived struct {
	// WebhookPayload is the data passed to PHP's EmailReceived constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for EmailReceived.
func (EmailReceived) EventType() string { return "email.received" }

// EmailScheduled carries a email.scheduled webhook.
// PHP equivalent: Resend\Laravel\Events\EmailScheduled.
type EmailScheduled struct {
	// WebhookPayload is the data passed to PHP's EmailScheduled constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for EmailScheduled.
func (EmailScheduled) EventType() string { return "email.scheduled" }

// EmailSent carries a email.sent webhook.
// PHP equivalent: Resend\Laravel\Events\EmailSent.
type EmailSent struct {
	// WebhookPayload is the data passed to PHP's EmailSent constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for EmailSent.
func (EmailSent) EventType() string { return "email.sent" }

// EmailSuppressed carries a email.suppressed webhook.
// PHP equivalent: Resend\Laravel\Events\EmailSuppressed.
type EmailSuppressed struct {
	// WebhookPayload is the data passed to PHP's EmailSuppressed constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for EmailSuppressed.
func (EmailSuppressed) EventType() string { return "email.suppressed" }

// InboxCreated carries a inbox.created webhook.
// PHP equivalent: Resend\Laravel\Events\InboxCreated.
type InboxCreated struct {
	// WebhookPayload is the data passed to PHP's InboxCreated constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for InboxCreated.
func (InboxCreated) EventType() string { return "inbox.created" }

// InboxDeleted carries a inbox.deleted webhook.
// PHP equivalent: Resend\Laravel\Events\InboxDeleted.
type InboxDeleted struct {
	// WebhookPayload is the data passed to PHP's InboxDeleted constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for InboxDeleted.
func (InboxDeleted) EventType() string { return "inbox.deleted" }

// InboxDraftCreated carries a inbox.draft.created webhook.
// PHP equivalent: Resend\Laravel\Events\InboxDraftCreated.
type InboxDraftCreated struct {
	// WebhookPayload is the data passed to PHP's InboxDraftCreated constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for InboxDraftCreated.
func (InboxDraftCreated) EventType() string { return "inbox.draft.created" }

// InboxDraftDeleted carries a inbox.draft.deleted webhook.
// PHP equivalent: Resend\Laravel\Events\InboxDraftDeleted.
type InboxDraftDeleted struct {
	// WebhookPayload is the data passed to PHP's InboxDraftDeleted constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for InboxDraftDeleted.
func (InboxDraftDeleted) EventType() string { return "inbox.draft.deleted" }

// InboxDraftSent carries a inbox.draft.sent webhook.
// PHP equivalent: Resend\Laravel\Events\InboxDraftSent.
type InboxDraftSent struct {
	// WebhookPayload is the data passed to PHP's InboxDraftSent constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for InboxDraftSent.
func (InboxDraftSent) EventType() string { return "inbox.draft.sent" }

// InboxDraftUpdated carries a inbox.draft.updated webhook.
// PHP equivalent: Resend\Laravel\Events\InboxDraftUpdated.
type InboxDraftUpdated struct {
	// WebhookPayload is the data passed to PHP's InboxDraftUpdated constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for InboxDraftUpdated.
func (InboxDraftUpdated) EventType() string { return "inbox.draft.updated" }

// InboxEmailReceived carries a inbox.email.received webhook.
// PHP equivalent: Resend\Laravel\Events\InboxEmailReceived.
type InboxEmailReceived struct {
	// WebhookPayload is the data passed to PHP's InboxEmailReceived constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for InboxEmailReceived.
func (InboxEmailReceived) EventType() string { return "inbox.email.received" }

// InboxEmailSent carries a inbox.email.sent webhook.
// PHP equivalent: Resend\Laravel\Events\InboxEmailSent.
type InboxEmailSent struct {
	// WebhookPayload is the data passed to PHP's InboxEmailSent constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for InboxEmailSent.
func (InboxEmailSent) EventType() string { return "inbox.email.sent" }

// InboxThreadAssigned carries a inbox.thread.assigned webhook.
// PHP equivalent: Resend\Laravel\Events\InboxThreadAssigned.
type InboxThreadAssigned struct {
	// WebhookPayload is the data passed to PHP's InboxThreadAssigned constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for InboxThreadAssigned.
func (InboxThreadAssigned) EventType() string { return "inbox.thread.assigned" }

// InboxThreadCreated carries a inbox.thread.created webhook.
// PHP equivalent: Resend\Laravel\Events\InboxThreadCreated.
type InboxThreadCreated struct {
	// WebhookPayload is the data passed to PHP's InboxThreadCreated constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for InboxThreadCreated.
func (InboxThreadCreated) EventType() string { return "inbox.thread.created" }

// InboxThreadFolderUpdated carries a inbox.thread.folder.updated webhook.
// PHP equivalent: Resend\Laravel\Events\InboxThreadFolderUpdated.
type InboxThreadFolderUpdated struct {
	// WebhookPayload is the data passed to PHP's InboxThreadFolderUpdated constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for InboxThreadFolderUpdated.
func (InboxThreadFolderUpdated) EventType() string { return "inbox.thread.folder.updated" }

// InboxThreadLabelsUpdated carries a inbox.thread.labels.updated webhook.
// PHP equivalent: Resend\Laravel\Events\InboxThreadLabelsUpdated.
type InboxThreadLabelsUpdated struct {
	// WebhookPayload is the data passed to PHP's InboxThreadLabelsUpdated constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for InboxThreadLabelsUpdated.
func (InboxThreadLabelsUpdated) EventType() string { return "inbox.thread.labels.updated" }

// InboxThreadUnassigned carries a inbox.thread.unassigned webhook.
// PHP equivalent: Resend\Laravel\Events\InboxThreadUnassigned.
type InboxThreadUnassigned struct {
	// WebhookPayload is the data passed to PHP's InboxThreadUnassigned constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for InboxThreadUnassigned.
func (InboxThreadUnassigned) EventType() string { return "inbox.thread.unassigned" }

// InboxUpdated carries a inbox.updated webhook.
// PHP equivalent: Resend\Laravel\Events\InboxUpdated.
type InboxUpdated struct {
	// WebhookPayload is the data passed to PHP's InboxUpdated constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for InboxUpdated.
func (InboxUpdated) EventType() string { return "inbox.updated" }

// SuppressionAdded carries a suppression.added webhook.
// PHP equivalent: Resend\Laravel\Events\SuppressionAdded.
type SuppressionAdded struct {
	// WebhookPayload is the data passed to PHP's SuppressionAdded constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for SuppressionAdded.
func (SuppressionAdded) EventType() string { return "suppression.added" }

// SuppressionRemoved carries a suppression.removed webhook.
// PHP equivalent: Resend\Laravel\Events\SuppressionRemoved.
type SuppressionRemoved struct {
	// WebhookPayload is the data passed to PHP's SuppressionRemoved constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for SuppressionRemoved.
func (SuppressionRemoved) EventType() string { return "suppression.removed" }

// TopicCreated carries a topic.created webhook.
// PHP equivalent: Resend\Laravel\Events\TopicCreated.
type TopicCreated struct {
	// WebhookPayload is the data passed to PHP's TopicCreated constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for TopicCreated.
func (TopicCreated) EventType() string { return "topic.created" }

// TopicDeleted carries a topic.deleted webhook.
// PHP equivalent: Resend\Laravel\Events\TopicDeleted.
type TopicDeleted struct {
	// WebhookPayload is the data passed to PHP's TopicDeleted constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for TopicDeleted.
func (TopicDeleted) EventType() string { return "topic.deleted" }

// TopicUpdated carries a topic.updated webhook.
// PHP equivalent: Resend\Laravel\Events\TopicUpdated.
type TopicUpdated struct {
	// WebhookPayload is the data passed to PHP's TopicUpdated constructor.
	WebhookPayload
}

// EventType returns the PHP WebhookController discriminator for TopicUpdated.
func (TopicUpdated) EventType() string { return "topic.updated" }

func webhookEvent[E interface {
	~struct{ WebhookPayload }
	WebhookEvent
}](payload WebhookPayload) WebhookEvent {
	return E(struct{ WebhookPayload }{payload})
}

var webhookEvents = map[string]func(WebhookPayload) WebhookEvent{
	ContactCreated{}.EventType():           webhookEvent[ContactCreated],
	ContactDeleted{}.EventType():           webhookEvent[ContactDeleted],
	ContactTopicsUpdated{}.EventType():     webhookEvent[ContactTopicsUpdated],
	ContactUpdated{}.EventType():           webhookEvent[ContactUpdated],
	DomainCreated{}.EventType():            webhookEvent[DomainCreated],
	DomainDeleted{}.EventType():            webhookEvent[DomainDeleted],
	DomainUpdated{}.EventType():            webhookEvent[DomainUpdated],
	EmailBounced{}.EventType():             webhookEvent[EmailBounced],
	EmailClicked{}.EventType():             webhookEvent[EmailClicked],
	EmailComplained{}.EventType():          webhookEvent[EmailComplained],
	EmailDelivered{}.EventType():           webhookEvent[EmailDelivered],
	EmailDeliveryDelayed{}.EventType():     webhookEvent[EmailDeliveryDelayed],
	EmailFailed{}.EventType():              webhookEvent[EmailFailed],
	EmailOpened{}.EventType():              webhookEvent[EmailOpened],
	EmailReceived{}.EventType():            webhookEvent[EmailReceived],
	EmailScheduled{}.EventType():           webhookEvent[EmailScheduled],
	EmailSent{}.EventType():                webhookEvent[EmailSent],
	EmailSuppressed{}.EventType():          webhookEvent[EmailSuppressed],
	InboxCreated{}.EventType():             webhookEvent[InboxCreated],
	InboxDeleted{}.EventType():             webhookEvent[InboxDeleted],
	InboxDraftCreated{}.EventType():        webhookEvent[InboxDraftCreated],
	InboxDraftDeleted{}.EventType():        webhookEvent[InboxDraftDeleted],
	InboxDraftSent{}.EventType():           webhookEvent[InboxDraftSent],
	InboxDraftUpdated{}.EventType():        webhookEvent[InboxDraftUpdated],
	InboxEmailReceived{}.EventType():       webhookEvent[InboxEmailReceived],
	InboxEmailSent{}.EventType():           webhookEvent[InboxEmailSent],
	InboxThreadAssigned{}.EventType():      webhookEvent[InboxThreadAssigned],
	InboxThreadCreated{}.EventType():       webhookEvent[InboxThreadCreated],
	InboxThreadFolderUpdated{}.EventType(): webhookEvent[InboxThreadFolderUpdated],
	InboxThreadLabelsUpdated{}.EventType(): webhookEvent[InboxThreadLabelsUpdated],
	InboxThreadUnassigned{}.EventType():    webhookEvent[InboxThreadUnassigned],
	InboxUpdated{}.EventType():             webhookEvent[InboxUpdated],
	SuppressionAdded{}.EventType():         webhookEvent[SuppressionAdded],
	SuppressionRemoved{}.EventType():       webhookEvent[SuppressionRemoved],
	TopicCreated{}.EventType():             webhookEvent[TopicCreated],
	TopicDeleted{}.EventType():             webhookEvent[TopicDeleted],
	TopicUpdated{}.EventType():             webhookEvent[TopicUpdated],
}
