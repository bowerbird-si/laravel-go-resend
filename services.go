// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

// Client exposes the Resend API services. Construct it with New or NewFromEnv.
// PHP equivalent: Resend\Client.
type Client struct {
	// Emails provides the emails API. PHP equivalent: Resend\Client::$emails.
	Emails EmailsService
	// Batch provides the emails/batch API. PHP equivalent: Resend\Client::$batch.
	Batch BatchService
	// APIKeys provides the api-keys API. PHP equivalent: Resend\Client::$apiKeys.
	APIKeys APIKeysService
	// Audiences provides the audiences API. PHP equivalent: Resend\Client::$audiences.
	Audiences AudiencesService
	// Automations provides the automations API. PHP equivalent: Resend\Client::$automations.
	Automations AutomationsService
	// Broadcasts provides the broadcasts API. PHP equivalent: Resend\Client::$broadcasts.
	Broadcasts BroadcastsService
	// Contacts provides the contacts API. PHP equivalent: Resend\Client::$contacts.
	Contacts ContactsService
	// ContactProperties provides the contact-properties API. PHP equivalent: Resend\Client::$contactProperties.
	ContactProperties ContactPropertiesService
	// Domains provides the domains API. PHP equivalent: Resend\Client::$domains.
	Domains DomainsService
	// Events provides the events API. PHP equivalent: Resend\Client::$events.
	Events EventsService
	// Inboxes provides the inboxes API. PHP equivalent: Resend\Client::$inboxes.
	Inboxes InboxesService
	// Logs provides the logs API. PHP equivalent: Resend\Client::$logs.
	Logs LogsService
	// Segments provides the segments API. PHP equivalent: Resend\Client::$segments.
	Segments SegmentsService
	// Suppressions provides the suppressions API. PHP equivalent: Resend\Client::$suppressions.
	Suppressions SuppressionsService
	// Templates provides the templates API. PHP equivalent: Resend\Client::$templates.
	Templates TemplatesService
	// Topics provides the topics API. PHP equivalent: Resend\Client::$topics.
	Topics TopicsService
	// Usage provides the usage API. PHP equivalent: Resend\Client::$usage.
	Usage UsageService
	// Webhooks provides the webhooks API. PHP equivalent: Resend\Client::$webhooks.
	Webhooks WebhooksService
}

func newClient(t *transport) *Client {
	return &Client{
		Emails: EmailsService{
			t:           t,
			Attachments: EmailsAttachmentsService{t: t},
			Receiving: EmailsReceivingService{
				t:           t,
				Attachments: EmailsReceivingAttachmentsService{t: t},
			},
		},
		Batch:     BatchService{t: t},
		APIKeys:   APIKeysService{t: t},
		Audiences: AudiencesService{t: t},
		Automations: AutomationsService{
			t:    t,
			Runs: AutomationsRunsService{t: t},
		},
		Broadcasts: BroadcastsService{
			t:            t,
			ClickedLinks: BroadcastsClickedLinksService{t: t},
		},
		Contacts: ContactsService{
			t:        t,
			Imports:  ContactsImportsService{t: t},
			Segments: ContactsSegmentsService{t: t},
			Topics:   ContactsTopicsService{t: t},
		},
		ContactProperties: ContactPropertiesService{t: t},
		Domains: DomainsService{
			t:      t,
			Claims: DomainsClaimsService{t: t},
			Forge:  DomainsForgeService{t: t},
		},
		Events: EventsService{t: t},
		Inboxes: InboxesService{
			t:      t,
			Agent:  InboxesAgentService{t: t},
			Drafts: InboxesDraftsService{t: t},
			Labels: InboxesLabelsService{t: t},
			Threads: InboxesThreadsService{
				t:      t,
				Emails: InboxesThreadsEmailsService{t: t},
				Labels: InboxesThreadsLabelsService{t: t},
			},
		},
		Logs:     LogsService{t: t},
		Segments: SegmentsService{t: t},
		Suppressions: SuppressionsService{
			t:     t,
			Batch: SuppressionsBatchService{t: t},
		},
		Templates: TemplatesService{t: t},
		Topics:    TopicsService{t: t},
		Usage:     UsageService{t: t},
		Webhooks: WebhooksService{
			t: t,
			Events: WebhooksEventsService{
				t:        t,
				Attempts: WebhooksEventsAttemptsService{t: t},
			},
		},
	}
}
