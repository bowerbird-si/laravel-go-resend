package resend

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServiceRoutes(t *testing.T) {
	ctx := context.Background()
	const objectResponse = `{"id":"sample","new_attribute":123}`
	const listResponse = `{"object":"list","data":[{"id":"sample","new_attribute":123}],"has_more":true}`
	cases := []struct {
		name, method, path, response string
		call                         func(*Client) (any, error)
	}{
		{"Emails.Get", http.MethodGet, "/emails/id", objectResponse, func(c *Client) (any, error) { return c.Emails.Get(ctx, "id") }},
		{"Emails.List", http.MethodGet, "/emails", listResponse, func(c *Client) (any, error) { return c.Emails.List(ctx) }},
		{"Emails.Create", http.MethodPost, "/emails", objectResponse, func(c *Client) (any, error) {
			return c.Emails.Create(ctx, SendEmailRequest{To: []string{"recipient@example.test"}})
		}},
		{"Emails.Send", http.MethodPost, "/emails", objectResponse, func(c *Client) (any, error) {
			return c.Emails.Send(ctx, SendEmailRequest{To: []string{"recipient@example.test"}})
		}},
		{"Emails.Update", http.MethodPatch, "/emails/id", objectResponse, func(c *Client) (any, error) { return c.Emails.Update(ctx, "id", Resource{"name": "example"}) }},
		{"Emails.Cancel", http.MethodPost, "/emails/id/cancel", objectResponse, func(c *Client) (any, error) { return c.Emails.Cancel(ctx, "id") }},
		{"Emails.Share", http.MethodPost, "/emails/id/share", objectResponse, func(c *Client) (any, error) { return c.Emails.Share(ctx, "id") }},
		{"Emails.Metrics", http.MethodGet, "/emails/metrics", objectResponse, func(c *Client) (any, error) { return c.Emails.Metrics(ctx) }},
		{"Emails.Attachments.Get", http.MethodGet, "/emails/emailID/attachments/id", objectResponse, func(c *Client) (any, error) { return c.Emails.Attachments.Get(ctx, "emailID", "id") }},
		{"Emails.Attachments.List", http.MethodGet, "/emails/emailID/attachments", listResponse, func(c *Client) (any, error) { return c.Emails.Attachments.List(ctx, "emailID") }},
		{"Emails.Receiving.Get", http.MethodGet, "/emails/receiving/id", objectResponse, func(c *Client) (any, error) { return c.Emails.Receiving.Get(ctx, "id") }},
		{"Emails.Receiving.List", http.MethodGet, "/emails/receiving", listResponse, func(c *Client) (any, error) { return c.Emails.Receiving.List(ctx) }},
		{"Emails.Receiving.Attachments.Get", http.MethodGet, "/emails/receiving/emailID/attachments/id", objectResponse, func(c *Client) (any, error) { return c.Emails.Receiving.Attachments.Get(ctx, "emailID", "id") }},
		{"Emails.Receiving.Attachments.List", http.MethodGet, "/emails/receiving/emailID/attachments", listResponse, func(c *Client) (any, error) { return c.Emails.Receiving.Attachments.List(ctx, "emailID") }},
		{"Batch.Create", http.MethodPost, "/emails/batch", listResponse, func(c *Client) (any, error) {
			return c.Batch.Create(ctx, []SendEmailRequest{{To: []string{"recipient@example.test"}}})
		}},
		{"Batch.Send", http.MethodPost, "/emails/batch", listResponse, func(c *Client) (any, error) {
			return c.Batch.Send(ctx, []SendEmailRequest{{To: []string{"recipient@example.test"}}})
		}},
		{"APIKeys.Create", http.MethodPost, "/api-keys", objectResponse, func(c *Client) (any, error) { return c.APIKeys.Create(ctx, Resource{"name": "example"}) }},
		{"APIKeys.List", http.MethodGet, "/api-keys", listResponse, func(c *Client) (any, error) { return c.APIKeys.List(ctx) }},
		{"APIKeys.Update", http.MethodPatch, "/api-keys/id", objectResponse, func(c *Client) (any, error) { return c.APIKeys.Update(ctx, "id", Resource{"name": "example"}) }},
		{"APIKeys.Remove", http.MethodDelete, "/api-keys/id", objectResponse, func(c *Client) (any, error) { return c.APIKeys.Remove(ctx, "id") }},
		{"Audiences.Get", http.MethodGet, "/audiences/id", objectResponse, func(c *Client) (any, error) { return c.Audiences.Get(ctx, "id") }},
		{"Audiences.Create", http.MethodPost, "/audiences", objectResponse, func(c *Client) (any, error) { return c.Audiences.Create(ctx, Resource{"name": "example"}) }},
		{"Audiences.List", http.MethodGet, "/audiences", listResponse, func(c *Client) (any, error) { return c.Audiences.List(ctx) }},
		{"Audiences.Remove", http.MethodDelete, "/audiences/id", objectResponse, func(c *Client) (any, error) { return c.Audiences.Remove(ctx, "id") }},
		{"Automations.Get", http.MethodGet, "/automations/id", objectResponse, func(c *Client) (any, error) { return c.Automations.Get(ctx, "id") }},
		{"Automations.Create", http.MethodPost, "/automations", objectResponse, func(c *Client) (any, error) { return c.Automations.Create(ctx, Resource{"name": "example"}) }},
		{"Automations.List", http.MethodGet, "/automations", listResponse, func(c *Client) (any, error) { return c.Automations.List(ctx) }},
		{"Automations.Update", http.MethodPatch, "/automations/id", objectResponse, func(c *Client) (any, error) { return c.Automations.Update(ctx, "id", Resource{"name": "example"}) }},
		{"Automations.Remove", http.MethodDelete, "/automations/id", objectResponse, func(c *Client) (any, error) { return c.Automations.Remove(ctx, "id") }},
		{"Automations.Duplicate", http.MethodPost, "/automations/id/duplicate", objectResponse, func(c *Client) (any, error) { return c.Automations.Duplicate(ctx, "id") }},
		{"Automations.Stop", http.MethodPost, "/automations/id/stop", objectResponse, func(c *Client) (any, error) { return c.Automations.Stop(ctx, "id") }},
		{"Automations.Runs.Get", http.MethodGet, "/automations/automationID/runs/id", objectResponse, func(c *Client) (any, error) { return c.Automations.Runs.Get(ctx, "automationID", "id") }},
		{"Automations.Runs.List", http.MethodGet, "/automations/automationID/runs", listResponse, func(c *Client) (any, error) { return c.Automations.Runs.List(ctx, "automationID") }},
		{"Broadcasts.Get", http.MethodGet, "/broadcasts/id", objectResponse, func(c *Client) (any, error) { return c.Broadcasts.Get(ctx, "id") }},
		{"Broadcasts.Create", http.MethodPost, "/broadcasts", objectResponse, func(c *Client) (any, error) { return c.Broadcasts.Create(ctx, Resource{"name": "example"}) }},
		{"Broadcasts.List", http.MethodGet, "/broadcasts", listResponse, func(c *Client) (any, error) { return c.Broadcasts.List(ctx) }},
		{"Broadcasts.Update", http.MethodPatch, "/broadcasts/id", objectResponse, func(c *Client) (any, error) { return c.Broadcasts.Update(ctx, "id", Resource{"name": "example"}) }},
		{"Broadcasts.Cancel", http.MethodPost, "/broadcasts/id/cancel", objectResponse, func(c *Client) (any, error) { return c.Broadcasts.Cancel(ctx, "id") }},
		{"Broadcasts.Duplicate", http.MethodPost, "/broadcasts/id/duplicate", objectResponse, func(c *Client) (any, error) { return c.Broadcasts.Duplicate(ctx, "id") }},
		{"Broadcasts.Remove", http.MethodDelete, "/broadcasts/id", objectResponse, func(c *Client) (any, error) { return c.Broadcasts.Remove(ctx, "id") }},
		{"Broadcasts.Recipients", http.MethodGet, "/broadcasts/id/recipients", listResponse, func(c *Client) (any, error) { return c.Broadcasts.Recipients(ctx, "id") }},
		{"Broadcasts.Send", http.MethodPost, "/broadcasts/id/send", objectResponse, func(c *Client) (any, error) { return c.Broadcasts.Send(ctx, "id", Resource{"name": "example"}) }},
		{"Broadcasts.ClickedLinks.List", http.MethodGet, "/broadcasts/broadcastID/clicked-links", listResponse, func(c *Client) (any, error) { return c.Broadcasts.ClickedLinks.List(ctx, "broadcastID") }},
		{"Contacts.Get", http.MethodGet, "/contacts/contact+test@example.test", objectResponse, func(c *Client) (any, error) { return c.Contacts.Get(ctx, "contact+test@example.test") }},
		{"Contacts.Create", http.MethodPost, "/contacts", objectResponse, func(c *Client) (any, error) { return c.Contacts.Create(ctx, Resource{"name": "example"}) }},
		{"Contacts.Update", http.MethodPatch, "/contacts/contact+test@example.test", objectResponse, func(c *Client) (any, error) {
			return c.Contacts.Update(ctx, "contact+test@example.test", Resource{"name": "example"})
		}},
		{"Contacts.Remove", http.MethodDelete, "/contacts/contact+test@example.test", objectResponse, func(c *Client) (any, error) { return c.Contacts.Remove(ctx, "contact+test@example.test") }},
		{"Contacts.List", http.MethodGet, "/contacts", listResponse, func(c *Client) (any, error) { return c.Contacts.List(ctx) }},
		{"Contacts.Imports.Get", http.MethodGet, "/contacts/imports/id", objectResponse, func(c *Client) (any, error) { return c.Contacts.Imports.Get(ctx, "id") }},
		{"Contacts.Imports.List", http.MethodGet, "/contacts/imports", listResponse, func(c *Client) (any, error) { return c.Contacts.Imports.List(ctx) }},
		{"Contacts.Imports.Create", http.MethodPost, "/contacts/imports", objectResponse, func(c *Client) (any, error) {
			return c.Contacts.Imports.Create(ctx, Resource{"file": UploadFile{Filename: "contacts.csv", Reader: strings.NewReader("email\ncontact@example.test\n")}, "segments": []string{"segmentID"}, "upsert": true})
		}},
		{"Contacts.Segments.List", http.MethodGet, "/contacts/contactID/segments", listResponse, func(c *Client) (any, error) { return c.Contacts.Segments.List(ctx, "contactID") }},
		{"Contacts.Segments.Remove", http.MethodDelete, "/contacts/contactID/segments/segmentID", objectResponse, func(c *Client) (any, error) { return c.Contacts.Segments.Remove(ctx, "contactID", "segmentID") }},
		{"Contacts.Segments.Add", http.MethodPost, "/contacts/contactID/segments/segmentID", objectResponse, func(c *Client) (any, error) { return c.Contacts.Segments.Add(ctx, "contactID", "segmentID") }},
		{"Contacts.Topics.List", http.MethodGet, "/contacts/contactID/topics", listResponse, func(c *Client) (any, error) { return c.Contacts.Topics.List(ctx, "contactID") }},
		{"Contacts.Topics.Get", http.MethodGet, "/contacts/contactID/topics", listResponse, func(c *Client) (any, error) { return c.Contacts.Topics.Get(ctx, "contactID") }},
		{"Contacts.Topics.Update", http.MethodPatch, "/contacts/contactID/topics", objectResponse, func(c *Client) (any, error) {
			return c.Contacts.Topics.Update(ctx, "contactID", []Resource{{"id": "top_01", "subscription": "opt_in"}})
		}},
		{"ContactProperties.Get", http.MethodGet, "/contact-properties/id", objectResponse, func(c *Client) (any, error) { return c.ContactProperties.Get(ctx, "id") }},
		{"ContactProperties.Create", http.MethodPost, "/contact-properties", objectResponse, func(c *Client) (any, error) { return c.ContactProperties.Create(ctx, Resource{"name": "example"}) }},
		{"ContactProperties.List", http.MethodGet, "/contact-properties", listResponse, func(c *Client) (any, error) { return c.ContactProperties.List(ctx) }},
		{"ContactProperties.Update", http.MethodPatch, "/contact-properties/id", objectResponse, func(c *Client) (any, error) {
			return c.ContactProperties.Update(ctx, "id", Resource{"name": "example"})
		}},
		{"ContactProperties.Remove", http.MethodDelete, "/contact-properties/id", objectResponse, func(c *Client) (any, error) { return c.ContactProperties.Remove(ctx, "id") }},
		{"Domains.Get", http.MethodGet, "/domains/id", objectResponse, func(c *Client) (any, error) { return c.Domains.Get(ctx, "id") }},
		{"Domains.Create", http.MethodPost, "/domains", objectResponse, func(c *Client) (any, error) { return c.Domains.Create(ctx, Resource{"name": "example"}) }},
		{"Domains.List", http.MethodGet, "/domains", listResponse, func(c *Client) (any, error) { return c.Domains.List(ctx) }},
		{"Domains.Update", http.MethodPatch, "/domains/id", objectResponse, func(c *Client) (any, error) { return c.Domains.Update(ctx, "id", Resource{"name": "example"}) }},
		{"Domains.Remove", http.MethodDelete, "/domains/id", objectResponse, func(c *Client) (any, error) { return c.Domains.Remove(ctx, "id") }},
		{"Domains.Verify", http.MethodPost, "/domains/domainID/verify", objectResponse, func(c *Client) (any, error) { return c.Domains.Verify(ctx, "domainID") }},
		{"Domains.Claims.Get", http.MethodGet, "/domains/domainID/claims", objectResponse, func(c *Client) (any, error) { return c.Domains.Claims.Get(ctx, "domainID") }},
		{"Domains.Claims.Create", http.MethodPost, "/domains/claims", objectResponse, func(c *Client) (any, error) { return c.Domains.Claims.Create(ctx, Resource{"name": "example"}) }},
		{"Domains.Claims.Verify", http.MethodPost, "/domains/domainID/claims/verify", objectResponse, func(c *Client) (any, error) { return c.Domains.Claims.Verify(ctx, "domainID") }},
		{"Domains.Forge.Enable", http.MethodPost, "/domains/domainID/forge", objectResponse, func(c *Client) (any, error) { return c.Domains.Forge.Enable(ctx, "domainID") }},
		{"Events.Get", http.MethodGet, "/events/identifier", objectResponse, func(c *Client) (any, error) { return c.Events.Get(ctx, "identifier") }},
		{"Events.Create", http.MethodPost, "/events", objectResponse, func(c *Client) (any, error) { return c.Events.Create(ctx, Resource{"name": "example"}) }},
		{"Events.List", http.MethodGet, "/events", listResponse, func(c *Client) (any, error) { return c.Events.List(ctx) }},
		{"Events.Update", http.MethodPatch, "/events/identifier", objectResponse, func(c *Client) (any, error) { return c.Events.Update(ctx, "identifier", Resource{"name": "example"}) }},
		{"Events.Remove", http.MethodDelete, "/events/identifier", objectResponse, func(c *Client) (any, error) { return c.Events.Remove(ctx, "identifier") }},
		{"Events.Send", http.MethodPost, "/events/send", objectResponse, func(c *Client) (any, error) {
			return c.Events.Send(ctx, Resource{"event": "example", "email": "contact@example.test"}, RequestOptions{IdempotencyKey: "event-key"})
		}},
		{"Inboxes.Get", http.MethodGet, "/inboxes/team%2Binbox%40example.test", objectResponse, func(c *Client) (any, error) { return c.Inboxes.Get(ctx, "team+inbox@example.test") }},
		{"Inboxes.Create", http.MethodPost, "/inboxes", objectResponse, func(c *Client) (any, error) { return c.Inboxes.Create(ctx, Resource{"name": "example"}) }},
		{"Inboxes.List", http.MethodGet, "/inboxes", listResponse, func(c *Client) (any, error) { return c.Inboxes.List(ctx) }},
		{"Inboxes.Update", http.MethodPatch, "/inboxes/team%2Binbox%40example.test", objectResponse, func(c *Client) (any, error) {
			return c.Inboxes.Update(ctx, "team+inbox@example.test", Resource{"name": "example"})
		}},
		{"Inboxes.Remove", http.MethodDelete, "/inboxes/team%2Binbox%40example.test", objectResponse, func(c *Client) (any, error) { return c.Inboxes.Remove(ctx, "team+inbox@example.test") }},
		{"Inboxes.Agent.Get", http.MethodGet, "/inboxes/team%2Binbox%40example.test/agent", objectResponse, func(c *Client) (any, error) { return c.Inboxes.Agent.Get(ctx, "team+inbox@example.test") }},
		{"Inboxes.Agent.Update", http.MethodPatch, "/inboxes/team%2Binbox%40example.test/agent", objectResponse, func(c *Client) (any, error) {
			return c.Inboxes.Agent.Update(ctx, "team+inbox@example.test", Resource{"name": "example"})
		}},
		{"Inboxes.Drafts.Get", http.MethodGet, "/inboxes/team%2Binbox%40example.test/drafts/draftID", objectResponse, func(c *Client) (any, error) { return c.Inboxes.Drafts.Get(ctx, "team+inbox@example.test", "draftID") }},
		{"Inboxes.Drafts.List", http.MethodGet, "/inboxes/team%2Binbox%40example.test/drafts", listResponse, func(c *Client) (any, error) { return c.Inboxes.Drafts.List(ctx, "team+inbox@example.test") }},
		{"Inboxes.Drafts.Update", http.MethodPatch, "/inboxes/team%2Binbox%40example.test/drafts/draftID", objectResponse, func(c *Client) (any, error) {
			return c.Inboxes.Drafts.Update(ctx, "team+inbox@example.test", "draftID", Resource{"name": "example"})
		}},
		{"Inboxes.Drafts.Remove", http.MethodDelete, "/inboxes/team%2Binbox%40example.test/drafts/draftID", objectResponse, func(c *Client) (any, error) {
			return c.Inboxes.Drafts.Remove(ctx, "team+inbox@example.test", "draftID")
		}},
		{"Inboxes.Drafts.Create", http.MethodPost, "/inboxes/team%2Binbox%40example.test/drafts", objectResponse, func(c *Client) (any, error) {
			return c.Inboxes.Drafts.Create(ctx, "team+inbox@example.test", Resource{"name": "example"})
		}},
		{"Inboxes.Drafts.Send", http.MethodPost, "/inboxes/team%2Binbox%40example.test/drafts/draftID/send", objectResponse, func(c *Client) (any, error) {
			return c.Inboxes.Drafts.Send(ctx, "team+inbox@example.test", "draftID", Resource{"name": "example"})
		}},
		{"Inboxes.Labels.Create", http.MethodPost, "/inboxes/team%2Binbox%40example.test/labels", objectResponse, func(c *Client) (any, error) {
			return c.Inboxes.Labels.Create(ctx, "team+inbox@example.test", Resource{"name": "example"})
		}},
		{"Inboxes.Labels.Update", http.MethodPatch, "/inboxes/team%2Binbox%40example.test/labels/labelID", objectResponse, func(c *Client) (any, error) {
			return c.Inboxes.Labels.Update(ctx, "team+inbox@example.test", "labelID", Resource{"name": "example"})
		}},
		{"Inboxes.Labels.Remove", http.MethodDelete, "/inboxes/team%2Binbox%40example.test/labels/labelID", objectResponse, func(c *Client) (any, error) {
			return c.Inboxes.Labels.Remove(ctx, "team+inbox@example.test", "labelID")
		}},
		{"Inboxes.Labels.List", http.MethodGet, "/inboxes/team%2Binbox%40example.test/labels", listResponse, func(c *Client) (any, error) { return c.Inboxes.Labels.List(ctx, "team+inbox@example.test") }},
		{"Inboxes.Threads.Get", http.MethodGet, "/inboxes/team%2Binbox%40example.test/threads/threadID", objectResponse, func(c *Client) (any, error) { return c.Inboxes.Threads.Get(ctx, "team+inbox@example.test", "threadID") }},
		{"Inboxes.Threads.Update", http.MethodPatch, "/inboxes/team%2Binbox%40example.test/threads/threadID", objectResponse, func(c *Client) (any, error) {
			return c.Inboxes.Threads.Update(ctx, "team+inbox@example.test", "threadID", Resource{"name": "example"})
		}},
		{"Inboxes.Threads.Remove", http.MethodDelete, "/inboxes/team%2Binbox%40example.test/threads/threadID", objectResponse, func(c *Client) (any, error) {
			return c.Inboxes.Threads.Remove(ctx, "team+inbox@example.test", "threadID")
		}},
		{"Inboxes.Threads.List", http.MethodGet, "/inboxes/team%2Binbox%40example.test/threads", listResponse, func(c *Client) (any, error) { return c.Inboxes.Threads.List(ctx, "team+inbox@example.test") }},
		{"Inboxes.Threads.Search", http.MethodGet, "/inboxes/team%2Binbox%40example.test/threads/search", listResponse, func(c *Client) (any, error) { return c.Inboxes.Threads.Search(ctx, "team+inbox@example.test") }},
		{"Inboxes.Threads.Emails.Get", http.MethodGet, "/inboxes/team%2Binbox%40example.test/threads/threadID/emails/emailID", objectResponse, func(c *Client) (any, error) {
			return c.Inboxes.Threads.Emails.Get(ctx, "team+inbox@example.test", "threadID", "emailID")
		}},
		{"Inboxes.Threads.Emails.List", http.MethodGet, "/inboxes/team%2Binbox%40example.test/threads/threadID/emails", listResponse, func(c *Client) (any, error) {
			return c.Inboxes.Threads.Emails.List(ctx, "team+inbox@example.test", "threadID")
		}},
		{"Inboxes.Threads.Emails.Reply", http.MethodPost, "/inboxes/team%2Binbox%40example.test/threads/threadID/emails/emailID/reply", objectResponse, func(c *Client) (any, error) {
			return c.Inboxes.Threads.Emails.Reply(ctx, "team+inbox@example.test", "threadID", "emailID", Resource{"name": "example"})
		}},
		{"Inboxes.Threads.Emails.Forward", http.MethodPost, "/inboxes/team%2Binbox%40example.test/threads/threadID/emails/emailID/forward", objectResponse, func(c *Client) (any, error) {
			return c.Inboxes.Threads.Emails.Forward(ctx, "team+inbox@example.test", "threadID", "emailID", Resource{"name": "example"})
		}},
		{"Inboxes.Threads.Labels.Add", http.MethodPost, "/inboxes/team%2Binbox%40example.test/threads/threadID/labels", listResponse, func(c *Client) (any, error) {
			return c.Inboxes.Threads.Labels.Add(ctx, "team+inbox@example.test", "threadID", Resource{"name": "example"})
		}},
		{"Inboxes.Threads.Labels.Set", http.MethodPut, "/inboxes/team%2Binbox%40example.test/threads/threadID/labels", listResponse, func(c *Client) (any, error) {
			return c.Inboxes.Threads.Labels.Set(ctx, "team+inbox@example.test", "threadID", Resource{"name": "example"})
		}},
		{"Inboxes.Threads.Labels.Remove", http.MethodDelete, "/inboxes/team%2Binbox%40example.test/threads/threadID/labels/labelID", listResponse, func(c *Client) (any, error) {
			return c.Inboxes.Threads.Labels.Remove(ctx, "team+inbox@example.test", "threadID", "labelID")
		}},
		{"Logs.Get", http.MethodGet, "/logs/id", objectResponse, func(c *Client) (any, error) { return c.Logs.Get(ctx, "id") }},
		{"Logs.List", http.MethodGet, "/logs", listResponse, func(c *Client) (any, error) { return c.Logs.List(ctx) }},
		{"Segments.Get", http.MethodGet, "/segments/id", objectResponse, func(c *Client) (any, error) { return c.Segments.Get(ctx, "id") }},
		{"Segments.Create", http.MethodPost, "/segments", objectResponse, func(c *Client) (any, error) { return c.Segments.Create(ctx, Resource{"name": "example"}) }},
		{"Segments.List", http.MethodGet, "/segments", listResponse, func(c *Client) (any, error) { return c.Segments.List(ctx) }},
		{"Segments.Update", http.MethodPatch, "/segments/id", objectResponse, func(c *Client) (any, error) { return c.Segments.Update(ctx, "id", Resource{"name": "example"}) }},
		{"Segments.Remove", http.MethodDelete, "/segments/id", objectResponse, func(c *Client) (any, error) { return c.Segments.Remove(ctx, "id") }},
		{"Suppressions.Get", http.MethodGet, "/suppressions/contact+test@example.test", objectResponse, func(c *Client) (any, error) { return c.Suppressions.Get(ctx, "contact+test@example.test") }},
		{"Suppressions.List", http.MethodGet, "/suppressions", listResponse, func(c *Client) (any, error) { return c.Suppressions.List(ctx) }},
		{"Suppressions.Remove", http.MethodDelete, "/suppressions/contact+test@example.test", objectResponse, func(c *Client) (any, error) { return c.Suppressions.Remove(ctx, "contact+test@example.test") }},
		{"Suppressions.Add", http.MethodPost, "/suppressions", objectResponse, func(c *Client) (any, error) { return c.Suppressions.Add(ctx, Resource{"name": "example"}) }},
		{"Suppressions.Batch.Add", http.MethodPost, "/suppressions/batch/add", listResponse, func(c *Client) (any, error) { return c.Suppressions.Batch.Add(ctx, Resource{"name": "example"}) }},
		{"Suppressions.Batch.Remove", http.MethodPost, "/suppressions/batch/remove", listResponse, func(c *Client) (any, error) {
			return c.Suppressions.Batch.Remove(ctx, Resource{"ids": []string{"example"}})
		}},
		{"Templates.Get", http.MethodGet, "/templates/id", objectResponse, func(c *Client) (any, error) { return c.Templates.Get(ctx, "id") }},
		{"Templates.Create", http.MethodPost, "/templates", objectResponse, func(c *Client) (any, error) { return c.Templates.Create(ctx, Resource{"name": "example"}) }},
		{"Templates.List", http.MethodGet, "/templates", listResponse, func(c *Client) (any, error) { return c.Templates.List(ctx) }},
		{"Templates.Update", http.MethodPatch, "/templates/id", objectResponse, func(c *Client) (any, error) { return c.Templates.Update(ctx, "id", Resource{"name": "example"}) }},
		{"Templates.Remove", http.MethodDelete, "/templates/id", objectResponse, func(c *Client) (any, error) { return c.Templates.Remove(ctx, "id") }},
		{"Templates.Publish", http.MethodPost, "/templates/id/publish", objectResponse, func(c *Client) (any, error) { return c.Templates.Publish(ctx, "id") }},
		{"Templates.Duplicate", http.MethodPost, "/templates/id/duplicate", objectResponse, func(c *Client) (any, error) { return c.Templates.Duplicate(ctx, "id") }},
		{"Topics.Get", http.MethodGet, "/topics/id", objectResponse, func(c *Client) (any, error) { return c.Topics.Get(ctx, "id") }},
		{"Topics.List", http.MethodGet, "/topics", listResponse, func(c *Client) (any, error) { return c.Topics.List(ctx) }},
		{"Topics.Update", http.MethodPatch, "/topics/id", objectResponse, func(c *Client) (any, error) { return c.Topics.Update(ctx, "id", Resource{"name": "example"}) }},
		{"Topics.Remove", http.MethodDelete, "/topics/id", objectResponse, func(c *Client) (any, error) { return c.Topics.Remove(ctx, "id") }},
		{"Topics.Create", http.MethodPost, "/topics", objectResponse, func(c *Client) (any, error) { return c.Topics.Create(ctx, Resource{"name": "example"}) }},
		{"Usage.Get", http.MethodGet, "/usage", objectResponse, func(c *Client) (any, error) { return c.Usage.Get(ctx) }},
		{"Webhooks.Get", http.MethodGet, "/webhooks/id", objectResponse, func(c *Client) (any, error) { return c.Webhooks.Get(ctx, "id") }},
		{"Webhooks.Create", http.MethodPost, "/webhooks", objectResponse, func(c *Client) (any, error) { return c.Webhooks.Create(ctx, Resource{"name": "example"}) }},
		{"Webhooks.List", http.MethodGet, "/webhooks", listResponse, func(c *Client) (any, error) { return c.Webhooks.List(ctx) }},
		{"Webhooks.Update", http.MethodPatch, "/webhooks/id", objectResponse, func(c *Client) (any, error) { return c.Webhooks.Update(ctx, "id", Resource{"name": "example"}) }},
		{"Webhooks.Remove", http.MethodDelete, "/webhooks/id", objectResponse, func(c *Client) (any, error) { return c.Webhooks.Remove(ctx, "id") }},
		{"Webhooks.RotateSigningSecret", http.MethodPost, "/webhooks/id/signing-secret/rotate", objectResponse, func(c *Client) (any, error) { return c.Webhooks.RotateSigningSecret(ctx, "id") }},
		{"Webhooks.Events.Get", http.MethodGet, "/webhooks/webhookID/events/eventID", objectResponse, func(c *Client) (any, error) { return c.Webhooks.Events.Get(ctx, "webhookID", "eventID") }},
		{"Webhooks.Events.List", http.MethodGet, "/webhooks/webhookID/events", listResponse, func(c *Client) (any, error) { return c.Webhooks.Events.List(ctx, "webhookID") }},
		{"Webhooks.Events.Replay", http.MethodPost, "/webhooks/webhookID/events/eventID/replay", objectResponse, func(c *Client) (any, error) { return c.Webhooks.Events.Replay(ctx, "webhookID", "eventID") }},
		{"Webhooks.Events.Attempts.List", http.MethodGet, "/webhooks/webhookID/events/eventID/attempts", listResponse, func(c *Client) (any, error) { return c.Webhooks.Events.Attempts.List(ctx, "webhookID", "eventID") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tc.method || r.URL.EscapedPath() != "/api"+tc.path {
					t.Errorf("got %s %s, want %s /api%s", r.Method, r.URL.EscapedPath(), tc.method, tc.path)
				}
				if r.Header.Get("Authorization") != "Bearer example-key" || r.Header.Get("User-Agent") != "laravel-go-resend/"+Version {
					t.Error("missing SDK headers")
				}
				if tc.name == "Contacts.Imports.Create" {
					checkImport(t, r)
				} else if tc.method == http.MethodPost || tc.method == http.MethodPatch || tc.method == http.MethodPut {
					data, err := io.ReadAll(r.Body)
					if err != nil || r.Header.Get("Content-Type") != "application/json" || !json.Valid(data) {
						t.Errorf("expected JSON request, got %q (%v)", data, err)
					}
					if strings.HasPrefix(tc.name, "Batch.") {
						if r.Header.Get("X-Batch-Validation") != "strict" || !strings.HasPrefix(string(data), "[") {
							t.Error("expected a batch array and strict validation")
						}
					} else if tc.name == "Contacts.Topics.Update" {
						if !strings.HasPrefix(string(data), "[") {
							t.Error("expected a JSON array")
						}
					} else if !strings.HasPrefix(string(data), "{") {
						t.Error("expected a JSON object")
					}
					if tc.name == "Events.Send" && r.Header.Get("Idempotency-Key") != "event-key" {
						t.Error("missing idempotency key")
					}
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, tc.response)
			}))
			defer srv.Close()
			c, err := New("example-key", WithBaseURL(srv.URL+"/api"))
			if err != nil {
				t.Fatal(err)
			}
			got, err := tc.call(c)
			if err != nil || got == nil {
				t.Fatalf("got %v, %v", got, err)
			}
		})
	}
}

func checkImport(t *testing.T, r *http.Request) {
	t.Helper()
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		t.Error(err)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		t.Error(err)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil || header.Filename != "contacts.csv" || string(data) != "email\ncontact@example.test\n" || r.FormValue("segments") != `["segmentID"]` || r.FormValue("upsert") != "1" {
		t.Errorf("unexpected import %q, %q, %v", header.Filename, data, err)
	}
}
