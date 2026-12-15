// Package resend provides a Go client for the Resend API and verifies
// Resend webhook signatures. PHP equivalent: resend/resend-php v1.20.0.
//
// Use New or NewFromEnv to construct a client, then call a service such as
// client.Emails.Send. Use NewWebhookVerifier to verify raw webhook payloads.
package resend
