package stripe

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// CallbackFunc is run when an event of a registered type is received.
type CallbackFunc = func(context.Context, EventNotificationContainer, *Client) error

// FallbackCallbackFunc is run when an event is received that does not match any registered type. It contains additional details about the unhandled event (as compared to a CallbackFunc).
type FallbackCallbackFunc = func(context.Context, EventNotificationContainer, *Client, UnhandledNotificationDetails) error

// PreHandleFunc is the function type registered via PreHandle.
type PreHandleFunc = func(context.Context, EventNotificationContainer, *Client) (bool, error)

type UnhandledNotificationDetails struct {
	// IsKnownEventType indicates whether the unhandled event is of a known type (i.e., it has a defined struct in the SDK) or is completely unknown.
	IsKnownEventType bool
}

// eventNotificationHandlerBase holds the shared registration and dispatch machinery
// shared by the two user-facing event handlers.
type eventNotificationHandlerBase struct {
	client           *Client
	eventHandlers    map[string]CallbackFunc
	hasHandledEvent  bool
	fallbackCallback FallbackCallbackFunc
	preHandleFunc    PreHandleFunc
}

// newEventNotificationHandlerBase builds the shared handler state used by both the
// verifying and non-verifying constructors.
func newEventNotificationHandlerBase(client *Client, fallbackCallback FallbackCallbackFunc) *eventNotificationHandlerBase {
	return &eventNotificationHandlerBase{
		client:           client,
		eventHandlers:    make(map[string]CallbackFunc),
		hasHandledEvent:  false,
		fallbackCallback: fallbackCallback,
	}
}

// EventNotificationHandler routes incoming Stripe event notifications to registered handlers based on event type.
type EventNotificationHandler struct {
	*eventNotificationHandlerBase
	webhookSecret string
}

// Format implements [fmt.Formatter] for values and pointers so printing the
// handler with fmt or slog's TextHandler doesn't write out its signing secret.
func (h EventNotificationHandler) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.EventNotificationHandler{...}")
}

func NewEventNotificationHandler(client *Client, webhookSecret string, fallbackCallback FallbackCallbackFunc) *EventNotificationHandler {
	if strings.Trim(webhookSecret, " \t\r\n\f\v") == "" {
		panic("webhookSecret must be a non-empty string")
	}
	return &EventNotificationHandler{
		eventNotificationHandlerBase: newEventNotificationHandlerBase(client, fallbackCallback),
		webhookSecret:                webhookSecret,
	}
}

// assertCanRegister reports an error if callbacks can no longer be registered. Callbacks are
// expected to be registered once on startup, so registering anything after handling has begun
// indicates a bug.
//
// intentionally not worried about concurrency because we expect all registrations to happen
// synchronously on startup, so it'll only be read after it's done being written.
func (h *eventNotificationHandlerBase) assertCanRegister() error {
	if h.hasHandledEvent {
		return fmt.Errorf("cannot register new callbacks after an event has been handled. This is indicative of a bug.")
	}

	return nil
}

func (h *eventNotificationHandlerBase) register(eventType string, callback CallbackFunc) error {
	if err := h.assertCanRegister(); err != nil {
		return err
	}

	if h.eventHandlers[eventType] != nil {
		return fmt.Errorf("callback for event type %q is already registered", eventType)
	}

	h.eventHandlers[eventType] = callback
	return nil
}

// PreHandle registers a function that will be run before any event-specific callbacks. A useful
// place to store event-agnostic logic, such as logging or checking for duplicate event deliveries
// (https://docs.stripe.com/webhooks#handle-duplicate-events).
//
// Returning true causes handling to continue as normal; returning false returns from Handle()
// immediately, so neither the registered callback nor the fallback callback are called. A non-nil
// error aborts handling and is returned from Handle().
func (h *eventNotificationHandlerBase) PreHandle(callback PreHandleFunc) error {
	if err := h.assertCanRegister(); err != nil {
		return err
	}

	if h.preHandleFunc != nil {
		return fmt.Errorf("a PreHandle callback is already registered")
	}

	h.preHandleFunc = callback
	return nil
}

// RegisteredEventTypes returns a sorted list of all event types with registered handlers
func (h *eventNotificationHandlerBase) RegisteredEventTypes() []string {
	types := make([]string, 0, len(h.eventHandlers))
	for eventType := range h.eventHandlers {
		types = append(types, eventType)
	}
	sort.Strings(types)
	return types
}

func registerTypedHandler[T EventNotificationContainer](
	r *eventNotificationHandlerBase,
	eventType string,
	handler func(context.Context, T, *Client) error,
) error {
	wrapper := func(ctx context.Context, notif EventNotificationContainer, client *Client) error {
		typedNotif, ok := notif.(T)
		if !ok {
			// Use a zero value to get the type name for the error message
			var zero T
			return fmt.Errorf("failed to cast notification to %T", zero)
		}
		return handler(ctx, typedNotif, client)
	}
	return r.register(eventType, wrapper)
}

// event-handler-methods: The beginning of the section generated from our OpenAPI spec

// OnV1AccountApplicationAuthorized registers a callback to handle notifications about the "v1.account.application.authorized" event.
func (h *eventNotificationHandlerBase) OnV1AccountApplicationAuthorized(callback func(ctx context.Context, notif *V1AccountApplicationAuthorizedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.account.application.authorized", callback)
}

// OnV1AccountApplicationDeauthorized registers a callback to handle notifications about the "v1.account.application.deauthorized" event.
func (h *eventNotificationHandlerBase) OnV1AccountApplicationDeauthorized(callback func(ctx context.Context, notif *V1AccountApplicationDeauthorizedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.account.application.deauthorized", callback)
}

// OnV1AccountBusinessTypeChanged registers a callback to handle notifications about the "v1.account.business_type_changed" event.
func (h *eventNotificationHandlerBase) OnV1AccountBusinessTypeChanged(callback func(ctx context.Context, notif *V1AccountBusinessTypeChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.account.business_type_changed", callback)
}

// OnV1AccountDetailsSubmitted registers a callback to handle notifications about the "v1.account.details_submitted" event.
func (h *eventNotificationHandlerBase) OnV1AccountDetailsSubmitted(callback func(ctx context.Context, notif *V1AccountDetailsSubmittedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.account.details_submitted", callback)
}

// OnV1AccountExternalAccountCreated registers a callback to handle notifications about the "v1.account.external_account.created" event.
func (h *eventNotificationHandlerBase) OnV1AccountExternalAccountCreated(callback func(ctx context.Context, notif *V1AccountExternalAccountCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.account.external_account.created", callback)
}

// OnV1AccountExternalAccountDefaultForCurrencyChanged registers a callback to handle notifications about the "v1.account.external_account.default_for_currency_changed" event.
func (h *eventNotificationHandlerBase) OnV1AccountExternalAccountDefaultForCurrencyChanged(callback func(ctx context.Context, notif *V1AccountExternalAccountDefaultForCurrencyChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.account.external_account.default_for_currency_changed", callback)
}

// OnV1AccountExternalAccountDeleted registers a callback to handle notifications about the "v1.account.external_account.deleted" event.
func (h *eventNotificationHandlerBase) OnV1AccountExternalAccountDeleted(callback func(ctx context.Context, notif *V1AccountExternalAccountDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.account.external_account.deleted", callback)
}

// OnV1AccountExternalAccountErrored registers a callback to handle notifications about the "v1.account.external_account.errored" event.
func (h *eventNotificationHandlerBase) OnV1AccountExternalAccountErrored(callback func(ctx context.Context, notif *V1AccountExternalAccountErroredEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.account.external_account.errored", callback)
}

// OnV1AccountExternalAccountPayoutMethodAdded registers a callback to handle notifications about the "v1.account.external_account.payout_method_added" event.
func (h *eventNotificationHandlerBase) OnV1AccountExternalAccountPayoutMethodAdded(callback func(ctx context.Context, notif *V1AccountExternalAccountPayoutMethodAddedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.account.external_account.payout_method_added", callback)
}

// OnV1AccountExternalAccountPayoutMethodRemoved registers a callback to handle notifications about the "v1.account.external_account.payout_method_removed" event.
func (h *eventNotificationHandlerBase) OnV1AccountExternalAccountPayoutMethodRemoved(callback func(ctx context.Context, notif *V1AccountExternalAccountPayoutMethodRemovedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.account.external_account.payout_method_removed", callback)
}

// OnV1AccountExternalAccountTokenizedAccountNumberDeactivated registers a callback to handle notifications about the "v1.account.external_account.tokenized_account_number_deactivated" event.
func (h *eventNotificationHandlerBase) OnV1AccountExternalAccountTokenizedAccountNumberDeactivated(callback func(ctx context.Context, notif *V1AccountExternalAccountTokenizedAccountNumberDeactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.account.external_account.tokenized_account_number_deactivated", callback)
}

// OnV1AccountExternalAccountUpdated registers a callback to handle notifications about the "v1.account.external_account.updated" event.
func (h *eventNotificationHandlerBase) OnV1AccountExternalAccountUpdated(callback func(ctx context.Context, notif *V1AccountExternalAccountUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.account.external_account.updated", callback)
}

// OnV1AccountExternalAccountVerificationFailed registers a callback to handle notifications about the "v1.account.external_account.verification_failed" event.
func (h *eventNotificationHandlerBase) OnV1AccountExternalAccountVerificationFailed(callback func(ctx context.Context, notif *V1AccountExternalAccountVerificationFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.account.external_account.verification_failed", callback)
}

// OnV1AccountRequirementsChanged registers a callback to handle notifications about the "v1.account.requirements_changed" event.
func (h *eventNotificationHandlerBase) OnV1AccountRequirementsChanged(callback func(ctx context.Context, notif *V1AccountRequirementsChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.account.requirements_changed", callback)
}

// OnV1AccountTOSAcceptanceChanged registers a callback to handle notifications about the "v1.account.tos_acceptance_changed" event.
func (h *eventNotificationHandlerBase) OnV1AccountTOSAcceptanceChanged(callback func(ctx context.Context, notif *V1AccountTOSAcceptanceChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.account.tos_acceptance_changed", callback)
}

// OnV1AccountUpdated registers a callback to handle notifications about the "v1.account.updated" event.
func (h *eventNotificationHandlerBase) OnV1AccountUpdated(callback func(ctx context.Context, notif *V1AccountUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.account.updated", callback)
}

// OnV1AccountSignalsIncludingDelinquencyCreated registers a callback to handle notifications about the "v1.account_signals[delinquency].created" event.
func (h *eventNotificationHandlerBase) OnV1AccountSignalsIncludingDelinquencyCreated(callback func(ctx context.Context, notif *V1AccountSignalsIncludingDelinquencyCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.account_signals[delinquency].created", callback)
}

// OnV1ApplicationFeeCreated registers a callback to handle notifications about the "v1.application_fee.created" event.
func (h *eventNotificationHandlerBase) OnV1ApplicationFeeCreated(callback func(ctx context.Context, notif *V1ApplicationFeeCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.application_fee.created", callback)
}

// OnV1ApplicationFeeRefundUpdated registers a callback to handle notifications about the "v1.application_fee.refund.updated" event.
func (h *eventNotificationHandlerBase) OnV1ApplicationFeeRefundUpdated(callback func(ctx context.Context, notif *V1ApplicationFeeRefundUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.application_fee.refund.updated", callback)
}

// OnV1ApplicationFeeRefunded registers a callback to handle notifications about the "v1.application_fee.refunded" event.
func (h *eventNotificationHandlerBase) OnV1ApplicationFeeRefunded(callback func(ctx context.Context, notif *V1ApplicationFeeRefundedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.application_fee.refunded", callback)
}

// OnV1BalanceAvailable registers a callback to handle notifications about the "v1.balance.available" event.
func (h *eventNotificationHandlerBase) OnV1BalanceAvailable(callback func(ctx context.Context, notif *V1BalanceAvailableEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.balance.available", callback)
}

// OnV1BalanceSettingsUpdated registers a callback to handle notifications about the "v1.balance_settings.updated" event.
func (h *eventNotificationHandlerBase) OnV1BalanceSettingsUpdated(callback func(ctx context.Context, notif *V1BalanceSettingsUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.balance_settings.updated", callback)
}

// OnV1BillingAlertTriggered registers a callback to handle notifications about the "v1.billing.alert.triggered" event.
func (h *eventNotificationHandlerBase) OnV1BillingAlertTriggered(callback func(ctx context.Context, notif *V1BillingAlertTriggeredEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.billing.alert.triggered", callback)
}

// OnV1BillingCreditBalanceTransactionCreated registers a callback to handle notifications about the "v1.billing.credit_balance_transaction.created" event.
func (h *eventNotificationHandlerBase) OnV1BillingCreditBalanceTransactionCreated(callback func(ctx context.Context, notif *V1BillingCreditBalanceTransactionCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.billing.credit_balance_transaction.created", callback)
}

// OnV1BillingCreditGrantCreated registers a callback to handle notifications about the "v1.billing.credit_grant.created" event.
func (h *eventNotificationHandlerBase) OnV1BillingCreditGrantCreated(callback func(ctx context.Context, notif *V1BillingCreditGrantCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.billing.credit_grant.created", callback)
}

// OnV1BillingCreditGrantExpiresAtChanged registers a callback to handle notifications about the "v1.billing.credit_grant.expires_at_changed" event.
func (h *eventNotificationHandlerBase) OnV1BillingCreditGrantExpiresAtChanged(callback func(ctx context.Context, notif *V1BillingCreditGrantExpiresAtChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.billing.credit_grant.expires_at_changed", callback)
}

// OnV1BillingCreditGrantUpdated registers a callback to handle notifications about the "v1.billing.credit_grant.updated" event.
func (h *eventNotificationHandlerBase) OnV1BillingCreditGrantUpdated(callback func(ctx context.Context, notif *V1BillingCreditGrantUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.billing.credit_grant.updated", callback)
}

// OnV1BillingCreditGrantVoided registers a callback to handle notifications about the "v1.billing.credit_grant.voided" event.
func (h *eventNotificationHandlerBase) OnV1BillingCreditGrantVoided(callback func(ctx context.Context, notif *V1BillingCreditGrantVoidedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.billing.credit_grant.voided", callback)
}

// OnV1BillingMeterCreated registers a callback to handle notifications about the "v1.billing.meter.created" event.
func (h *eventNotificationHandlerBase) OnV1BillingMeterCreated(callback func(ctx context.Context, notif *V1BillingMeterCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.billing.meter.created", callback)
}

// OnV1BillingMeterDeactivated registers a callback to handle notifications about the "v1.billing.meter.deactivated" event.
func (h *eventNotificationHandlerBase) OnV1BillingMeterDeactivated(callback func(ctx context.Context, notif *V1BillingMeterDeactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.billing.meter.deactivated", callback)
}

// OnV1BillingMeterErrorReportTriggered registers a callback to handle notifications about the "v1.billing.meter.error_report_triggered" event.
func (h *eventNotificationHandlerBase) OnV1BillingMeterErrorReportTriggered(callback func(ctx context.Context, notif *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.billing.meter.error_report_triggered", callback)
}

// OnV1BillingMeterNoMeterFound registers a callback to handle notifications about the "v1.billing.meter.no_meter_found" event.
func (h *eventNotificationHandlerBase) OnV1BillingMeterNoMeterFound(callback func(ctx context.Context, notif *V1BillingMeterNoMeterFoundEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.billing.meter.no_meter_found", callback)
}

// OnV1BillingMeterReactivated registers a callback to handle notifications about the "v1.billing.meter.reactivated" event.
func (h *eventNotificationHandlerBase) OnV1BillingMeterReactivated(callback func(ctx context.Context, notif *V1BillingMeterReactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.billing.meter.reactivated", callback)
}

// OnV1BillingMeterUpdated registers a callback to handle notifications about the "v1.billing.meter.updated" event.
func (h *eventNotificationHandlerBase) OnV1BillingMeterUpdated(callback func(ctx context.Context, notif *V1BillingMeterUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.billing.meter.updated", callback)
}

// OnV1BillingPortalConfigurationCreated registers a callback to handle notifications about the "v1.billing_portal.configuration.created" event.
func (h *eventNotificationHandlerBase) OnV1BillingPortalConfigurationCreated(callback func(ctx context.Context, notif *V1BillingPortalConfigurationCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.billing_portal.configuration.created", callback)
}

// OnV1BillingPortalConfigurationDeactivated registers a callback to handle notifications about the "v1.billing_portal.configuration.deactivated" event.
func (h *eventNotificationHandlerBase) OnV1BillingPortalConfigurationDeactivated(callback func(ctx context.Context, notif *V1BillingPortalConfigurationDeactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.billing_portal.configuration.deactivated", callback)
}

// OnV1BillingPortalConfigurationFeaturesChanged registers a callback to handle notifications about the "v1.billing_portal.configuration.features_changed" event.
func (h *eventNotificationHandlerBase) OnV1BillingPortalConfigurationFeaturesChanged(callback func(ctx context.Context, notif *V1BillingPortalConfigurationFeaturesChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.billing_portal.configuration.features_changed", callback)
}

// OnV1BillingPortalConfigurationReactivated registers a callback to handle notifications about the "v1.billing_portal.configuration.reactivated" event.
func (h *eventNotificationHandlerBase) OnV1BillingPortalConfigurationReactivated(callback func(ctx context.Context, notif *V1BillingPortalConfigurationReactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.billing_portal.configuration.reactivated", callback)
}

// OnV1BillingPortalConfigurationUpdated registers a callback to handle notifications about the "v1.billing_portal.configuration.updated" event.
func (h *eventNotificationHandlerBase) OnV1BillingPortalConfigurationUpdated(callback func(ctx context.Context, notif *V1BillingPortalConfigurationUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.billing_portal.configuration.updated", callback)
}

// OnV1BillingPortalSessionCreated registers a callback to handle notifications about the "v1.billing_portal.session.created" event.
func (h *eventNotificationHandlerBase) OnV1BillingPortalSessionCreated(callback func(ctx context.Context, notif *V1BillingPortalSessionCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.billing_portal.session.created", callback)
}

// OnV1CapabilityActive registers a callback to handle notifications about the "v1.capability.active" event.
func (h *eventNotificationHandlerBase) OnV1CapabilityActive(callback func(ctx context.Context, notif *V1CapabilityActiveEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.capability.active", callback)
}

// OnV1CapabilityInactive registers a callback to handle notifications about the "v1.capability.inactive" event.
func (h *eventNotificationHandlerBase) OnV1CapabilityInactive(callback func(ctx context.Context, notif *V1CapabilityInactiveEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.capability.inactive", callback)
}

// OnV1CapabilityRequirementsChanged registers a callback to handle notifications about the "v1.capability.requirements_changed" event.
func (h *eventNotificationHandlerBase) OnV1CapabilityRequirementsChanged(callback func(ctx context.Context, notif *V1CapabilityRequirementsChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.capability.requirements_changed", callback)
}

// OnV1CapabilityUnrequested registers a callback to handle notifications about the "v1.capability.unrequested" event.
func (h *eventNotificationHandlerBase) OnV1CapabilityUnrequested(callback func(ctx context.Context, notif *V1CapabilityUnrequestedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.capability.unrequested", callback)
}

// OnV1CapabilityUpdated registers a callback to handle notifications about the "v1.capability.updated" event.
func (h *eventNotificationHandlerBase) OnV1CapabilityUpdated(callback func(ctx context.Context, notif *V1CapabilityUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.capability.updated", callback)
}

// OnV1CashBalanceFundsAvailable registers a callback to handle notifications about the "v1.cash_balance.funds_available" event.
func (h *eventNotificationHandlerBase) OnV1CashBalanceFundsAvailable(callback func(ctx context.Context, notif *V1CashBalanceFundsAvailableEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.cash_balance.funds_available", callback)
}

// OnV1ChargeBalanceTransactionCreated registers a callback to handle notifications about the "v1.charge.balance_transaction_created" event.
func (h *eventNotificationHandlerBase) OnV1ChargeBalanceTransactionCreated(callback func(ctx context.Context, notif *V1ChargeBalanceTransactionCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.charge.balance_transaction_created", callback)
}

// OnV1ChargeCaptured registers a callback to handle notifications about the "v1.charge.captured" event.
func (h *eventNotificationHandlerBase) OnV1ChargeCaptured(callback func(ctx context.Context, notif *V1ChargeCapturedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.captured", callback)
}

// OnV1ChargeDisputeAppealNeedsResponse registers a callback to handle notifications about the "v1.charge.dispute.appeal_needs_response" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeAppealNeedsResponse(callback func(ctx context.Context, notif *V1ChargeDisputeAppealNeedsResponseEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.charge.dispute.appeal_needs_response", callback)
}

// OnV1ChargeDisputeAppealUnderReview registers a callback to handle notifications about the "v1.charge.dispute.appeal_under_review" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeAppealUnderReview(callback func(ctx context.Context, notif *V1ChargeDisputeAppealUnderReviewEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.charge.dispute.appeal_under_review", callback)
}

// OnV1ChargeDisputeClosed registers a callback to handle notifications about the "v1.charge.dispute.closed" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeClosed(callback func(ctx context.Context, notif *V1ChargeDisputeClosedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.dispute.closed", callback)
}

// OnV1ChargeDisputeCreated registers a callback to handle notifications about the "v1.charge.dispute.created" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeCreated(callback func(ctx context.Context, notif *V1ChargeDisputeCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.dispute.created", callback)
}

// OnV1ChargeDisputeEnhancedEligibilityChanged registers a callback to handle notifications about the "v1.charge.dispute.enhanced_eligibility_changed" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeEnhancedEligibilityChanged(callback func(ctx context.Context, notif *V1ChargeDisputeEnhancedEligibilityChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.charge.dispute.enhanced_eligibility_changed", callback)
}

// OnV1ChargeDisputeEvidenceDueByChanged registers a callback to handle notifications about the "v1.charge.dispute.evidence_due_by_changed" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeEvidenceDueByChanged(callback func(ctx context.Context, notif *V1ChargeDisputeEvidenceDueByChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.charge.dispute.evidence_due_by_changed", callback)
}

// OnV1ChargeDisputeFundsReinstated registers a callback to handle notifications about the "v1.charge.dispute.funds_reinstated" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeFundsReinstated(callback func(ctx context.Context, notif *V1ChargeDisputeFundsReinstatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.dispute.funds_reinstated", callback)
}

// OnV1ChargeDisputeFundsWithdrawn registers a callback to handle notifications about the "v1.charge.dispute.funds_withdrawn" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeFundsWithdrawn(callback func(ctx context.Context, notif *V1ChargeDisputeFundsWithdrawnEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.dispute.funds_withdrawn", callback)
}

// OnV1ChargeDisputeLost registers a callback to handle notifications about the "v1.charge.dispute.lost" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeLost(callback func(ctx context.Context, notif *V1ChargeDisputeLostEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.dispute.lost", callback)
}

// OnV1ChargeDisputeNeedsResponse registers a callback to handle notifications about the "v1.charge.dispute.needs_response" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeNeedsResponse(callback func(ctx context.Context, notif *V1ChargeDisputeNeedsResponseEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.dispute.needs_response", callback)
}

// OnV1ChargeDisputePrevented registers a callback to handle notifications about the "v1.charge.dispute.prevented" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputePrevented(callback func(ctx context.Context, notif *V1ChargeDisputePreventedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.dispute.prevented", callback)
}

// OnV1ChargeDisputeSmartDisputesAvailable registers a callback to handle notifications about the "v1.charge.dispute.smart_disputes_available" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeSmartDisputesAvailable(callback func(ctx context.Context, notif *V1ChargeDisputeSmartDisputesAvailableEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.charge.dispute.smart_disputes_available", callback)
}

// OnV1ChargeDisputeSmartDisputesRequiresEvidence registers a callback to handle notifications about the "v1.charge.dispute.smart_disputes_requires_evidence" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeSmartDisputesRequiresEvidence(callback func(ctx context.Context, notif *V1ChargeDisputeSmartDisputesRequiresEvidenceEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.charge.dispute.smart_disputes_requires_evidence", callback)
}

// OnV1ChargeDisputeSmartDisputesUnavailable registers a callback to handle notifications about the "v1.charge.dispute.smart_disputes_unavailable" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeSmartDisputesUnavailable(callback func(ctx context.Context, notif *V1ChargeDisputeSmartDisputesUnavailableEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.charge.dispute.smart_disputes_unavailable", callback)
}

// OnV1ChargeDisputeUnderReview registers a callback to handle notifications about the "v1.charge.dispute.under_review" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeUnderReview(callback func(ctx context.Context, notif *V1ChargeDisputeUnderReviewEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.dispute.under_review", callback)
}

// OnV1ChargeDisputeUpdated registers a callback to handle notifications about the "v1.charge.dispute.updated" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeUpdated(callback func(ctx context.Context, notif *V1ChargeDisputeUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.dispute.updated", callback)
}

// OnV1ChargeDisputeWarningClosed registers a callback to handle notifications about the "v1.charge.dispute.warning_closed" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeWarningClosed(callback func(ctx context.Context, notif *V1ChargeDisputeWarningClosedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.dispute.warning_closed", callback)
}

// OnV1ChargeDisputeWarningNeedsResponse registers a callback to handle notifications about the "v1.charge.dispute.warning_needs_response" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeWarningNeedsResponse(callback func(ctx context.Context, notif *V1ChargeDisputeWarningNeedsResponseEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.charge.dispute.warning_needs_response", callback)
}

// OnV1ChargeDisputeWarningUnderReview registers a callback to handle notifications about the "v1.charge.dispute.warning_under_review" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeWarningUnderReview(callback func(ctx context.Context, notif *V1ChargeDisputeWarningUnderReviewEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.charge.dispute.warning_under_review", callback)
}

// OnV1ChargeDisputeWon registers a callback to handle notifications about the "v1.charge.dispute.won" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputeWon(callback func(ctx context.Context, notif *V1ChargeDisputeWonEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.dispute.won", callback)
}

// OnV1ChargeDisputed registers a callback to handle notifications about the "v1.charge.disputed" event.
func (h *eventNotificationHandlerBase) OnV1ChargeDisputed(callback func(ctx context.Context, notif *V1ChargeDisputedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.disputed", callback)
}

// OnV1ChargeExpired registers a callback to handle notifications about the "v1.charge.expired" event.
func (h *eventNotificationHandlerBase) OnV1ChargeExpired(callback func(ctx context.Context, notif *V1ChargeExpiredEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.expired", callback)
}

// OnV1ChargeFailed registers a callback to handle notifications about the "v1.charge.failed" event.
func (h *eventNotificationHandlerBase) OnV1ChargeFailed(callback func(ctx context.Context, notif *V1ChargeFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.failed", callback)
}

// OnV1ChargeFraudDetailsUpdated registers a callback to handle notifications about the "v1.charge.fraud_details_updated" event.
func (h *eventNotificationHandlerBase) OnV1ChargeFraudDetailsUpdated(callback func(ctx context.Context, notif *V1ChargeFraudDetailsUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.fraud_details_updated", callback)
}

// OnV1ChargePending registers a callback to handle notifications about the "v1.charge.pending" event.
func (h *eventNotificationHandlerBase) OnV1ChargePending(callback func(ctx context.Context, notif *V1ChargePendingEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.pending", callback)
}

// OnV1ChargeReauthorizationFailed registers a callback to handle notifications about the "v1.charge.reauthorization_failed" event.
func (h *eventNotificationHandlerBase) OnV1ChargeReauthorizationFailed(callback func(ctx context.Context, notif *V1ChargeReauthorizationFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.reauthorization_failed", callback)
}

// OnV1ChargeReauthorizationSucceeded registers a callback to handle notifications about the "v1.charge.reauthorization_succeeded" event.
func (h *eventNotificationHandlerBase) OnV1ChargeReauthorizationSucceeded(callback func(ctx context.Context, notif *V1ChargeReauthorizationSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.charge.reauthorization_succeeded", callback)
}

// OnV1ChargeRefundUpdated registers a callback to handle notifications about the "v1.charge.refund.updated" event.
func (h *eventNotificationHandlerBase) OnV1ChargeRefundUpdated(callback func(ctx context.Context, notif *V1ChargeRefundUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.refund.updated", callback)
}

// OnV1ChargeRefunded registers a callback to handle notifications about the "v1.charge.refunded" event.
func (h *eventNotificationHandlerBase) OnV1ChargeRefunded(callback func(ctx context.Context, notif *V1ChargeRefundedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.refunded", callback)
}

// OnV1ChargeSucceeded registers a callback to handle notifications about the "v1.charge.succeeded" event.
func (h *eventNotificationHandlerBase) OnV1ChargeSucceeded(callback func(ctx context.Context, notif *V1ChargeSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.succeeded", callback)
}

// OnV1ChargeUpdated registers a callback to handle notifications about the "v1.charge.updated" event.
func (h *eventNotificationHandlerBase) OnV1ChargeUpdated(callback func(ctx context.Context, notif *V1ChargeUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.charge.updated", callback)
}

// OnV1CheckoutSessionAsyncPaymentFailed registers a callback to handle notifications about the "v1.checkout.session.async_payment_failed" event.
func (h *eventNotificationHandlerBase) OnV1CheckoutSessionAsyncPaymentFailed(callback func(ctx context.Context, notif *V1CheckoutSessionAsyncPaymentFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.checkout.session.async_payment_failed", callback)
}

// OnV1CheckoutSessionAsyncPaymentSucceeded registers a callback to handle notifications about the "v1.checkout.session.async_payment_succeeded" event.
func (h *eventNotificationHandlerBase) OnV1CheckoutSessionAsyncPaymentSucceeded(callback func(ctx context.Context, notif *V1CheckoutSessionAsyncPaymentSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.checkout.session.async_payment_succeeded", callback)
}

// OnV1CheckoutSessionCompleted registers a callback to handle notifications about the "v1.checkout.session.completed" event.
func (h *eventNotificationHandlerBase) OnV1CheckoutSessionCompleted(callback func(ctx context.Context, notif *V1CheckoutSessionCompletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.checkout.session.completed", callback)
}

// OnV1CheckoutSessionCreated registers a callback to handle notifications about the "v1.checkout.session.created" event.
func (h *eventNotificationHandlerBase) OnV1CheckoutSessionCreated(callback func(ctx context.Context, notif *V1CheckoutSessionCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.checkout.session.created", callback)
}

// OnV1CheckoutSessionExpired registers a callback to handle notifications about the "v1.checkout.session.expired" event.
func (h *eventNotificationHandlerBase) OnV1CheckoutSessionExpired(callback func(ctx context.Context, notif *V1CheckoutSessionExpiredEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.checkout.session.expired", callback)
}

// OnV1ClimateOrderCanceled registers a callback to handle notifications about the "v1.climate.order.canceled" event.
func (h *eventNotificationHandlerBase) OnV1ClimateOrderCanceled(callback func(ctx context.Context, notif *V1ClimateOrderCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.climate.order.canceled", callback)
}

// OnV1ClimateOrderCreated registers a callback to handle notifications about the "v1.climate.order.created" event.
func (h *eventNotificationHandlerBase) OnV1ClimateOrderCreated(callback func(ctx context.Context, notif *V1ClimateOrderCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.climate.order.created", callback)
}

// OnV1ClimateOrderDelayed registers a callback to handle notifications about the "v1.climate.order.delayed" event.
func (h *eventNotificationHandlerBase) OnV1ClimateOrderDelayed(callback func(ctx context.Context, notif *V1ClimateOrderDelayedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.climate.order.delayed", callback)
}

// OnV1ClimateOrderDelivered registers a callback to handle notifications about the "v1.climate.order.delivered" event.
func (h *eventNotificationHandlerBase) OnV1ClimateOrderDelivered(callback func(ctx context.Context, notif *V1ClimateOrderDeliveredEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.climate.order.delivered", callback)
}

// OnV1ClimateOrderProductSubstituted registers a callback to handle notifications about the "v1.climate.order.product_substituted" event.
func (h *eventNotificationHandlerBase) OnV1ClimateOrderProductSubstituted(callback func(ctx context.Context, notif *V1ClimateOrderProductSubstitutedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.climate.order.product_substituted", callback)
}

// OnV1ClimateProductCreated registers a callback to handle notifications about the "v1.climate.product.created" event.
func (h *eventNotificationHandlerBase) OnV1ClimateProductCreated(callback func(ctx context.Context, notif *V1ClimateProductCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.climate.product.created", callback)
}

// OnV1ClimateProductPricingUpdated registers a callback to handle notifications about the "v1.climate.product.pricing_updated" event.
func (h *eventNotificationHandlerBase) OnV1ClimateProductPricingUpdated(callback func(ctx context.Context, notif *V1ClimateProductPricingUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.climate.product.pricing_updated", callback)
}

// OnV1CouponCreated registers a callback to handle notifications about the "v1.coupon.created" event.
func (h *eventNotificationHandlerBase) OnV1CouponCreated(callback func(ctx context.Context, notif *V1CouponCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.coupon.created", callback)
}

// OnV1CouponDeleted registers a callback to handle notifications about the "v1.coupon.deleted" event.
func (h *eventNotificationHandlerBase) OnV1CouponDeleted(callback func(ctx context.Context, notif *V1CouponDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.coupon.deleted", callback)
}

// OnV1CouponUpdated registers a callback to handle notifications about the "v1.coupon.updated" event.
func (h *eventNotificationHandlerBase) OnV1CouponUpdated(callback func(ctx context.Context, notif *V1CouponUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.coupon.updated", callback)
}

// OnV1CreditNoteCreated registers a callback to handle notifications about the "v1.credit_note.created" event.
func (h *eventNotificationHandlerBase) OnV1CreditNoteCreated(callback func(ctx context.Context, notif *V1CreditNoteCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.credit_note.created", callback)
}

// OnV1CreditNoteUpdated registers a callback to handle notifications about the "v1.credit_note.updated" event.
func (h *eventNotificationHandlerBase) OnV1CreditNoteUpdated(callback func(ctx context.Context, notif *V1CreditNoteUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.credit_note.updated", callback)
}

// OnV1CreditNoteVoided registers a callback to handle notifications about the "v1.credit_note.voided" event.
func (h *eventNotificationHandlerBase) OnV1CreditNoteVoided(callback func(ctx context.Context, notif *V1CreditNoteVoidedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.credit_note.voided", callback)
}

// OnV1CustomerAddressChanged registers a callback to handle notifications about the "v1.customer.address_changed" event.
func (h *eventNotificationHandlerBase) OnV1CustomerAddressChanged(callback func(ctx context.Context, notif *V1CustomerAddressChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.address_changed", callback)
}

// OnV1CustomerCreated registers a callback to handle notifications about the "v1.customer.created" event.
func (h *eventNotificationHandlerBase) OnV1CustomerCreated(callback func(ctx context.Context, notif *V1CustomerCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.created", callback)
}

// OnV1CustomerDefaultSourceChanged registers a callback to handle notifications about the "v1.customer.default_source_changed" event.
func (h *eventNotificationHandlerBase) OnV1CustomerDefaultSourceChanged(callback func(ctx context.Context, notif *V1CustomerDefaultSourceChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.default_source_changed", callback)
}

// OnV1CustomerDeleted registers a callback to handle notifications about the "v1.customer.deleted" event.
func (h *eventNotificationHandlerBase) OnV1CustomerDeleted(callback func(ctx context.Context, notif *V1CustomerDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.deleted", callback)
}

// OnV1CustomerDelinquent registers a callback to handle notifications about the "v1.customer.delinquent" event.
func (h *eventNotificationHandlerBase) OnV1CustomerDelinquent(callback func(ctx context.Context, notif *V1CustomerDelinquentEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.delinquent", callback)
}

// OnV1CustomerDiscountSourceChanged registers a callback to handle notifications about the "v1.customer.discount.source_changed" event.
func (h *eventNotificationHandlerBase) OnV1CustomerDiscountSourceChanged(callback func(ctx context.Context, notif *V1CustomerDiscountSourceChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.discount.source_changed", callback)
}

// OnV1CustomerInvoiceSettingsChanged registers a callback to handle notifications about the "v1.customer.invoice_settings_changed" event.
func (h *eventNotificationHandlerBase) OnV1CustomerInvoiceSettingsChanged(callback func(ctx context.Context, notif *V1CustomerInvoiceSettingsChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.invoice_settings_changed", callback)
}

// OnV1CustomerNoLongerDelinquent registers a callback to handle notifications about the "v1.customer.no_longer_delinquent" event.
func (h *eventNotificationHandlerBase) OnV1CustomerNoLongerDelinquent(callback func(ctx context.Context, notif *V1CustomerNoLongerDelinquentEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.no_longer_delinquent", callback)
}

// OnV1CustomerNoLongerTaxExempt registers a callback to handle notifications about the "v1.customer.no_longer_tax_exempt" event.
func (h *eventNotificationHandlerBase) OnV1CustomerNoLongerTaxExempt(callback func(ctx context.Context, notif *V1CustomerNoLongerTaxExemptEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.no_longer_tax_exempt", callback)
}

// OnV1CustomerSourceErrored registers a callback to handle notifications about the "v1.customer.source.errored" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSourceErrored(callback func(ctx context.Context, notif *V1CustomerSourceErroredEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.source.errored", callback)
}

// OnV1CustomerSourceExpirationChanged registers a callback to handle notifications about the "v1.customer.source.expiration_changed" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSourceExpirationChanged(callback func(ctx context.Context, notif *V1CustomerSourceExpirationChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.source.expiration_changed", callback)
}

// OnV1CustomerSourceTokenizedAccountNumberDeactivated registers a callback to handle notifications about the "v1.customer.source.tokenized_account_number_deactivated" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSourceTokenizedAccountNumberDeactivated(callback func(ctx context.Context, notif *V1CustomerSourceTokenizedAccountNumberDeactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.source.tokenized_account_number_deactivated", callback)
}

// OnV1CustomerSourceValidated registers a callback to handle notifications about the "v1.customer.source.validated" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSourceValidated(callback func(ctx context.Context, notif *V1CustomerSourceValidatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.source.validated", callback)
}

// OnV1CustomerSourceVerificationFailed registers a callback to handle notifications about the "v1.customer.source.verification_failed" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSourceVerificationFailed(callback func(ctx context.Context, notif *V1CustomerSourceVerificationFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.source.verification_failed", callback)
}

// OnV1CustomerSourceVerified registers a callback to handle notifications about the "v1.customer.source.verified" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSourceVerified(callback func(ctx context.Context, notif *V1CustomerSourceVerifiedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.source.verified", callback)
}

// OnV1CustomerSubscriptionActive registers a callback to handle notifications about the "v1.customer.subscription.active" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionActive(callback func(ctx context.Context, notif *V1CustomerSubscriptionActiveEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.subscription.active", callback)
}

// OnV1CustomerSubscriptionCancelAtChanged registers a callback to handle notifications about the "v1.customer.subscription.cancel_at_changed" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionCancelAtChanged(callback func(ctx context.Context, notif *V1CustomerSubscriptionCancelAtChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.subscription.cancel_at_changed", callback)
}

// OnV1CustomerSubscriptionCreated registers a callback to handle notifications about the "v1.customer.subscription.created" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionCreated(callback func(ctx context.Context, notif *V1CustomerSubscriptionCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.subscription.created", callback)
}

// OnV1CustomerSubscriptionDefaultPaymentMethodChanged registers a callback to handle notifications about the "v1.customer.subscription.default_payment_method_changed" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionDefaultPaymentMethodChanged(callback func(ctx context.Context, notif *V1CustomerSubscriptionDefaultPaymentMethodChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.subscription.default_payment_method_changed", callback)
}

// OnV1CustomerSubscriptionDeleted registers a callback to handle notifications about the "v1.customer.subscription.deleted" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionDeleted(callback func(ctx context.Context, notif *V1CustomerSubscriptionDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.subscription.deleted", callback)
}

// OnV1CustomerSubscriptionIncomplete registers a callback to handle notifications about the "v1.customer.subscription.incomplete" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionIncomplete(callback func(ctx context.Context, notif *V1CustomerSubscriptionIncompleteEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.subscription.incomplete", callback)
}

// OnV1CustomerSubscriptionIncompleteExpired registers a callback to handle notifications about the "v1.customer.subscription.incomplete_expired" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionIncompleteExpired(callback func(ctx context.Context, notif *V1CustomerSubscriptionIncompleteExpiredEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.subscription.incomplete_expired", callback)
}

// OnV1CustomerSubscriptionItemAdded registers a callback to handle notifications about the "v1.customer.subscription.item_added" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionItemAdded(callback func(ctx context.Context, notif *V1CustomerSubscriptionItemAddedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.subscription.item_added", callback)
}

// OnV1CustomerSubscriptionItemPriceChanged registers a callback to handle notifications about the "v1.customer.subscription.item_price_changed" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionItemPriceChanged(callback func(ctx context.Context, notif *V1CustomerSubscriptionItemPriceChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.subscription.item_price_changed", callback)
}

// OnV1CustomerSubscriptionItemQuantityChanged registers a callback to handle notifications about the "v1.customer.subscription.item_quantity_changed" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionItemQuantityChanged(callback func(ctx context.Context, notif *V1CustomerSubscriptionItemQuantityChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.subscription.item_quantity_changed", callback)
}

// OnV1CustomerSubscriptionItemRemoved registers a callback to handle notifications about the "v1.customer.subscription.item_removed" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionItemRemoved(callback func(ctx context.Context, notif *V1CustomerSubscriptionItemRemovedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.subscription.item_removed", callback)
}

// OnV1CustomerSubscriptionItemTaxRatesChanged registers a callback to handle notifications about the "v1.customer.subscription.item_tax_rates_changed" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionItemTaxRatesChanged(callback func(ctx context.Context, notif *V1CustomerSubscriptionItemTaxRatesChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.subscription.item_tax_rates_changed", callback)
}

// OnV1CustomerSubscriptionPastDue registers a callback to handle notifications about the "v1.customer.subscription.past_due" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionPastDue(callback func(ctx context.Context, notif *V1CustomerSubscriptionPastDueEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.subscription.past_due", callback)
}

// OnV1CustomerSubscriptionPaused registers a callback to handle notifications about the "v1.customer.subscription.paused" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionPaused(callback func(ctx context.Context, notif *V1CustomerSubscriptionPausedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.subscription.paused", callback)
}

// OnV1CustomerSubscriptionPendingUpdateApplied registers a callback to handle notifications about the "v1.customer.subscription.pending_update_applied" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionPendingUpdateApplied(callback func(ctx context.Context, notif *V1CustomerSubscriptionPendingUpdateAppliedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.subscription.pending_update_applied", callback)
}

// OnV1CustomerSubscriptionPendingUpdateExpired registers a callback to handle notifications about the "v1.customer.subscription.pending_update_expired" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionPendingUpdateExpired(callback func(ctx context.Context, notif *V1CustomerSubscriptionPendingUpdateExpiredEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.subscription.pending_update_expired", callback)
}

// OnV1CustomerSubscriptionResumed registers a callback to handle notifications about the "v1.customer.subscription.resumed" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionResumed(callback func(ctx context.Context, notif *V1CustomerSubscriptionResumedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.subscription.resumed", callback)
}

// OnV1CustomerSubscriptionTrialEndChanged registers a callback to handle notifications about the "v1.customer.subscription.trial_end_changed" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionTrialEndChanged(callback func(ctx context.Context, notif *V1CustomerSubscriptionTrialEndChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.subscription.trial_end_changed", callback)
}

// OnV1CustomerSubscriptionTrialWillEnd registers a callback to handle notifications about the "v1.customer.subscription.trial_will_end" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionTrialWillEnd(callback func(ctx context.Context, notif *V1CustomerSubscriptionTrialWillEndEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer.subscription.trial_will_end", callback)
}

// OnV1CustomerSubscriptionTrialing registers a callback to handle notifications about the "v1.customer.subscription.trialing" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionTrialing(callback func(ctx context.Context, notif *V1CustomerSubscriptionTrialingEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.subscription.trialing", callback)
}

// OnV1CustomerSubscriptionUnpaid registers a callback to handle notifications about the "v1.customer.subscription.unpaid" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionUnpaid(callback func(ctx context.Context, notif *V1CustomerSubscriptionUnpaidEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.subscription.unpaid", callback)
}

// OnV1CustomerSubscriptionUpdated registers a callback to handle notifications about the "v1.customer.subscription.updated" event.
func (h *eventNotificationHandlerBase) OnV1CustomerSubscriptionUpdated(callback func(ctx context.Context, notif *V1CustomerSubscriptionUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.subscription.updated", callback)
}

// OnV1CustomerTaxExempt registers a callback to handle notifications about the "v1.customer.tax_exempt" event.
func (h *eventNotificationHandlerBase) OnV1CustomerTaxExempt(callback func(ctx context.Context, notif *V1CustomerTaxExemptEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.tax_exempt", callback)
}

// OnV1CustomerTaxExemptReverse registers a callback to handle notifications about the "v1.customer.tax_exempt_reverse" event.
func (h *eventNotificationHandlerBase) OnV1CustomerTaxExemptReverse(callback func(ctx context.Context, notif *V1CustomerTaxExemptReverseEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.tax_exempt_reverse", callback)
}

// OnV1CustomerTaxIDCreated registers a callback to handle notifications about the "v1.customer.tax_id.created" event.
func (h *eventNotificationHandlerBase) OnV1CustomerTaxIDCreated(callback func(ctx context.Context, notif *V1CustomerTaxIDCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.tax_id.created", callback)
}

// OnV1CustomerTaxIDDeleted registers a callback to handle notifications about the "v1.customer.tax_id.deleted" event.
func (h *eventNotificationHandlerBase) OnV1CustomerTaxIDDeleted(callback func(ctx context.Context, notif *V1CustomerTaxIDDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.tax_id.deleted", callback)
}

// OnV1CustomerTaxIDUnavailable registers a callback to handle notifications about the "v1.customer.tax_id.unavailable" event.
func (h *eventNotificationHandlerBase) OnV1CustomerTaxIDUnavailable(callback func(ctx context.Context, notif *V1CustomerTaxIDUnavailableEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.tax_id.unavailable", callback)
}

// OnV1CustomerTaxIDUnverified registers a callback to handle notifications about the "v1.customer.tax_id.unverified" event.
func (h *eventNotificationHandlerBase) OnV1CustomerTaxIDUnverified(callback func(ctx context.Context, notif *V1CustomerTaxIDUnverifiedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.tax_id.unverified", callback)
}

// OnV1CustomerTaxIDUpdated registers a callback to handle notifications about the "v1.customer.tax_id.updated" event.
func (h *eventNotificationHandlerBase) OnV1CustomerTaxIDUpdated(callback func(ctx context.Context, notif *V1CustomerTaxIDUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.tax_id.updated", callback)
}

// OnV1CustomerTaxIDVerified registers a callback to handle notifications about the "v1.customer.tax_id.verified" event.
func (h *eventNotificationHandlerBase) OnV1CustomerTaxIDVerified(callback func(ctx context.Context, notif *V1CustomerTaxIDVerifiedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.tax_id.verified", callback)
}

// OnV1CustomerUpdated registers a callback to handle notifications about the "v1.customer.updated" event.
func (h *eventNotificationHandlerBase) OnV1CustomerUpdated(callback func(ctx context.Context, notif *V1CustomerUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.customer.updated", callback)
}

// OnV1CustomerCashBalanceTransactionCreated registers a callback to handle notifications about the "v1.customer_cash_balance_transaction.created" event.
func (h *eventNotificationHandlerBase) OnV1CustomerCashBalanceTransactionCreated(callback func(ctx context.Context, notif *V1CustomerCashBalanceTransactionCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.customer_cash_balance_transaction.created", callback)
}

// OnV1EntitlementsActiveEntitlementSummaryEntitlementAdded registers a callback to handle notifications about the "v1.entitlements.active_entitlement_summary.entitlement_added" event.
func (h *eventNotificationHandlerBase) OnV1EntitlementsActiveEntitlementSummaryEntitlementAdded(callback func(ctx context.Context, notif *V1EntitlementsActiveEntitlementSummaryEntitlementAddedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.entitlements.active_entitlement_summary.entitlement_added", callback)
}

// OnV1EntitlementsActiveEntitlementSummaryEntitlementRemoved registers a callback to handle notifications about the "v1.entitlements.active_entitlement_summary.entitlement_removed" event.
func (h *eventNotificationHandlerBase) OnV1EntitlementsActiveEntitlementSummaryEntitlementRemoved(callback func(ctx context.Context, notif *V1EntitlementsActiveEntitlementSummaryEntitlementRemovedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.entitlements.active_entitlement_summary.entitlement_removed", callback)
}

// OnV1EntitlementsActiveEntitlementSummaryUpdated registers a callback to handle notifications about the "v1.entitlements.active_entitlement_summary.updated" event.
func (h *eventNotificationHandlerBase) OnV1EntitlementsActiveEntitlementSummaryUpdated(callback func(ctx context.Context, notif *V1EntitlementsActiveEntitlementSummaryUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.entitlements.active_entitlement_summary.updated", callback)
}

// OnV1FileCreated registers a callback to handle notifications about the "v1.file.created" event.
func (h *eventNotificationHandlerBase) OnV1FileCreated(callback func(ctx context.Context, notif *V1FileCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.file.created", callback)
}

// OnV1FinancialConnectionsAccountAccountNumbersUpdated registers a callback to handle notifications about the "v1.financial_connections.account.account_numbers_updated" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountAccountNumbersUpdated(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountAccountNumbersUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.account_numbers_updated", callback)
}

// OnV1FinancialConnectionsAccountBalanceRefreshFailed registers a callback to handle notifications about the "v1.financial_connections.account.balance_refresh_failed" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountBalanceRefreshFailed(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountBalanceRefreshFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.balance_refresh_failed", callback)
}

// OnV1FinancialConnectionsAccountBalanceRefreshSucceeded registers a callback to handle notifications about the "v1.financial_connections.account.balance_refresh_succeeded" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountBalanceRefreshSucceeded(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountBalanceRefreshSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.balance_refresh_succeeded", callback)
}

// OnV1FinancialConnectionsAccountCreated registers a callback to handle notifications about the "v1.financial_connections.account.created" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountCreated(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.created", callback)
}

// OnV1FinancialConnectionsAccountDeactivated registers a callback to handle notifications about the "v1.financial_connections.account.deactivated" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountDeactivated(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountDeactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.deactivated", callback)
}

// OnV1FinancialConnectionsAccountDisconnected registers a callback to handle notifications about the "v1.financial_connections.account.disconnected" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountDisconnected(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountDisconnectedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.disconnected", callback)
}

// OnV1FinancialConnectionsAccountExpectedDeactivationDateUpdated registers a callback to handle notifications about the "v1.financial_connections.account.expected_deactivation_date_updated" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountExpectedDeactivationDateUpdated(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountExpectedDeactivationDateUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.expected_deactivation_date_updated", callback)
}

// OnV1FinancialConnectionsAccountInferredBalancesRefreshFailed registers a callback to handle notifications about the "v1.financial_connections.account.inferred_balances_refresh_failed" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountInferredBalancesRefreshFailed(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountInferredBalancesRefreshFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.inferred_balances_refresh_failed", callback)
}

// OnV1FinancialConnectionsAccountInferredBalancesRefreshSucceeded registers a callback to handle notifications about the "v1.financial_connections.account.inferred_balances_refresh_succeeded" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountInferredBalancesRefreshSucceeded(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountInferredBalancesRefreshSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.inferred_balances_refresh_succeeded", callback)
}

// OnV1FinancialConnectionsAccountOwnershipRefreshFailed registers a callback to handle notifications about the "v1.financial_connections.account.ownership_refresh_failed" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountOwnershipRefreshFailed(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountOwnershipRefreshFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.ownership_refresh_failed", callback)
}

// OnV1FinancialConnectionsAccountOwnershipRefreshSucceeded registers a callback to handle notifications about the "v1.financial_connections.account.ownership_refresh_succeeded" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountOwnershipRefreshSucceeded(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountOwnershipRefreshSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.ownership_refresh_succeeded", callback)
}

// OnV1FinancialConnectionsAccountReactivated registers a callback to handle notifications about the "v1.financial_connections.account.reactivated" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountReactivated(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountReactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.reactivated", callback)
}

// OnV1FinancialConnectionsAccountRefreshedBalance registers a callback to handle notifications about the "v1.financial_connections.account.refreshed_balance" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountRefreshedBalance(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountRefreshedBalanceEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.refreshed_balance", callback)
}

// OnV1FinancialConnectionsAccountRefreshedOwnership registers a callback to handle notifications about the "v1.financial_connections.account.refreshed_ownership" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountRefreshedOwnership(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountRefreshedOwnershipEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.refreshed_ownership", callback)
}

// OnV1FinancialConnectionsAccountRefreshedTransactions registers a callback to handle notifications about the "v1.financial_connections.account.refreshed_transactions" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountRefreshedTransactions(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountRefreshedTransactionsEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.refreshed_transactions", callback)
}

// OnV1FinancialConnectionsAccountRiskIntelligenceRefreshFailed registers a callback to handle notifications about the "v1.financial_connections.account.risk_intelligence_refresh_failed" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountRiskIntelligenceRefreshFailed(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountRiskIntelligenceRefreshFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.risk_intelligence_refresh_failed", callback)
}

// OnV1FinancialConnectionsAccountRiskIntelligenceRefreshSucceeded registers a callback to handle notifications about the "v1.financial_connections.account.risk_intelligence_refresh_succeeded" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountRiskIntelligenceRefreshSucceeded(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountRiskIntelligenceRefreshSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.risk_intelligence_refresh_succeeded", callback)
}

// OnV1FinancialConnectionsAccountSupportedPaymentMethodTypesUpdated registers a callback to handle notifications about the "v1.financial_connections.account.supported_payment_method_types_updated" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountSupportedPaymentMethodTypesUpdated(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountSupportedPaymentMethodTypesUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.supported_payment_method_types_updated", callback)
}

// OnV1FinancialConnectionsAccountTransactionsRefreshFailed registers a callback to handle notifications about the "v1.financial_connections.account.transactions_refresh_failed" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountTransactionsRefreshFailed(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountTransactionsRefreshFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.transactions_refresh_failed", callback)
}

// OnV1FinancialConnectionsAccountTransactionsRefreshSucceeded registers a callback to handle notifications about the "v1.financial_connections.account.transactions_refresh_succeeded" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountTransactionsRefreshSucceeded(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountTransactionsRefreshSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.transactions_refresh_succeeded", callback)
}

// OnV1FinancialConnectionsAccountUpcomingAccountNumberExpiry registers a callback to handle notifications about the "v1.financial_connections.account.upcoming_account_number_expiry" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountUpcomingAccountNumberExpiry(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountUpcomingAccountNumberExpiryEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.upcoming_account_number_expiry", callback)
}

// OnV1FinancialConnectionsAccountUpcomingDeactivation registers a callback to handle notifications about the "v1.financial_connections.account.upcoming_deactivation" event.
func (h *eventNotificationHandlerBase) OnV1FinancialConnectionsAccountUpcomingDeactivation(callback func(ctx context.Context, notif *V1FinancialConnectionsAccountUpcomingDeactivationEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.financial_connections.account.upcoming_deactivation", callback)
}

// OnV1IdentityVerificationSessionCanceled registers a callback to handle notifications about the "v1.identity.verification_session.canceled" event.
func (h *eventNotificationHandlerBase) OnV1IdentityVerificationSessionCanceled(callback func(ctx context.Context, notif *V1IdentityVerificationSessionCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.identity.verification_session.canceled", callback)
}

// OnV1IdentityVerificationSessionCreated registers a callback to handle notifications about the "v1.identity.verification_session.created" event.
func (h *eventNotificationHandlerBase) OnV1IdentityVerificationSessionCreated(callback func(ctx context.Context, notif *V1IdentityVerificationSessionCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.identity.verification_session.created", callback)
}

// OnV1IdentityVerificationSessionProcessing registers a callback to handle notifications about the "v1.identity.verification_session.processing" event.
func (h *eventNotificationHandlerBase) OnV1IdentityVerificationSessionProcessing(callback func(ctx context.Context, notif *V1IdentityVerificationSessionProcessingEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.identity.verification_session.processing", callback)
}

// OnV1IdentityVerificationSessionRedacted registers a callback to handle notifications about the "v1.identity.verification_session.redacted" event.
func (h *eventNotificationHandlerBase) OnV1IdentityVerificationSessionRedacted(callback func(ctx context.Context, notif *V1IdentityVerificationSessionRedactedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.identity.verification_session.redacted", callback)
}

// OnV1IdentityVerificationSessionRequiresInput registers a callback to handle notifications about the "v1.identity.verification_session.requires_input" event.
func (h *eventNotificationHandlerBase) OnV1IdentityVerificationSessionRequiresInput(callback func(ctx context.Context, notif *V1IdentityVerificationSessionRequiresInputEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.identity.verification_session.requires_input", callback)
}

// OnV1IdentityVerificationSessionVerified registers a callback to handle notifications about the "v1.identity.verification_session.verified" event.
func (h *eventNotificationHandlerBase) OnV1IdentityVerificationSessionVerified(callback func(ctx context.Context, notif *V1IdentityVerificationSessionVerifiedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.identity.verification_session.verified", callback)
}

// OnV1InvoiceCreated registers a callback to handle notifications about the "v1.invoice.created" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceCreated(callback func(ctx context.Context, notif *V1InvoiceCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.created", callback)
}

// OnV1InvoiceDeleted registers a callback to handle notifications about the "v1.invoice.deleted" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceDeleted(callback func(ctx context.Context, notif *V1InvoiceDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.deleted", callback)
}

// OnV1InvoiceDiscountAdded registers a callback to handle notifications about the "v1.invoice.discount_added" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceDiscountAdded(callback func(ctx context.Context, notif *V1InvoiceDiscountAddedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.discount_added", callback)
}

// OnV1InvoiceDiscountRemoved registers a callback to handle notifications about the "v1.invoice.discount_removed" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceDiscountRemoved(callback func(ctx context.Context, notif *V1InvoiceDiscountRemovedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.discount_removed", callback)
}

// OnV1InvoiceFinalizationFailed registers a callback to handle notifications about the "v1.invoice.finalization_failed" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceFinalizationFailed(callback func(ctx context.Context, notif *V1InvoiceFinalizationFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.finalization_failed", callback)
}

// OnV1InvoiceFinalized registers a callback to handle notifications about the "v1.invoice.finalized" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceFinalized(callback func(ctx context.Context, notif *V1InvoiceFinalizedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.finalized", callback)
}

// OnV1InvoiceLineItemAdded registers a callback to handle notifications about the "v1.invoice.line_item_added" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceLineItemAdded(callback func(ctx context.Context, notif *V1InvoiceLineItemAddedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.line_item_added", callback)
}

// OnV1InvoiceLineItemPricingChanged registers a callback to handle notifications about the "v1.invoice.line_item_pricing_changed" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceLineItemPricingChanged(callback func(ctx context.Context, notif *V1InvoiceLineItemPricingChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.invoice.line_item_pricing_changed", callback)
}

// OnV1InvoiceLineItemQuantityChanged registers a callback to handle notifications about the "v1.invoice.line_item_quantity_changed" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceLineItemQuantityChanged(callback func(ctx context.Context, notif *V1InvoiceLineItemQuantityChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.invoice.line_item_quantity_changed", callback)
}

// OnV1InvoiceLineItemRemoved registers a callback to handle notifications about the "v1.invoice.line_item_removed" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceLineItemRemoved(callback func(ctx context.Context, notif *V1InvoiceLineItemRemovedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.line_item_removed", callback)
}

// OnV1InvoiceMarkedUncollectible registers a callback to handle notifications about the "v1.invoice.marked_uncollectible" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceMarkedUncollectible(callback func(ctx context.Context, notif *V1InvoiceMarkedUncollectibleEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.marked_uncollectible", callback)
}

// OnV1InvoiceOverdue registers a callback to handle notifications about the "v1.invoice.overdue" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceOverdue(callback func(ctx context.Context, notif *V1InvoiceOverdueEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.overdue", callback)
}

// OnV1InvoiceOverpaid registers a callback to handle notifications about the "v1.invoice.overpaid" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceOverpaid(callback func(ctx context.Context, notif *V1InvoiceOverpaidEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.overpaid", callback)
}

// OnV1InvoicePaid registers a callback to handle notifications about the "v1.invoice.paid" event.
func (h *eventNotificationHandlerBase) OnV1InvoicePaid(callback func(ctx context.Context, notif *V1InvoicePaidEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.paid", callback)
}

// OnV1InvoicePaymentActionRequired registers a callback to handle notifications about the "v1.invoice.payment_action_required" event.
func (h *eventNotificationHandlerBase) OnV1InvoicePaymentActionRequired(callback func(ctx context.Context, notif *V1InvoicePaymentActionRequiredEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.payment_action_required", callback)
}

// OnV1InvoicePaymentAttemptRequired registers a callback to handle notifications about the "v1.invoice.payment_attempt_required" event.
func (h *eventNotificationHandlerBase) OnV1InvoicePaymentAttemptRequired(callback func(ctx context.Context, notif *V1InvoicePaymentAttemptRequiredEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.invoice.payment_attempt_required", callback)
}

// OnV1InvoicePaymentFailed registers a callback to handle notifications about the "v1.invoice.payment_failed" event.
func (h *eventNotificationHandlerBase) OnV1InvoicePaymentFailed(callback func(ctx context.Context, notif *V1InvoicePaymentFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.payment_failed", callback)
}

// OnV1InvoicePaymentSucceeded registers a callback to handle notifications about the "v1.invoice.payment_succeeded" event.
func (h *eventNotificationHandlerBase) OnV1InvoicePaymentSucceeded(callback func(ctx context.Context, notif *V1InvoicePaymentSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.payment_succeeded", callback)
}

// OnV1InvoiceSent registers a callback to handle notifications about the "v1.invoice.sent" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceSent(callback func(ctx context.Context, notif *V1InvoiceSentEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.sent", callback)
}

// OnV1InvoiceUpcoming registers a callback to handle notifications about the "v1.invoice.upcoming" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceUpcoming(callback func(ctx context.Context, notif *V1InvoiceUpcomingEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.upcoming", callback)
}

// OnV1InvoiceUpdated registers a callback to handle notifications about the "v1.invoice.updated" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceUpdated(callback func(ctx context.Context, notif *V1InvoiceUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.updated", callback)
}

// OnV1InvoiceVoided registers a callback to handle notifications about the "v1.invoice.voided" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceVoided(callback func(ctx context.Context, notif *V1InvoiceVoidedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.voided", callback)
}

// OnV1InvoiceWillBeDue registers a callback to handle notifications about the "v1.invoice.will_be_due" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceWillBeDue(callback func(ctx context.Context, notif *V1InvoiceWillBeDueEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice.will_be_due", callback)
}

// OnV1InvoicePaymentCanceled registers a callback to handle notifications about the "v1.invoice_payment.canceled" event.
func (h *eventNotificationHandlerBase) OnV1InvoicePaymentCanceled(callback func(ctx context.Context, notif *V1InvoicePaymentCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice_payment.canceled", callback)
}

// OnV1InvoicePaymentOpen registers a callback to handle notifications about the "v1.invoice_payment.open" event.
func (h *eventNotificationHandlerBase) OnV1InvoicePaymentOpen(callback func(ctx context.Context, notif *V1InvoicePaymentOpenEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice_payment.open", callback)
}

// OnV1InvoicePaymentPaid registers a callback to handle notifications about the "v1.invoice_payment.paid" event.
func (h *eventNotificationHandlerBase) OnV1InvoicePaymentPaid(callback func(ctx context.Context, notif *V1InvoicePaymentPaidEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoice_payment.paid", callback)
}

// OnV1InvoiceitemAmountChanged registers a callback to handle notifications about the "v1.invoiceitem.amount_changed" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceitemAmountChanged(callback func(ctx context.Context, notif *V1InvoiceitemAmountChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoiceitem.amount_changed", callback)
}

// OnV1InvoiceitemCreated registers a callback to handle notifications about the "v1.invoiceitem.created" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceitemCreated(callback func(ctx context.Context, notif *V1InvoiceitemCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoiceitem.created", callback)
}

// OnV1InvoiceitemDeleted registers a callback to handle notifications about the "v1.invoiceitem.deleted" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceitemDeleted(callback func(ctx context.Context, notif *V1InvoiceitemDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoiceitem.deleted", callback)
}

// OnV1InvoiceitemDiscountAdded registers a callback to handle notifications about the "v1.invoiceitem.discount_added" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceitemDiscountAdded(callback func(ctx context.Context, notif *V1InvoiceitemDiscountAddedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoiceitem.discount_added", callback)
}

// OnV1InvoiceitemDiscountRemoved registers a callback to handle notifications about the "v1.invoiceitem.discount_removed" event.
func (h *eventNotificationHandlerBase) OnV1InvoiceitemDiscountRemoved(callback func(ctx context.Context, notif *V1InvoiceitemDiscountRemovedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.invoiceitem.discount_removed", callback)
}

// OnV1IssuingAuthorizationClosed registers a callback to handle notifications about the "v1.issuing_authorization.closed" event.
func (h *eventNotificationHandlerBase) OnV1IssuingAuthorizationClosed(callback func(ctx context.Context, notif *V1IssuingAuthorizationClosedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_authorization.closed", callback)
}

// OnV1IssuingAuthorizationCreated registers a callback to handle notifications about the "v1.issuing_authorization.created" event.
func (h *eventNotificationHandlerBase) OnV1IssuingAuthorizationCreated(callback func(ctx context.Context, notif *V1IssuingAuthorizationCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_authorization.created", callback)
}

// OnV1IssuingAuthorizationExpired registers a callback to handle notifications about the "v1.issuing_authorization.expired" event.
func (h *eventNotificationHandlerBase) OnV1IssuingAuthorizationExpired(callback func(ctx context.Context, notif *V1IssuingAuthorizationExpiredEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_authorization.expired", callback)
}

// OnV1IssuingAuthorizationRequest registers a callback to handle notifications about the "v1.issuing_authorization.request" event.
func (h *eventNotificationHandlerBase) OnV1IssuingAuthorizationRequest(callback func(ctx context.Context, notif *V1IssuingAuthorizationRequestEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_authorization.request", callback)
}

// OnV1IssuingAuthorizationReversed registers a callback to handle notifications about the "v1.issuing_authorization.reversed" event.
func (h *eventNotificationHandlerBase) OnV1IssuingAuthorizationReversed(callback func(ctx context.Context, notif *V1IssuingAuthorizationReversedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_authorization.reversed", callback)
}

// OnV1IssuingAuthorizationUpdated registers a callback to handle notifications about the "v1.issuing_authorization.updated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingAuthorizationUpdated(callback func(ctx context.Context, notif *V1IssuingAuthorizationUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_authorization.updated", callback)
}

// OnV1IssuingCardActivated registers a callback to handle notifications about the "v1.issuing_card.activated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardActivated(callback func(ctx context.Context, notif *V1IssuingCardActivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_card.activated", callback)
}

// OnV1IssuingCardCanceled registers a callback to handle notifications about the "v1.issuing_card.canceled" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardCanceled(callback func(ctx context.Context, notif *V1IssuingCardCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_card.canceled", callback)
}

// OnV1IssuingCardCardDelivered registers a callback to handle notifications about the "v1.issuing_card.card_delivered" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardCardDelivered(callback func(ctx context.Context, notif *V1IssuingCardCardDeliveredEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_card.card_delivered", callback)
}

// OnV1IssuingCardCardDeliveryFailed registers a callback to handle notifications about the "v1.issuing_card.card_delivery_failed" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardCardDeliveryFailed(callback func(ctx context.Context, notif *V1IssuingCardCardDeliveryFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.issuing_card.card_delivery_failed", callback)
}

// OnV1IssuingCardCardReturned registers a callback to handle notifications about the "v1.issuing_card.card_returned" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardCardReturned(callback func(ctx context.Context, notif *V1IssuingCardCardReturnedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_card.card_returned", callback)
}

// OnV1IssuingCardCardShipped registers a callback to handle notifications about the "v1.issuing_card.card_shipped" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardCardShipped(callback func(ctx context.Context, notif *V1IssuingCardCardShippedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_card.card_shipped", callback)
}

// OnV1IssuingCardCreated registers a callback to handle notifications about the "v1.issuing_card.created" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardCreated(callback func(ctx context.Context, notif *V1IssuingCardCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_card.created", callback)
}

// OnV1IssuingCardDeactivated registers a callback to handle notifications about the "v1.issuing_card.deactivated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardDeactivated(callback func(ctx context.Context, notif *V1IssuingCardDeactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_card.deactivated", callback)
}

// OnV1IssuingCardOfflinePINActive registers a callback to handle notifications about the "v1.issuing_card.offline_pin_active" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardOfflinePINActive(callback func(ctx context.Context, notif *V1IssuingCardOfflinePINActiveEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_card.offline_pin_active", callback)
}

// OnV1IssuingCardOfflinePINBlocked registers a callback to handle notifications about the "v1.issuing_card.offline_pin_blocked" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardOfflinePINBlocked(callback func(ctx context.Context, notif *V1IssuingCardOfflinePINBlockedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.issuing_card.offline_pin_blocked", callback)
}

// OnV1IssuingCardOfflinePINUpdating registers a callback to handle notifications about the "v1.issuing_card.offline_pin_updating" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardOfflinePINUpdating(callback func(ctx context.Context, notif *V1IssuingCardOfflinePINUpdatingEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.issuing_card.offline_pin_updating", callback)
}

// OnV1IssuingCardOnlinePINActive registers a callback to handle notifications about the "v1.issuing_card.online_pin_active" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardOnlinePINActive(callback func(ctx context.Context, notif *V1IssuingCardOnlinePINActiveEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_card.online_pin_active", callback)
}

// OnV1IssuingCardOnlinePINBlocked registers a callback to handle notifications about the "v1.issuing_card.online_pin_blocked" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardOnlinePINBlocked(callback func(ctx context.Context, notif *V1IssuingCardOnlinePINBlockedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_card.online_pin_blocked", callback)
}

// OnV1IssuingCardReplaced registers a callback to handle notifications about the "v1.issuing_card.replaced" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardReplaced(callback func(ctx context.Context, notif *V1IssuingCardReplacedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_card.replaced", callback)
}

// OnV1IssuingCardUpdated registers a callback to handle notifications about the "v1.issuing_card.updated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardUpdated(callback func(ctx context.Context, notif *V1IssuingCardUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_card.updated", callback)
}

// OnV1IssuingCardholderActivated registers a callback to handle notifications about the "v1.issuing_cardholder.activated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardholderActivated(callback func(ctx context.Context, notif *V1IssuingCardholderActivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_cardholder.activated", callback)
}

// OnV1IssuingCardholderBillingAddressChanged registers a callback to handle notifications about the "v1.issuing_cardholder.billing_address_changed" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardholderBillingAddressChanged(callback func(ctx context.Context, notif *V1IssuingCardholderBillingAddressChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.issuing_cardholder.billing_address_changed", callback)
}

// OnV1IssuingCardholderBlocked registers a callback to handle notifications about the "v1.issuing_cardholder.blocked" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardholderBlocked(callback func(ctx context.Context, notif *V1IssuingCardholderBlockedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_cardholder.blocked", callback)
}

// OnV1IssuingCardholderCreated registers a callback to handle notifications about the "v1.issuing_cardholder.created" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardholderCreated(callback func(ctx context.Context, notif *V1IssuingCardholderCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_cardholder.created", callback)
}

// OnV1IssuingCardholderDeactivated registers a callback to handle notifications about the "v1.issuing_cardholder.deactivated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardholderDeactivated(callback func(ctx context.Context, notif *V1IssuingCardholderDeactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_cardholder.deactivated", callback)
}

// OnV1IssuingCardholderRequirementsChanged registers a callback to handle notifications about the "v1.issuing_cardholder.requirements_changed" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardholderRequirementsChanged(callback func(ctx context.Context, notif *V1IssuingCardholderRequirementsChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.issuing_cardholder.requirements_changed", callback)
}

// OnV1IssuingCardholderSpendingControlsChanged registers a callback to handle notifications about the "v1.issuing_cardholder.spending_controls_changed" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardholderSpendingControlsChanged(callback func(ctx context.Context, notif *V1IssuingCardholderSpendingControlsChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.issuing_cardholder.spending_controls_changed", callback)
}

// OnV1IssuingCardholderUpdated registers a callback to handle notifications about the "v1.issuing_cardholder.updated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingCardholderUpdated(callback func(ctx context.Context, notif *V1IssuingCardholderUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_cardholder.updated", callback)
}

// OnV1IssuingDisputeClosed registers a callback to handle notifications about the "v1.issuing_dispute.closed" event.
func (h *eventNotificationHandlerBase) OnV1IssuingDisputeClosed(callback func(ctx context.Context, notif *V1IssuingDisputeClosedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_dispute.closed", callback)
}

// OnV1IssuingDisputeCreated registers a callback to handle notifications about the "v1.issuing_dispute.created" event.
func (h *eventNotificationHandlerBase) OnV1IssuingDisputeCreated(callback func(ctx context.Context, notif *V1IssuingDisputeCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_dispute.created", callback)
}

// OnV1IssuingDisputeExpired registers a callback to handle notifications about the "v1.issuing_dispute.expired" event.
func (h *eventNotificationHandlerBase) OnV1IssuingDisputeExpired(callback func(ctx context.Context, notif *V1IssuingDisputeExpiredEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_dispute.expired", callback)
}

// OnV1IssuingDisputeFundsReinstated registers a callback to handle notifications about the "v1.issuing_dispute.funds_reinstated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingDisputeFundsReinstated(callback func(ctx context.Context, notif *V1IssuingDisputeFundsReinstatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.issuing_dispute.funds_reinstated", callback)
}

// OnV1IssuingDisputeFundsRescinded registers a callback to handle notifications about the "v1.issuing_dispute.funds_rescinded" event.
func (h *eventNotificationHandlerBase) OnV1IssuingDisputeFundsRescinded(callback func(ctx context.Context, notif *V1IssuingDisputeFundsRescindedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_dispute.funds_rescinded", callback)
}

// OnV1IssuingDisputeLost registers a callback to handle notifications about the "v1.issuing_dispute.lost" event.
func (h *eventNotificationHandlerBase) OnV1IssuingDisputeLost(callback func(ctx context.Context, notif *V1IssuingDisputeLostEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_dispute.lost", callback)
}

// OnV1IssuingDisputeSubmitted registers a callback to handle notifications about the "v1.issuing_dispute.submitted" event.
func (h *eventNotificationHandlerBase) OnV1IssuingDisputeSubmitted(callback func(ctx context.Context, notif *V1IssuingDisputeSubmittedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_dispute.submitted", callback)
}

// OnV1IssuingDisputeUpdated registers a callback to handle notifications about the "v1.issuing_dispute.updated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingDisputeUpdated(callback func(ctx context.Context, notif *V1IssuingDisputeUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_dispute.updated", callback)
}

// OnV1IssuingDisputeWon registers a callback to handle notifications about the "v1.issuing_dispute.won" event.
func (h *eventNotificationHandlerBase) OnV1IssuingDisputeWon(callback func(ctx context.Context, notif *V1IssuingDisputeWonEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_dispute.won", callback)
}

// OnV1IssuingPersonalizationDesignActivated registers a callback to handle notifications about the "v1.issuing_personalization_design.activated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingPersonalizationDesignActivated(callback func(ctx context.Context, notif *V1IssuingPersonalizationDesignActivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.issuing_personalization_design.activated", callback)
}

// OnV1IssuingPersonalizationDesignCreated registers a callback to handle notifications about the "v1.issuing_personalization_design.created" event.
func (h *eventNotificationHandlerBase) OnV1IssuingPersonalizationDesignCreated(callback func(ctx context.Context, notif *V1IssuingPersonalizationDesignCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.issuing_personalization_design.created", callback)
}

// OnV1IssuingPersonalizationDesignDeactivated registers a callback to handle notifications about the "v1.issuing_personalization_design.deactivated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingPersonalizationDesignDeactivated(callback func(ctx context.Context, notif *V1IssuingPersonalizationDesignDeactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.issuing_personalization_design.deactivated", callback)
}

// OnV1IssuingPersonalizationDesignRejected registers a callback to handle notifications about the "v1.issuing_personalization_design.rejected" event.
func (h *eventNotificationHandlerBase) OnV1IssuingPersonalizationDesignRejected(callback func(ctx context.Context, notif *V1IssuingPersonalizationDesignRejectedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.issuing_personalization_design.rejected", callback)
}

// OnV1IssuingPersonalizationDesignUpdated registers a callback to handle notifications about the "v1.issuing_personalization_design.updated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingPersonalizationDesignUpdated(callback func(ctx context.Context, notif *V1IssuingPersonalizationDesignUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.issuing_personalization_design.updated", callback)
}

// OnV1IssuingTokenActivated registers a callback to handle notifications about the "v1.issuing_token.activated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingTokenActivated(callback func(ctx context.Context, notif *V1IssuingTokenActivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_token.activated", callback)
}

// OnV1IssuingTokenCreated registers a callback to handle notifications about the "v1.issuing_token.created" event.
func (h *eventNotificationHandlerBase) OnV1IssuingTokenCreated(callback func(ctx context.Context, notif *V1IssuingTokenCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_token.created", callback)
}

// OnV1IssuingTokenDeleted registers a callback to handle notifications about the "v1.issuing_token.deleted" event.
func (h *eventNotificationHandlerBase) OnV1IssuingTokenDeleted(callback func(ctx context.Context, notif *V1IssuingTokenDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_token.deleted", callback)
}

// OnV1IssuingTokenMigrated registers a callback to handle notifications about the "v1.issuing_token.migrated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingTokenMigrated(callback func(ctx context.Context, notif *V1IssuingTokenMigratedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_token.migrated", callback)
}

// OnV1IssuingTokenSuspended registers a callback to handle notifications about the "v1.issuing_token.suspended" event.
func (h *eventNotificationHandlerBase) OnV1IssuingTokenSuspended(callback func(ctx context.Context, notif *V1IssuingTokenSuspendedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_token.suspended", callback)
}

// OnV1IssuingTokenUpdated registers a callback to handle notifications about the "v1.issuing_token.updated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingTokenUpdated(callback func(ctx context.Context, notif *V1IssuingTokenUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_token.updated", callback)
}

// OnV1IssuingTransactionCreated registers a callback to handle notifications about the "v1.issuing_transaction.created" event.
func (h *eventNotificationHandlerBase) OnV1IssuingTransactionCreated(callback func(ctx context.Context, notif *V1IssuingTransactionCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_transaction.created", callback)
}

// OnV1IssuingTransactionDisputeLinked registers a callback to handle notifications about the "v1.issuing_transaction.dispute_linked" event.
func (h *eventNotificationHandlerBase) OnV1IssuingTransactionDisputeLinked(callback func(ctx context.Context, notif *V1IssuingTransactionDisputeLinkedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.issuing_transaction.dispute_linked", callback)
}

// OnV1IssuingTransactionPurchaseDetailsReceiptUpdated registers a callback to handle notifications about the "v1.issuing_transaction.purchase_details_receipt_updated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingTransactionPurchaseDetailsReceiptUpdated(callback func(ctx context.Context, notif *V1IssuingTransactionPurchaseDetailsReceiptUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.issuing_transaction.purchase_details_receipt_updated", callback)
}

// OnV1IssuingTransactionUpdated registers a callback to handle notifications about the "v1.issuing_transaction.updated" event.
func (h *eventNotificationHandlerBase) OnV1IssuingTransactionUpdated(callback func(ctx context.Context, notif *V1IssuingTransactionUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.issuing_transaction.updated", callback)
}

// OnV1MandateActive registers a callback to handle notifications about the "v1.mandate.active" event.
func (h *eventNotificationHandlerBase) OnV1MandateActive(callback func(ctx context.Context, notif *V1MandateActiveEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.mandate.active", callback)
}

// OnV1MandateInactive registers a callback to handle notifications about the "v1.mandate.inactive" event.
func (h *eventNotificationHandlerBase) OnV1MandateInactive(callback func(ctx context.Context, notif *V1MandateInactiveEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.mandate.inactive", callback)
}

// OnV1MandatePending registers a callback to handle notifications about the "v1.mandate.pending" event.
func (h *eventNotificationHandlerBase) OnV1MandatePending(callback func(ctx context.Context, notif *V1MandatePendingEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.mandate.pending", callback)
}

// OnV1MandateUpdated registers a callback to handle notifications about the "v1.mandate.updated" event.
func (h *eventNotificationHandlerBase) OnV1MandateUpdated(callback func(ctx context.Context, notif *V1MandateUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.mandate.updated", callback)
}

// OnV1PaymentAttemptRecordEntryAnomalousGuaranteed registers a callback to handle notifications about the "v1.payment_attempt_record_entry.anomalous_guaranteed" event.
func (h *eventNotificationHandlerBase) OnV1PaymentAttemptRecordEntryAnomalousGuaranteed(callback func(ctx context.Context, notif *V1PaymentAttemptRecordEntryAnomalousGuaranteedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_attempt_record_entry.anomalous_guaranteed", callback)
}

// OnV1PaymentAttemptRecordEntryAuthenticated registers a callback to handle notifications about the "v1.payment_attempt_record_entry.authenticated" event.
func (h *eventNotificationHandlerBase) OnV1PaymentAttemptRecordEntryAuthenticated(callback func(ctx context.Context, notif *V1PaymentAttemptRecordEntryAuthenticatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_attempt_record_entry.authenticated", callback)
}

// OnV1PaymentAttemptRecordEntryAuthorized registers a callback to handle notifications about the "v1.payment_attempt_record_entry.authorized" event.
func (h *eventNotificationHandlerBase) OnV1PaymentAttemptRecordEntryAuthorized(callback func(ctx context.Context, notif *V1PaymentAttemptRecordEntryAuthorizedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_attempt_record_entry.authorized", callback)
}

// OnV1PaymentAttemptRecordEntryCanceled registers a callback to handle notifications about the "v1.payment_attempt_record_entry.canceled" event.
func (h *eventNotificationHandlerBase) OnV1PaymentAttemptRecordEntryCanceled(callback func(ctx context.Context, notif *V1PaymentAttemptRecordEntryCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_attempt_record_entry.canceled", callback)
}

// OnV1PaymentAttemptRecordEntryCaptureInitiated registers a callback to handle notifications about the "v1.payment_attempt_record_entry.capture_initiated" event.
func (h *eventNotificationHandlerBase) OnV1PaymentAttemptRecordEntryCaptureInitiated(callback func(ctx context.Context, notif *V1PaymentAttemptRecordEntryCaptureInitiatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_attempt_record_entry.capture_initiated", callback)
}

// OnV1PaymentAttemptRecordEntryCaptureSettled registers a callback to handle notifications about the "v1.payment_attempt_record_entry.capture_settled" event.
func (h *eventNotificationHandlerBase) OnV1PaymentAttemptRecordEntryCaptureSettled(callback func(ctx context.Context, notif *V1PaymentAttemptRecordEntryCaptureSettledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_attempt_record_entry.capture_settled", callback)
}

// OnV1PaymentAttemptRecordEntryFailed registers a callback to handle notifications about the "v1.payment_attempt_record_entry.failed" event.
func (h *eventNotificationHandlerBase) OnV1PaymentAttemptRecordEntryFailed(callback func(ctx context.Context, notif *V1PaymentAttemptRecordEntryFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_attempt_record_entry.failed", callback)
}

// OnV1PaymentAttemptRecordEntryGuaranteed registers a callback to handle notifications about the "v1.payment_attempt_record_entry.guaranteed" event.
func (h *eventNotificationHandlerBase) OnV1PaymentAttemptRecordEntryGuaranteed(callback func(ctx context.Context, notif *V1PaymentAttemptRecordEntryGuaranteedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_attempt_record_entry.guaranteed", callback)
}

// OnV1PaymentAttemptRecordEntryInitiated registers a callback to handle notifications about the "v1.payment_attempt_record_entry.initiated" event.
func (h *eventNotificationHandlerBase) OnV1PaymentAttemptRecordEntryInitiated(callback func(ctx context.Context, notif *V1PaymentAttemptRecordEntryInitiatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_attempt_record_entry.initiated", callback)
}

// OnV1PaymentAttemptRecordEntryRefundFailed registers a callback to handle notifications about the "v1.payment_attempt_record_entry.refund_failed" event.
func (h *eventNotificationHandlerBase) OnV1PaymentAttemptRecordEntryRefundFailed(callback func(ctx context.Context, notif *V1PaymentAttemptRecordEntryRefundFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_attempt_record_entry.refund_failed", callback)
}

// OnV1PaymentAttemptRecordEntryRefundInitiated registers a callback to handle notifications about the "v1.payment_attempt_record_entry.refund_initiated" event.
func (h *eventNotificationHandlerBase) OnV1PaymentAttemptRecordEntryRefundInitiated(callback func(ctx context.Context, notif *V1PaymentAttemptRecordEntryRefundInitiatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_attempt_record_entry.refund_initiated", callback)
}

// OnV1PaymentAttemptRecordEntryRefunded registers a callback to handle notifications about the "v1.payment_attempt_record_entry.refunded" event.
func (h *eventNotificationHandlerBase) OnV1PaymentAttemptRecordEntryRefunded(callback func(ctx context.Context, notif *V1PaymentAttemptRecordEntryRefundedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_attempt_record_entry.refunded", callback)
}

// OnV1PaymentIntentAmountCapturableUpdated registers a callback to handle notifications about the "v1.payment_intent.amount_capturable_updated" event.
func (h *eventNotificationHandlerBase) OnV1PaymentIntentAmountCapturableUpdated(callback func(ctx context.Context, notif *V1PaymentIntentAmountCapturableUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_intent.amount_capturable_updated", callback)
}

// OnV1PaymentIntentCanceled registers a callback to handle notifications about the "v1.payment_intent.canceled" event.
func (h *eventNotificationHandlerBase) OnV1PaymentIntentCanceled(callback func(ctx context.Context, notif *V1PaymentIntentCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_intent.canceled", callback)
}

// OnV1PaymentIntentCreated registers a callback to handle notifications about the "v1.payment_intent.created" event.
func (h *eventNotificationHandlerBase) OnV1PaymentIntentCreated(callback func(ctx context.Context, notif *V1PaymentIntentCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_intent.created", callback)
}

// OnV1PaymentIntentPartiallyFunded registers a callback to handle notifications about the "v1.payment_intent.partially_funded" event.
func (h *eventNotificationHandlerBase) OnV1PaymentIntentPartiallyFunded(callback func(ctx context.Context, notif *V1PaymentIntentPartiallyFundedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_intent.partially_funded", callback)
}

// OnV1PaymentIntentPaymentFailed registers a callback to handle notifications about the "v1.payment_intent.payment_failed" event.
func (h *eventNotificationHandlerBase) OnV1PaymentIntentPaymentFailed(callback func(ctx context.Context, notif *V1PaymentIntentPaymentFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_intent.payment_failed", callback)
}

// OnV1PaymentIntentProcessing registers a callback to handle notifications about the "v1.payment_intent.processing" event.
func (h *eventNotificationHandlerBase) OnV1PaymentIntentProcessing(callback func(ctx context.Context, notif *V1PaymentIntentProcessingEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_intent.processing", callback)
}

// OnV1PaymentIntentRequiresAction registers a callback to handle notifications about the "v1.payment_intent.requires_action" event.
func (h *eventNotificationHandlerBase) OnV1PaymentIntentRequiresAction(callback func(ctx context.Context, notif *V1PaymentIntentRequiresActionEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_intent.requires_action", callback)
}

// OnV1PaymentIntentRequiresCapture registers a callback to handle notifications about the "v1.payment_intent.requires_capture" event.
func (h *eventNotificationHandlerBase) OnV1PaymentIntentRequiresCapture(callback func(ctx context.Context, notif *V1PaymentIntentRequiresCaptureEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_intent.requires_capture", callback)
}

// OnV1PaymentIntentRequiresReauthorization registers a callback to handle notifications about the "v1.payment_intent.requires_reauthorization" event.
func (h *eventNotificationHandlerBase) OnV1PaymentIntentRequiresReauthorization(callback func(ctx context.Context, notif *V1PaymentIntentRequiresReauthorizationEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_intent.requires_reauthorization", callback)
}

// OnV1PaymentIntentSucceeded registers a callback to handle notifications about the "v1.payment_intent.succeeded" event.
func (h *eventNotificationHandlerBase) OnV1PaymentIntentSucceeded(callback func(ctx context.Context, notif *V1PaymentIntentSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_intent.succeeded", callback)
}

// OnV1PaymentLinkActivated registers a callback to handle notifications about the "v1.payment_link.activated" event.
func (h *eventNotificationHandlerBase) OnV1PaymentLinkActivated(callback func(ctx context.Context, notif *V1PaymentLinkActivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_link.activated", callback)
}

// OnV1PaymentLinkCreated registers a callback to handle notifications about the "v1.payment_link.created" event.
func (h *eventNotificationHandlerBase) OnV1PaymentLinkCreated(callback func(ctx context.Context, notif *V1PaymentLinkCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_link.created", callback)
}

// OnV1PaymentLinkDeactivated registers a callback to handle notifications about the "v1.payment_link.deactivated" event.
func (h *eventNotificationHandlerBase) OnV1PaymentLinkDeactivated(callback func(ctx context.Context, notif *V1PaymentLinkDeactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_link.deactivated", callback)
}

// OnV1PaymentLinkUpdated registers a callback to handle notifications about the "v1.payment_link.updated" event.
func (h *eventNotificationHandlerBase) OnV1PaymentLinkUpdated(callback func(ctx context.Context, notif *V1PaymentLinkUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_link.updated", callback)
}

// OnV1PaymentMethodAllowRedisplayChanged registers a callback to handle notifications about the "v1.payment_method.allow_redisplay_changed" event.
func (h *eventNotificationHandlerBase) OnV1PaymentMethodAllowRedisplayChanged(callback func(ctx context.Context, notif *V1PaymentMethodAllowRedisplayChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_method.allow_redisplay_changed", callback)
}

// OnV1PaymentMethodAttached registers a callback to handle notifications about the "v1.payment_method.attached" event.
func (h *eventNotificationHandlerBase) OnV1PaymentMethodAttached(callback func(ctx context.Context, notif *V1PaymentMethodAttachedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_method.attached", callback)
}

// OnV1PaymentMethodAutomaticallyUpdated registers a callback to handle notifications about the "v1.payment_method.automatically_updated" event.
func (h *eventNotificationHandlerBase) OnV1PaymentMethodAutomaticallyUpdated(callback func(ctx context.Context, notif *V1PaymentMethodAutomaticallyUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.payment_method.automatically_updated", callback)
}

// OnV1PaymentMethodCreated registers a callback to handle notifications about the "v1.payment_method.created" event.
func (h *eventNotificationHandlerBase) OnV1PaymentMethodCreated(callback func(ctx context.Context, notif *V1PaymentMethodCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_method.created", callback)
}

// OnV1PaymentMethodDetached registers a callback to handle notifications about the "v1.payment_method.detached" event.
func (h *eventNotificationHandlerBase) OnV1PaymentMethodDetached(callback func(ctx context.Context, notif *V1PaymentMethodDetachedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_method.detached", callback)
}

// OnV1PaymentMethodUpdated registers a callback to handle notifications about the "v1.payment_method.updated" event.
func (h *eventNotificationHandlerBase) OnV1PaymentMethodUpdated(callback func(ctx context.Context, notif *V1PaymentMethodUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payment_method.updated", callback)
}

// OnV1PayoutCanceled registers a callback to handle notifications about the "v1.payout.canceled" event.
func (h *eventNotificationHandlerBase) OnV1PayoutCanceled(callback func(ctx context.Context, notif *V1PayoutCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payout.canceled", callback)
}

// OnV1PayoutCreated registers a callback to handle notifications about the "v1.payout.created" event.
func (h *eventNotificationHandlerBase) OnV1PayoutCreated(callback func(ctx context.Context, notif *V1PayoutCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payout.created", callback)
}

// OnV1PayoutFailed registers a callback to handle notifications about the "v1.payout.failed" event.
func (h *eventNotificationHandlerBase) OnV1PayoutFailed(callback func(ctx context.Context, notif *V1PayoutFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payout.failed", callback)
}

// OnV1PayoutInTransit registers a callback to handle notifications about the "v1.payout.in_transit" event.
func (h *eventNotificationHandlerBase) OnV1PayoutInTransit(callback func(ctx context.Context, notif *V1PayoutInTransitEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payout.in_transit", callback)
}

// OnV1PayoutPaid registers a callback to handle notifications about the "v1.payout.paid" event.
func (h *eventNotificationHandlerBase) OnV1PayoutPaid(callback func(ctx context.Context, notif *V1PayoutPaidEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payout.paid", callback)
}

// OnV1PayoutReconciliationCompleted registers a callback to handle notifications about the "v1.payout.reconciliation_completed" event.
func (h *eventNotificationHandlerBase) OnV1PayoutReconciliationCompleted(callback func(ctx context.Context, notif *V1PayoutReconciliationCompletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payout.reconciliation_completed", callback)
}

// OnV1PayoutUpdated registers a callback to handle notifications about the "v1.payout.updated" event.
func (h *eventNotificationHandlerBase) OnV1PayoutUpdated(callback func(ctx context.Context, notif *V1PayoutUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.payout.updated", callback)
}

// OnV1PersonAddressChanged registers a callback to handle notifications about the "v1.person.address_changed" event.
func (h *eventNotificationHandlerBase) OnV1PersonAddressChanged(callback func(ctx context.Context, notif *V1PersonAddressChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.person.address_changed", callback)
}

// OnV1PersonCreated registers a callback to handle notifications about the "v1.person.created" event.
func (h *eventNotificationHandlerBase) OnV1PersonCreated(callback func(ctx context.Context, notif *V1PersonCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.person.created", callback)
}

// OnV1PersonDeleted registers a callback to handle notifications about the "v1.person.deleted" event.
func (h *eventNotificationHandlerBase) OnV1PersonDeleted(callback func(ctx context.Context, notif *V1PersonDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.person.deleted", callback)
}

// OnV1PersonIDNumberChanged registers a callback to handle notifications about the "v1.person.id_number_changed" event.
func (h *eventNotificationHandlerBase) OnV1PersonIDNumberChanged(callback func(ctx context.Context, notif *V1PersonIDNumberChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.person.id_number_changed", callback)
}

// OnV1PersonRelationshipChanged registers a callback to handle notifications about the "v1.person.relationship_changed" event.
func (h *eventNotificationHandlerBase) OnV1PersonRelationshipChanged(callback func(ctx context.Context, notif *V1PersonRelationshipChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.person.relationship_changed", callback)
}

// OnV1PersonRequirementsChanged registers a callback to handle notifications about the "v1.person.requirements_changed" event.
func (h *eventNotificationHandlerBase) OnV1PersonRequirementsChanged(callback func(ctx context.Context, notif *V1PersonRequirementsChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.person.requirements_changed", callback)
}

// OnV1PersonUpdated registers a callback to handle notifications about the "v1.person.updated" event.
func (h *eventNotificationHandlerBase) OnV1PersonUpdated(callback func(ctx context.Context, notif *V1PersonUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.person.updated", callback)
}

// OnV1PlanCreated registers a callback to handle notifications about the "v1.plan.created" event.
func (h *eventNotificationHandlerBase) OnV1PlanCreated(callback func(ctx context.Context, notif *V1PlanCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.plan.created", callback)
}

// OnV1PlanDeleted registers a callback to handle notifications about the "v1.plan.deleted" event.
func (h *eventNotificationHandlerBase) OnV1PlanDeleted(callback func(ctx context.Context, notif *V1PlanDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.plan.deleted", callback)
}

// OnV1PlanUpdated registers a callback to handle notifications about the "v1.plan.updated" event.
func (h *eventNotificationHandlerBase) OnV1PlanUpdated(callback func(ctx context.Context, notif *V1PlanUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.plan.updated", callback)
}

// OnV1PriceActivated registers a callback to handle notifications about the "v1.price.activated" event.
func (h *eventNotificationHandlerBase) OnV1PriceActivated(callback func(ctx context.Context, notif *V1PriceActivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.price.activated", callback)
}

// OnV1PriceCreated registers a callback to handle notifications about the "v1.price.created" event.
func (h *eventNotificationHandlerBase) OnV1PriceCreated(callback func(ctx context.Context, notif *V1PriceCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.price.created", callback)
}

// OnV1PriceDeactivated registers a callback to handle notifications about the "v1.price.deactivated" event.
func (h *eventNotificationHandlerBase) OnV1PriceDeactivated(callback func(ctx context.Context, notif *V1PriceDeactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.price.deactivated", callback)
}

// OnV1PriceDeleted registers a callback to handle notifications about the "v1.price.deleted" event.
func (h *eventNotificationHandlerBase) OnV1PriceDeleted(callback func(ctx context.Context, notif *V1PriceDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.price.deleted", callback)
}

// OnV1PriceLookupKeyChanged registers a callback to handle notifications about the "v1.price.lookup_key_changed" event.
func (h *eventNotificationHandlerBase) OnV1PriceLookupKeyChanged(callback func(ctx context.Context, notif *V1PriceLookupKeyChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.price.lookup_key_changed", callback)
}

// OnV1PriceTaxBehaviorChanged registers a callback to handle notifications about the "v1.price.tax_behavior_changed" event.
func (h *eventNotificationHandlerBase) OnV1PriceTaxBehaviorChanged(callback func(ctx context.Context, notif *V1PriceTaxBehaviorChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.price.tax_behavior_changed", callback)
}

// OnV1PriceUpdated registers a callback to handle notifications about the "v1.price.updated" event.
func (h *eventNotificationHandlerBase) OnV1PriceUpdated(callback func(ctx context.Context, notif *V1PriceUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.price.updated", callback)
}

// OnV1ProductActivated registers a callback to handle notifications about the "v1.product.activated" event.
func (h *eventNotificationHandlerBase) OnV1ProductActivated(callback func(ctx context.Context, notif *V1ProductActivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.product.activated", callback)
}

// OnV1ProductCreated registers a callback to handle notifications about the "v1.product.created" event.
func (h *eventNotificationHandlerBase) OnV1ProductCreated(callback func(ctx context.Context, notif *V1ProductCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.product.created", callback)
}

// OnV1ProductDeactivated registers a callback to handle notifications about the "v1.product.deactivated" event.
func (h *eventNotificationHandlerBase) OnV1ProductDeactivated(callback func(ctx context.Context, notif *V1ProductDeactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.product.deactivated", callback)
}

// OnV1ProductDefaultPriceChanged registers a callback to handle notifications about the "v1.product.default_price_changed" event.
func (h *eventNotificationHandlerBase) OnV1ProductDefaultPriceChanged(callback func(ctx context.Context, notif *V1ProductDefaultPriceChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.product.default_price_changed", callback)
}

// OnV1ProductDeleted registers a callback to handle notifications about the "v1.product.deleted" event.
func (h *eventNotificationHandlerBase) OnV1ProductDeleted(callback func(ctx context.Context, notif *V1ProductDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.product.deleted", callback)
}

// OnV1ProductTaxCodeChanged registers a callback to handle notifications about the "v1.product.tax_code_changed" event.
func (h *eventNotificationHandlerBase) OnV1ProductTaxCodeChanged(callback func(ctx context.Context, notif *V1ProductTaxCodeChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.product.tax_code_changed", callback)
}

// OnV1ProductUpdated registers a callback to handle notifications about the "v1.product.updated" event.
func (h *eventNotificationHandlerBase) OnV1ProductUpdated(callback func(ctx context.Context, notif *V1ProductUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.product.updated", callback)
}

// OnV1PromotionCodeCreated registers a callback to handle notifications about the "v1.promotion_code.created" event.
func (h *eventNotificationHandlerBase) OnV1PromotionCodeCreated(callback func(ctx context.Context, notif *V1PromotionCodeCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.promotion_code.created", callback)
}

// OnV1PromotionCodeFullyRedeemed registers a callback to handle notifications about the "v1.promotion_code.fully_redeemed" event.
func (h *eventNotificationHandlerBase) OnV1PromotionCodeFullyRedeemed(callback func(ctx context.Context, notif *V1PromotionCodeFullyRedeemedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.promotion_code.fully_redeemed", callback)
}

// OnV1PromotionCodeUpdated registers a callback to handle notifications about the "v1.promotion_code.updated" event.
func (h *eventNotificationHandlerBase) OnV1PromotionCodeUpdated(callback func(ctx context.Context, notif *V1PromotionCodeUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.promotion_code.updated", callback)
}

// OnV1QuoteAccepted registers a callback to handle notifications about the "v1.quote.accepted" event.
func (h *eventNotificationHandlerBase) OnV1QuoteAccepted(callback func(ctx context.Context, notif *V1QuoteAcceptedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.quote.accepted", callback)
}

// OnV1QuoteCanceled registers a callback to handle notifications about the "v1.quote.canceled" event.
func (h *eventNotificationHandlerBase) OnV1QuoteCanceled(callback func(ctx context.Context, notif *V1QuoteCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.quote.canceled", callback)
}

// OnV1QuoteCreated registers a callback to handle notifications about the "v1.quote.created" event.
func (h *eventNotificationHandlerBase) OnV1QuoteCreated(callback func(ctx context.Context, notif *V1QuoteCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.quote.created", callback)
}

// OnV1QuoteFinalized registers a callback to handle notifications about the "v1.quote.finalized" event.
func (h *eventNotificationHandlerBase) OnV1QuoteFinalized(callback func(ctx context.Context, notif *V1QuoteFinalizedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.quote.finalized", callback)
}

// OnV1RadarEarlyFraudWarningActionableChanged registers a callback to handle notifications about the "v1.radar.early_fraud_warning.actionable_changed" event.
func (h *eventNotificationHandlerBase) OnV1RadarEarlyFraudWarningActionableChanged(callback func(ctx context.Context, notif *V1RadarEarlyFraudWarningActionableChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.radar.early_fraud_warning.actionable_changed", callback)
}

// OnV1RadarEarlyFraudWarningCreated registers a callback to handle notifications about the "v1.radar.early_fraud_warning.created" event.
func (h *eventNotificationHandlerBase) OnV1RadarEarlyFraudWarningCreated(callback func(ctx context.Context, notif *V1RadarEarlyFraudWarningCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.radar.early_fraud_warning.created", callback)
}

// OnV1RadarEarlyFraudWarningUpdated registers a callback to handle notifications about the "v1.radar.early_fraud_warning.updated" event.
func (h *eventNotificationHandlerBase) OnV1RadarEarlyFraudWarningUpdated(callback func(ctx context.Context, notif *V1RadarEarlyFraudWarningUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.radar.early_fraud_warning.updated", callback)
}

// OnV1RefundCanceled registers a callback to handle notifications about the "v1.refund.canceled" event.
func (h *eventNotificationHandlerBase) OnV1RefundCanceled(callback func(ctx context.Context, notif *V1RefundCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.refund.canceled", callback)
}

// OnV1RefundCreated registers a callback to handle notifications about the "v1.refund.created" event.
func (h *eventNotificationHandlerBase) OnV1RefundCreated(callback func(ctx context.Context, notif *V1RefundCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.refund.created", callback)
}

// OnV1RefundFailed registers a callback to handle notifications about the "v1.refund.failed" event.
func (h *eventNotificationHandlerBase) OnV1RefundFailed(callback func(ctx context.Context, notif *V1RefundFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.refund.failed", callback)
}

// OnV1RefundPending registers a callback to handle notifications about the "v1.refund.pending" event.
func (h *eventNotificationHandlerBase) OnV1RefundPending(callback func(ctx context.Context, notif *V1RefundPendingEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.refund.pending", callback)
}

// OnV1RefundRequiresAction registers a callback to handle notifications about the "v1.refund.requires_action" event.
func (h *eventNotificationHandlerBase) OnV1RefundRequiresAction(callback func(ctx context.Context, notif *V1RefundRequiresActionEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.refund.requires_action", callback)
}

// OnV1RefundSucceeded registers a callback to handle notifications about the "v1.refund.succeeded" event.
func (h *eventNotificationHandlerBase) OnV1RefundSucceeded(callback func(ctx context.Context, notif *V1RefundSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.refund.succeeded", callback)
}

// OnV1RefundUpdated registers a callback to handle notifications about the "v1.refund.updated" event.
func (h *eventNotificationHandlerBase) OnV1RefundUpdated(callback func(ctx context.Context, notif *V1RefundUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.refund.updated", callback)
}

// OnV1ReportingReportTypeDataAvailable registers a callback to handle notifications about the "v1.reporting.report_type.data_available" event.
func (h *eventNotificationHandlerBase) OnV1ReportingReportTypeDataAvailable(callback func(ctx context.Context, notif *V1ReportingReportTypeDataAvailableEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.reporting.report_type.data_available", callback)
}

// OnV1ReserveHoldReleaseScheduleChanged registers a callback to handle notifications about the "v1.reserve.hold.release_schedule_changed" event.
func (h *eventNotificationHandlerBase) OnV1ReserveHoldReleaseScheduleChanged(callback func(ctx context.Context, notif *V1ReserveHoldReleaseScheduleChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.reserve.hold.release_schedule_changed", callback)
}

// OnV1ReservePlanPercentChanged registers a callback to handle notifications about the "v1.reserve.plan.percent_changed" event.
func (h *eventNotificationHandlerBase) OnV1ReservePlanPercentChanged(callback func(ctx context.Context, notif *V1ReservePlanPercentChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.reserve.plan.percent_changed", callback)
}

// OnV1ReviewApproved registers a callback to handle notifications about the "v1.review.approved" event.
func (h *eventNotificationHandlerBase) OnV1ReviewApproved(callback func(ctx context.Context, notif *V1ReviewApprovedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.review.approved", callback)
}

// OnV1ReviewClosed registers a callback to handle notifications about the "v1.review.closed" event.
func (h *eventNotificationHandlerBase) OnV1ReviewClosed(callback func(ctx context.Context, notif *V1ReviewClosedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.review.closed", callback)
}

// OnV1ReviewOpened registers a callback to handle notifications about the "v1.review.opened" event.
func (h *eventNotificationHandlerBase) OnV1ReviewOpened(callback func(ctx context.Context, notif *V1ReviewOpenedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.review.opened", callback)
}

// OnV1SetupIntentCanceled registers a callback to handle notifications about the "v1.setup_intent.canceled" event.
func (h *eventNotificationHandlerBase) OnV1SetupIntentCanceled(callback func(ctx context.Context, notif *V1SetupIntentCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.setup_intent.canceled", callback)
}

// OnV1SetupIntentCreated registers a callback to handle notifications about the "v1.setup_intent.created" event.
func (h *eventNotificationHandlerBase) OnV1SetupIntentCreated(callback func(ctx context.Context, notif *V1SetupIntentCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.setup_intent.created", callback)
}

// OnV1SetupIntentProcessing registers a callback to handle notifications about the "v1.setup_intent.processing" event.
func (h *eventNotificationHandlerBase) OnV1SetupIntentProcessing(callback func(ctx context.Context, notif *V1SetupIntentProcessingEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.setup_intent.processing", callback)
}

// OnV1SetupIntentRequiresAction registers a callback to handle notifications about the "v1.setup_intent.requires_action" event.
func (h *eventNotificationHandlerBase) OnV1SetupIntentRequiresAction(callback func(ctx context.Context, notif *V1SetupIntentRequiresActionEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.setup_intent.requires_action", callback)
}

// OnV1SetupIntentRequiresConfirmation registers a callback to handle notifications about the "v1.setup_intent.requires_confirmation" event.
func (h *eventNotificationHandlerBase) OnV1SetupIntentRequiresConfirmation(callback func(ctx context.Context, notif *V1SetupIntentRequiresConfirmationEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.setup_intent.requires_confirmation", callback)
}

// OnV1SetupIntentRequiresPaymentMethod registers a callback to handle notifications about the "v1.setup_intent.requires_payment_method" event.
func (h *eventNotificationHandlerBase) OnV1SetupIntentRequiresPaymentMethod(callback func(ctx context.Context, notif *V1SetupIntentRequiresPaymentMethodEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.setup_intent.requires_payment_method", callback)
}

// OnV1SetupIntentSetupFailed registers a callback to handle notifications about the "v1.setup_intent.setup_failed" event.
func (h *eventNotificationHandlerBase) OnV1SetupIntentSetupFailed(callback func(ctx context.Context, notif *V1SetupIntentSetupFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.setup_intent.setup_failed", callback)
}

// OnV1SetupIntentSucceeded registers a callback to handle notifications about the "v1.setup_intent.succeeded" event.
func (h *eventNotificationHandlerBase) OnV1SetupIntentSucceeded(callback func(ctx context.Context, notif *V1SetupIntentSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.setup_intent.succeeded", callback)
}

// OnV1SigmaScheduledQueryRunCreated registers a callback to handle notifications about the "v1.sigma.scheduled_query_run.created" event.
func (h *eventNotificationHandlerBase) OnV1SigmaScheduledQueryRunCreated(callback func(ctx context.Context, notif *V1SigmaScheduledQueryRunCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.sigma.scheduled_query_run.created", callback)
}

// OnV1SourceCanceled registers a callback to handle notifications about the "v1.source.canceled" event.
func (h *eventNotificationHandlerBase) OnV1SourceCanceled(callback func(ctx context.Context, notif *V1SourceCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.source.canceled", callback)
}

// OnV1SourceChargeable registers a callback to handle notifications about the "v1.source.chargeable" event.
func (h *eventNotificationHandlerBase) OnV1SourceChargeable(callback func(ctx context.Context, notif *V1SourceChargeableEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.source.chargeable", callback)
}

// OnV1SourceConsumed registers a callback to handle notifications about the "v1.source.consumed" event.
func (h *eventNotificationHandlerBase) OnV1SourceConsumed(callback func(ctx context.Context, notif *V1SourceConsumedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.source.consumed", callback)
}

// OnV1SourceFailed registers a callback to handle notifications about the "v1.source.failed" event.
func (h *eventNotificationHandlerBase) OnV1SourceFailed(callback func(ctx context.Context, notif *V1SourceFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.source.failed", callback)
}

// OnV1SourceMandateNotificationPending registers a callback to handle notifications about the "v1.source.mandate_notification.pending" event.
func (h *eventNotificationHandlerBase) OnV1SourceMandateNotificationPending(callback func(ctx context.Context, notif *V1SourceMandateNotificationPendingEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.source.mandate_notification.pending", callback)
}

// OnV1SourceMandateNotificationSubmitted registers a callback to handle notifications about the "v1.source.mandate_notification.submitted" event.
func (h *eventNotificationHandlerBase) OnV1SourceMandateNotificationSubmitted(callback func(ctx context.Context, notif *V1SourceMandateNotificationSubmittedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.source.mandate_notification.submitted", callback)
}

// OnV1SourceMandateRevoked registers a callback to handle notifications about the "v1.source.mandate_revoked" event.
func (h *eventNotificationHandlerBase) OnV1SourceMandateRevoked(callback func(ctx context.Context, notif *V1SourceMandateRevokedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.source.mandate_revoked", callback)
}

// OnV1SourcePending registers a callback to handle notifications about the "v1.source.pending" event.
func (h *eventNotificationHandlerBase) OnV1SourcePending(callback func(ctx context.Context, notif *V1SourcePendingEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.source.pending", callback)
}

// OnV1SourceRefundAttributesRequired registers a callback to handle notifications about the "v1.source.refund_attributes_required" event.
func (h *eventNotificationHandlerBase) OnV1SourceRefundAttributesRequired(callback func(ctx context.Context, notif *V1SourceRefundAttributesRequiredEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.source.refund_attributes_required", callback)
}

// OnV1SourceTransactionFailed registers a callback to handle notifications about the "v1.source.transaction.failed" event.
func (h *eventNotificationHandlerBase) OnV1SourceTransactionFailed(callback func(ctx context.Context, notif *V1SourceTransactionFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.source.transaction.failed", callback)
}

// OnV1SourceTransactionPending registers a callback to handle notifications about the "v1.source.transaction.pending" event.
func (h *eventNotificationHandlerBase) OnV1SourceTransactionPending(callback func(ctx context.Context, notif *V1SourceTransactionPendingEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.source.transaction.pending", callback)
}

// OnV1SourceTransactionSucceeded registers a callback to handle notifications about the "v1.source.transaction.succeeded" event.
func (h *eventNotificationHandlerBase) OnV1SourceTransactionSucceeded(callback func(ctx context.Context, notif *V1SourceTransactionSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.source.transaction.succeeded", callback)
}

// OnV1SubscriptionScheduleAborted registers a callback to handle notifications about the "v1.subscription_schedule.aborted" event.
func (h *eventNotificationHandlerBase) OnV1SubscriptionScheduleAborted(callback func(ctx context.Context, notif *V1SubscriptionScheduleAbortedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.subscription_schedule.aborted", callback)
}

// OnV1SubscriptionScheduleCanceled registers a callback to handle notifications about the "v1.subscription_schedule.canceled" event.
func (h *eventNotificationHandlerBase) OnV1SubscriptionScheduleCanceled(callback func(ctx context.Context, notif *V1SubscriptionScheduleCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.subscription_schedule.canceled", callback)
}

// OnV1SubscriptionScheduleCompleted registers a callback to handle notifications about the "v1.subscription_schedule.completed" event.
func (h *eventNotificationHandlerBase) OnV1SubscriptionScheduleCompleted(callback func(ctx context.Context, notif *V1SubscriptionScheduleCompletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.subscription_schedule.completed", callback)
}

// OnV1SubscriptionScheduleCreated registers a callback to handle notifications about the "v1.subscription_schedule.created" event.
func (h *eventNotificationHandlerBase) OnV1SubscriptionScheduleCreated(callback func(ctx context.Context, notif *V1SubscriptionScheduleCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.subscription_schedule.created", callback)
}

// OnV1SubscriptionScheduleExpiring registers a callback to handle notifications about the "v1.subscription_schedule.expiring" event.
func (h *eventNotificationHandlerBase) OnV1SubscriptionScheduleExpiring(callback func(ctx context.Context, notif *V1SubscriptionScheduleExpiringEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.subscription_schedule.expiring", callback)
}

// OnV1SubscriptionSchedulePhaseAdded registers a callback to handle notifications about the "v1.subscription_schedule.phase_added" event.
func (h *eventNotificationHandlerBase) OnV1SubscriptionSchedulePhaseAdded(callback func(ctx context.Context, notif *V1SubscriptionSchedulePhaseAddedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.subscription_schedule.phase_added", callback)
}

// OnV1SubscriptionSchedulePhaseDefaultTaxRatesChanged registers a callback to handle notifications about the "v1.subscription_schedule.phase_default_tax_rates_changed" event.
func (h *eventNotificationHandlerBase) OnV1SubscriptionSchedulePhaseDefaultTaxRatesChanged(callback func(ctx context.Context, notif *V1SubscriptionSchedulePhaseDefaultTaxRatesChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.subscription_schedule.phase_default_tax_rates_changed", callback)
}

// OnV1SubscriptionSchedulePhaseEndDateChanged registers a callback to handle notifications about the "v1.subscription_schedule.phase_end_date_changed" event.
func (h *eventNotificationHandlerBase) OnV1SubscriptionSchedulePhaseEndDateChanged(callback func(ctx context.Context, notif *V1SubscriptionSchedulePhaseEndDateChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.subscription_schedule.phase_end_date_changed", callback)
}

// OnV1SubscriptionSchedulePhaseRemoved registers a callback to handle notifications about the "v1.subscription_schedule.phase_removed" event.
func (h *eventNotificationHandlerBase) OnV1SubscriptionSchedulePhaseRemoved(callback func(ctx context.Context, notif *V1SubscriptionSchedulePhaseRemovedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.subscription_schedule.phase_removed", callback)
}

// OnV1SubscriptionSchedulePhaseStarted registers a callback to handle notifications about the "v1.subscription_schedule.phase_started" event.
func (h *eventNotificationHandlerBase) OnV1SubscriptionSchedulePhaseStarted(callback func(ctx context.Context, notif *V1SubscriptionSchedulePhaseStartedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.subscription_schedule.phase_started", callback)
}

// OnV1SubscriptionSchedulePhaseTrialEndChanged registers a callback to handle notifications about the "v1.subscription_schedule.phase_trial_end_changed" event.
func (h *eventNotificationHandlerBase) OnV1SubscriptionSchedulePhaseTrialEndChanged(callback func(ctx context.Context, notif *V1SubscriptionSchedulePhaseTrialEndChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.subscription_schedule.phase_trial_end_changed", callback)
}

// OnV1SubscriptionScheduleReleased registers a callback to handle notifications about the "v1.subscription_schedule.released" event.
func (h *eventNotificationHandlerBase) OnV1SubscriptionScheduleReleased(callback func(ctx context.Context, notif *V1SubscriptionScheduleReleasedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.subscription_schedule.released", callback)
}

// OnV1SubscriptionScheduleUpdated registers a callback to handle notifications about the "v1.subscription_schedule.updated" event.
func (h *eventNotificationHandlerBase) OnV1SubscriptionScheduleUpdated(callback func(ctx context.Context, notif *V1SubscriptionScheduleUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.subscription_schedule.updated", callback)
}

// OnV1TaxSettingsActive registers a callback to handle notifications about the "v1.tax.settings.active" event.
func (h *eventNotificationHandlerBase) OnV1TaxSettingsActive(callback func(ctx context.Context, notif *V1TaxSettingsActiveEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.tax.settings.active", callback)
}

// OnV1TaxSettingsPending registers a callback to handle notifications about the "v1.tax.settings.pending" event.
func (h *eventNotificationHandlerBase) OnV1TaxSettingsPending(callback func(ctx context.Context, notif *V1TaxSettingsPendingEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.tax.settings.pending", callback)
}

// OnV1TaxSettingsUpdated registers a callback to handle notifications about the "v1.tax.settings.updated" event.
func (h *eventNotificationHandlerBase) OnV1TaxSettingsUpdated(callback func(ctx context.Context, notif *V1TaxSettingsUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.tax.settings.updated", callback)
}

// OnV1TaxRateActivated registers a callback to handle notifications about the "v1.tax_rate.activated" event.
func (h *eventNotificationHandlerBase) OnV1TaxRateActivated(callback func(ctx context.Context, notif *V1TaxRateActivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.tax_rate.activated", callback)
}

// OnV1TaxRateCreated registers a callback to handle notifications about the "v1.tax_rate.created" event.
func (h *eventNotificationHandlerBase) OnV1TaxRateCreated(callback func(ctx context.Context, notif *V1TaxRateCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.tax_rate.created", callback)
}

// OnV1TaxRateDeactivated registers a callback to handle notifications about the "v1.tax_rate.deactivated" event.
func (h *eventNotificationHandlerBase) OnV1TaxRateDeactivated(callback func(ctx context.Context, notif *V1TaxRateDeactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.tax_rate.deactivated", callback)
}

// OnV1TaxRateUpdated registers a callback to handle notifications about the "v1.tax_rate.updated" event.
func (h *eventNotificationHandlerBase) OnV1TaxRateUpdated(callback func(ctx context.Context, notif *V1TaxRateUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.tax_rate.updated", callback)
}

// OnV1TerminalReaderActionFailed registers a callback to handle notifications about the "v1.terminal.reader.action_failed" event.
func (h *eventNotificationHandlerBase) OnV1TerminalReaderActionFailed(callback func(ctx context.Context, notif *V1TerminalReaderActionFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.terminal.reader.action_failed", callback)
}

// OnV1TerminalReaderActionSucceeded registers a callback to handle notifications about the "v1.terminal.reader.action_succeeded" event.
func (h *eventNotificationHandlerBase) OnV1TerminalReaderActionSucceeded(callback func(ctx context.Context, notif *V1TerminalReaderActionSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.terminal.reader.action_succeeded", callback)
}

// OnV1TerminalReaderActionUpdated registers a callback to handle notifications about the "v1.terminal.reader.action_updated" event.
func (h *eventNotificationHandlerBase) OnV1TerminalReaderActionUpdated(callback func(ctx context.Context, notif *V1TerminalReaderActionUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.terminal.reader.action_updated", callback)
}

// OnV1TestHelpersTestClockAdvancing registers a callback to handle notifications about the "v1.test_helpers.test_clock.advancing" event.
func (h *eventNotificationHandlerBase) OnV1TestHelpersTestClockAdvancing(callback func(ctx context.Context, notif *V1TestHelpersTestClockAdvancingEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.test_helpers.test_clock.advancing", callback)
}

// OnV1TestHelpersTestClockCreated registers a callback to handle notifications about the "v1.test_helpers.test_clock.created" event.
func (h *eventNotificationHandlerBase) OnV1TestHelpersTestClockCreated(callback func(ctx context.Context, notif *V1TestHelpersTestClockCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.test_helpers.test_clock.created", callback)
}

// OnV1TestHelpersTestClockDeleted registers a callback to handle notifications about the "v1.test_helpers.test_clock.deleted" event.
func (h *eventNotificationHandlerBase) OnV1TestHelpersTestClockDeleted(callback func(ctx context.Context, notif *V1TestHelpersTestClockDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.test_helpers.test_clock.deleted", callback)
}

// OnV1TestHelpersTestClockInternalFailure registers a callback to handle notifications about the "v1.test_helpers.test_clock.internal_failure" event.
func (h *eventNotificationHandlerBase) OnV1TestHelpersTestClockInternalFailure(callback func(ctx context.Context, notif *V1TestHelpersTestClockInternalFailureEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.test_helpers.test_clock.internal_failure", callback)
}

// OnV1TestHelpersTestClockReady registers a callback to handle notifications about the "v1.test_helpers.test_clock.ready" event.
func (h *eventNotificationHandlerBase) OnV1TestHelpersTestClockReady(callback func(ctx context.Context, notif *V1TestHelpersTestClockReadyEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.test_helpers.test_clock.ready", callback)
}

// OnV1TopupCanceled registers a callback to handle notifications about the "v1.topup.canceled" event.
func (h *eventNotificationHandlerBase) OnV1TopupCanceled(callback func(ctx context.Context, notif *V1TopupCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.topup.canceled", callback)
}

// OnV1TopupCreated registers a callback to handle notifications about the "v1.topup.created" event.
func (h *eventNotificationHandlerBase) OnV1TopupCreated(callback func(ctx context.Context, notif *V1TopupCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.topup.created", callback)
}

// OnV1TopupFailed registers a callback to handle notifications about the "v1.topup.failed" event.
func (h *eventNotificationHandlerBase) OnV1TopupFailed(callback func(ctx context.Context, notif *V1TopupFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.topup.failed", callback)
}

// OnV1TopupReversed registers a callback to handle notifications about the "v1.topup.reversed" event.
func (h *eventNotificationHandlerBase) OnV1TopupReversed(callback func(ctx context.Context, notif *V1TopupReversedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.topup.reversed", callback)
}

// OnV1TopupSucceeded registers a callback to handle notifications about the "v1.topup.succeeded" event.
func (h *eventNotificationHandlerBase) OnV1TopupSucceeded(callback func(ctx context.Context, notif *V1TopupSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.topup.succeeded", callback)
}

// OnV1TransferCreated registers a callback to handle notifications about the "v1.transfer.created" event.
func (h *eventNotificationHandlerBase) OnV1TransferCreated(callback func(ctx context.Context, notif *V1TransferCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.transfer.created", callback)
}

// OnV1TransferReversed registers a callback to handle notifications about the "v1.transfer.reversed" event.
func (h *eventNotificationHandlerBase) OnV1TransferReversed(callback func(ctx context.Context, notif *V1TransferReversedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.transfer.reversed", callback)
}

// OnV1TransferUpdated registers a callback to handle notifications about the "v1.transfer.updated" event.
func (h *eventNotificationHandlerBase) OnV1TransferUpdated(callback func(ctx context.Context, notif *V1TransferUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.transfer.updated", callback)
}

// OnV1TreasuryReceivedDebitFailed registers a callback to handle notifications about the "v1.treasury.received_debit.failed" event.
func (h *eventNotificationHandlerBase) OnV1TreasuryReceivedDebitFailed(callback func(ctx context.Context, notif *V1TreasuryReceivedDebitFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v1.treasury.received_debit.failed", callback)
}

// OnV1TreasuryReceivedDebitSucceeded registers a callback to handle notifications about the "v1.treasury.received_debit.succeeded" event.
func (h *eventNotificationHandlerBase) OnV1TreasuryReceivedDebitSucceeded(callback func(ctx context.Context, notif *V1TreasuryReceivedDebitSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v1.treasury.received_debit.succeeded", callback)
}

// OnV2BillingContractActivated registers a callback to handle notifications about the "v2.billing.contract.activated" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractActivated(callback func(ctx context.Context, notif *V2BillingContractActivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.contract.activated", callback)
}

// OnV2BillingContractCanceled registers a callback to handle notifications about the "v2.billing.contract.canceled" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractCanceled(callback func(ctx context.Context, notif *V2BillingContractCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.contract.canceled", callback)
}

// OnV2BillingContractCollectionBlocked registers a callback to handle notifications about the "v2.billing.contract.collection_blocked" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractCollectionBlocked(callback func(ctx context.Context, notif *V2BillingContractCollectionBlockedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.contract.collection_blocked", callback)
}

// OnV2BillingContractCollectionCurrent registers a callback to handle notifications about the "v2.billing.contract.collection_current" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractCollectionCurrent(callback func(ctx context.Context, notif *V2BillingContractCollectionCurrentEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.contract.collection_current", callback)
}

// OnV2BillingContractCollectionPastDue registers a callback to handle notifications about the "v2.billing.contract.collection_past_due" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractCollectionPastDue(callback func(ctx context.Context, notif *V2BillingContractCollectionPastDueEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.contract.collection_past_due", callback)
}

// OnV2BillingContractCollectionUnpaid registers a callback to handle notifications about the "v2.billing.contract.collection_unpaid" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractCollectionUnpaid(callback func(ctx context.Context, notif *V2BillingContractCollectionUnpaidEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.contract.collection_unpaid", callback)
}

// OnV2BillingContractCreated registers a callback to handle notifications about the "v2.billing.contract.created" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractCreated(callback func(ctx context.Context, notif *V2BillingContractCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.contract.created", callback)
}

// OnV2BillingContractEnded registers a callback to handle notifications about the "v2.billing.contract.ended" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractEnded(callback func(ctx context.Context, notif *V2BillingContractEndedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.contract.ended", callback)
}

// OnV2BillingContractUpdated registers a callback to handle notifications about the "v2.billing.contract.updated" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractUpdated(callback func(ctx context.Context, notif *V2BillingContractUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.contract.updated", callback)
}

// OnV2BillingContractTermCreated registers a callback to handle notifications about the "v2.billing.contract_term.created" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractTermCreated(callback func(ctx context.Context, notif *V2BillingContractTermCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.contract_term.created", callback)
}

// OnV2BillingContractTermDeleted registers a callback to handle notifications about the "v2.billing.contract_term.deleted" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractTermDeleted(callback func(ctx context.Context, notif *V2BillingContractTermDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.contract_term.deleted", callback)
}

// OnV2BillingContractTermPricingOverrideEnded registers a callback to handle notifications about the "v2.billing.contract_term.pricing_override_ended" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractTermPricingOverrideEnded(callback func(ctx context.Context, notif *V2BillingContractTermPricingOverrideEndedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.contract_term.pricing_override_ended", callback)
}

// OnV2BillingContractTermPricingOverrideStarted registers a callback to handle notifications about the "v2.billing.contract_term.pricing_override_started" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractTermPricingOverrideStarted(callback func(ctx context.Context, notif *V2BillingContractTermPricingOverrideStartedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.contract_term.pricing_override_started", callback)
}

// OnV2BillingContractTermRecurringPriceEnded registers a callback to handle notifications about the "v2.billing.contract_term.recurring_price_ended" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractTermRecurringPriceEnded(callback func(ctx context.Context, notif *V2BillingContractTermRecurringPriceEndedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.contract_term.recurring_price_ended", callback)
}

// OnV2BillingContractTermRecurringPriceStarted registers a callback to handle notifications about the "v2.billing.contract_term.recurring_price_started" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractTermRecurringPriceStarted(callback func(ctx context.Context, notif *V2BillingContractTermRecurringPriceStartedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.contract_term.recurring_price_started", callback)
}

// OnV2BillingContractTermScheduledFeeServicePeriodEnded registers a callback to handle notifications about the "v2.billing.contract_term.scheduled_fee_service_period_ended" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractTermScheduledFeeServicePeriodEnded(callback func(ctx context.Context, notif *V2BillingContractTermScheduledFeeServicePeriodEndedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.contract_term.scheduled_fee_service_period_ended", callback)
}

// OnV2BillingContractTermScheduledFeeServicePeriodStarted registers a callback to handle notifications about the "v2.billing.contract_term.scheduled_fee_service_period_started" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractTermScheduledFeeServicePeriodStarted(callback func(ctx context.Context, notif *V2BillingContractTermScheduledFeeServicePeriodStartedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.contract_term.scheduled_fee_service_period_started", callback)
}

// OnV2BillingContractTermUpdated registers a callback to handle notifications about the "v2.billing.contract_term.updated" event.
func (h *eventNotificationHandlerBase) OnV2BillingContractTermUpdated(callback func(ctx context.Context, notif *V2BillingContractTermUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.contract_term.updated", callback)
}

// OnV2BillingLicenseFeeCreated registers a callback to handle notifications about the "v2.billing.license_fee.created" event.
func (h *eventNotificationHandlerBase) OnV2BillingLicenseFeeCreated(callback func(ctx context.Context, notif *V2BillingLicenseFeeCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.license_fee.created", callback)
}

// OnV2BillingLicenseFeeUpdated registers a callback to handle notifications about the "v2.billing.license_fee.updated" event.
func (h *eventNotificationHandlerBase) OnV2BillingLicenseFeeUpdated(callback func(ctx context.Context, notif *V2BillingLicenseFeeUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.license_fee.updated", callback)
}

// OnV2BillingLicenseFeeVersionCreated registers a callback to handle notifications about the "v2.billing.license_fee_version.created" event.
func (h *eventNotificationHandlerBase) OnV2BillingLicenseFeeVersionCreated(callback func(ctx context.Context, notif *V2BillingLicenseFeeVersionCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.license_fee_version.created", callback)
}

// OnV2BillingLicensedItemCreated registers a callback to handle notifications about the "v2.billing.licensed_item.created" event.
func (h *eventNotificationHandlerBase) OnV2BillingLicensedItemCreated(callback func(ctx context.Context, notif *V2BillingLicensedItemCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.licensed_item.created", callback)
}

// OnV2BillingLicensedItemUpdated registers a callback to handle notifications about the "v2.billing.licensed_item.updated" event.
func (h *eventNotificationHandlerBase) OnV2BillingLicensedItemUpdated(callback func(ctx context.Context, notif *V2BillingLicensedItemUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.licensed_item.updated", callback)
}

// OnV2BillingMeteredItemCreated registers a callback to handle notifications about the "v2.billing.metered_item.created" event.
func (h *eventNotificationHandlerBase) OnV2BillingMeteredItemCreated(callback func(ctx context.Context, notif *V2BillingMeteredItemCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.metered_item.created", callback)
}

// OnV2BillingMeteredItemUpdated registers a callback to handle notifications about the "v2.billing.metered_item.updated" event.
func (h *eventNotificationHandlerBase) OnV2BillingMeteredItemUpdated(callback func(ctx context.Context, notif *V2BillingMeteredItemUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.metered_item.updated", callback)
}

// OnV2BillingPricingPlanCreated registers a callback to handle notifications about the "v2.billing.pricing_plan.created" event.
func (h *eventNotificationHandlerBase) OnV2BillingPricingPlanCreated(callback func(ctx context.Context, notif *V2BillingPricingPlanCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.pricing_plan.created", callback)
}

// OnV2BillingPricingPlanUpdated registers a callback to handle notifications about the "v2.billing.pricing_plan.updated" event.
func (h *eventNotificationHandlerBase) OnV2BillingPricingPlanUpdated(callback func(ctx context.Context, notif *V2BillingPricingPlanUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.pricing_plan.updated", callback)
}

// OnV2BillingPricingPlanComponentCreated registers a callback to handle notifications about the "v2.billing.pricing_plan_component.created" event.
func (h *eventNotificationHandlerBase) OnV2BillingPricingPlanComponentCreated(callback func(ctx context.Context, notif *V2BillingPricingPlanComponentCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.pricing_plan_component.created", callback)
}

// OnV2BillingPricingPlanComponentUpdated registers a callback to handle notifications about the "v2.billing.pricing_plan_component.updated" event.
func (h *eventNotificationHandlerBase) OnV2BillingPricingPlanComponentUpdated(callback func(ctx context.Context, notif *V2BillingPricingPlanComponentUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.pricing_plan_component.updated", callback)
}

// OnV2BillingPricingPlanSubscriptionCollectionAwaitingCustomerAction registers a callback to handle notifications about the "v2.billing.pricing_plan_subscription.collection_awaiting_customer_action" event.
func (h *eventNotificationHandlerBase) OnV2BillingPricingPlanSubscriptionCollectionAwaitingCustomerAction(callback func(ctx context.Context, notif *V2BillingPricingPlanSubscriptionCollectionAwaitingCustomerActionEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.pricing_plan_subscription.collection_awaiting_customer_action", callback)
}

// OnV2BillingPricingPlanSubscriptionCollectionCurrent registers a callback to handle notifications about the "v2.billing.pricing_plan_subscription.collection_current" event.
func (h *eventNotificationHandlerBase) OnV2BillingPricingPlanSubscriptionCollectionCurrent(callback func(ctx context.Context, notif *V2BillingPricingPlanSubscriptionCollectionCurrentEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.pricing_plan_subscription.collection_current", callback)
}

// OnV2BillingPricingPlanSubscriptionCollectionPastDue registers a callback to handle notifications about the "v2.billing.pricing_plan_subscription.collection_past_due" event.
func (h *eventNotificationHandlerBase) OnV2BillingPricingPlanSubscriptionCollectionPastDue(callback func(ctx context.Context, notif *V2BillingPricingPlanSubscriptionCollectionPastDueEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.pricing_plan_subscription.collection_past_due", callback)
}

// OnV2BillingPricingPlanSubscriptionCollectionPaused registers a callback to handle notifications about the "v2.billing.pricing_plan_subscription.collection_paused" event.
func (h *eventNotificationHandlerBase) OnV2BillingPricingPlanSubscriptionCollectionPaused(callback func(ctx context.Context, notif *V2BillingPricingPlanSubscriptionCollectionPausedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.pricing_plan_subscription.collection_paused", callback)
}

// OnV2BillingPricingPlanSubscriptionCollectionUnpaid registers a callback to handle notifications about the "v2.billing.pricing_plan_subscription.collection_unpaid" event.
func (h *eventNotificationHandlerBase) OnV2BillingPricingPlanSubscriptionCollectionUnpaid(callback func(ctx context.Context, notif *V2BillingPricingPlanSubscriptionCollectionUnpaidEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.pricing_plan_subscription.collection_unpaid", callback)
}

// OnV2BillingPricingPlanSubscriptionServicingActivated registers a callback to handle notifications about the "v2.billing.pricing_plan_subscription.servicing_activated" event.
func (h *eventNotificationHandlerBase) OnV2BillingPricingPlanSubscriptionServicingActivated(callback func(ctx context.Context, notif *V2BillingPricingPlanSubscriptionServicingActivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.pricing_plan_subscription.servicing_activated", callback)
}

// OnV2BillingPricingPlanSubscriptionServicingCanceled registers a callback to handle notifications about the "v2.billing.pricing_plan_subscription.servicing_canceled" event.
func (h *eventNotificationHandlerBase) OnV2BillingPricingPlanSubscriptionServicingCanceled(callback func(ctx context.Context, notif *V2BillingPricingPlanSubscriptionServicingCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.pricing_plan_subscription.servicing_canceled", callback)
}

// OnV2BillingPricingPlanSubscriptionServicingPaused registers a callback to handle notifications about the "v2.billing.pricing_plan_subscription.servicing_paused" event.
func (h *eventNotificationHandlerBase) OnV2BillingPricingPlanSubscriptionServicingPaused(callback func(ctx context.Context, notif *V2BillingPricingPlanSubscriptionServicingPausedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.pricing_plan_subscription.servicing_paused", callback)
}

// OnV2BillingPricingPlanVersionCreated registers a callback to handle notifications about the "v2.billing.pricing_plan_version.created" event.
func (h *eventNotificationHandlerBase) OnV2BillingPricingPlanVersionCreated(callback func(ctx context.Context, notif *V2BillingPricingPlanVersionCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.pricing_plan_version.created", callback)
}

// OnV2BillingRateCardCreated registers a callback to handle notifications about the "v2.billing.rate_card.created" event.
func (h *eventNotificationHandlerBase) OnV2BillingRateCardCreated(callback func(ctx context.Context, notif *V2BillingRateCardCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.rate_card.created", callback)
}

// OnV2BillingRateCardUpdated registers a callback to handle notifications about the "v2.billing.rate_card.updated" event.
func (h *eventNotificationHandlerBase) OnV2BillingRateCardUpdated(callback func(ctx context.Context, notif *V2BillingRateCardUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.rate_card.updated", callback)
}

// OnV2BillingRateCardCustomPricingUnitOverageRateCreated registers a callback to handle notifications about the "v2.billing.rate_card_custom_pricing_unit_overage_rate.created" event.
func (h *eventNotificationHandlerBase) OnV2BillingRateCardCustomPricingUnitOverageRateCreated(callback func(ctx context.Context, notif *V2BillingRateCardCustomPricingUnitOverageRateCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.rate_card_custom_pricing_unit_overage_rate.created", callback)
}

// OnV2BillingRateCardRateCreated registers a callback to handle notifications about the "v2.billing.rate_card_rate.created" event.
func (h *eventNotificationHandlerBase) OnV2BillingRateCardRateCreated(callback func(ctx context.Context, notif *V2BillingRateCardRateCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.billing.rate_card_rate.created", callback)
}

// OnV2BillingRateCardSubscriptionActivated registers a callback to handle notifications about the "v2.billing.rate_card_subscription.activated" event.
func (h *eventNotificationHandlerBase) OnV2BillingRateCardSubscriptionActivated(callback func(ctx context.Context, notif *V2BillingRateCardSubscriptionActivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.rate_card_subscription.activated", callback)
}

// OnV2BillingRateCardSubscriptionCanceled registers a callback to handle notifications about the "v2.billing.rate_card_subscription.canceled" event.
func (h *eventNotificationHandlerBase) OnV2BillingRateCardSubscriptionCanceled(callback func(ctx context.Context, notif *V2BillingRateCardSubscriptionCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.rate_card_subscription.canceled", callback)
}

// OnV2BillingRateCardSubscriptionCollectionAwaitingCustomerAction registers a callback to handle notifications about the "v2.billing.rate_card_subscription.collection_awaiting_customer_action" event.
func (h *eventNotificationHandlerBase) OnV2BillingRateCardSubscriptionCollectionAwaitingCustomerAction(callback func(ctx context.Context, notif *V2BillingRateCardSubscriptionCollectionAwaitingCustomerActionEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.rate_card_subscription.collection_awaiting_customer_action", callback)
}

// OnV2BillingRateCardSubscriptionCollectionCurrent registers a callback to handle notifications about the "v2.billing.rate_card_subscription.collection_current" event.
func (h *eventNotificationHandlerBase) OnV2BillingRateCardSubscriptionCollectionCurrent(callback func(ctx context.Context, notif *V2BillingRateCardSubscriptionCollectionCurrentEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.rate_card_subscription.collection_current", callback)
}

// OnV2BillingRateCardSubscriptionCollectionPastDue registers a callback to handle notifications about the "v2.billing.rate_card_subscription.collection_past_due" event.
func (h *eventNotificationHandlerBase) OnV2BillingRateCardSubscriptionCollectionPastDue(callback func(ctx context.Context, notif *V2BillingRateCardSubscriptionCollectionPastDueEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.rate_card_subscription.collection_past_due", callback)
}

// OnV2BillingRateCardSubscriptionCollectionPaused registers a callback to handle notifications about the "v2.billing.rate_card_subscription.collection_paused" event.
func (h *eventNotificationHandlerBase) OnV2BillingRateCardSubscriptionCollectionPaused(callback func(ctx context.Context, notif *V2BillingRateCardSubscriptionCollectionPausedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.rate_card_subscription.collection_paused", callback)
}

// OnV2BillingRateCardSubscriptionCollectionUnpaid registers a callback to handle notifications about the "v2.billing.rate_card_subscription.collection_unpaid" event.
func (h *eventNotificationHandlerBase) OnV2BillingRateCardSubscriptionCollectionUnpaid(callback func(ctx context.Context, notif *V2BillingRateCardSubscriptionCollectionUnpaidEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.rate_card_subscription.collection_unpaid", callback)
}

// OnV2BillingRateCardSubscriptionServicingActivated registers a callback to handle notifications about the "v2.billing.rate_card_subscription.servicing_activated" event.
func (h *eventNotificationHandlerBase) OnV2BillingRateCardSubscriptionServicingActivated(callback func(ctx context.Context, notif *V2BillingRateCardSubscriptionServicingActivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.rate_card_subscription.servicing_activated", callback)
}

// OnV2BillingRateCardSubscriptionServicingCanceled registers a callback to handle notifications about the "v2.billing.rate_card_subscription.servicing_canceled" event.
func (h *eventNotificationHandlerBase) OnV2BillingRateCardSubscriptionServicingCanceled(callback func(ctx context.Context, notif *V2BillingRateCardSubscriptionServicingCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.rate_card_subscription.servicing_canceled", callback)
}

// OnV2BillingRateCardSubscriptionServicingPaused registers a callback to handle notifications about the "v2.billing.rate_card_subscription.servicing_paused" event.
func (h *eventNotificationHandlerBase) OnV2BillingRateCardSubscriptionServicingPaused(callback func(ctx context.Context, notif *V2BillingRateCardSubscriptionServicingPausedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.rate_card_subscription.servicing_paused", callback)
}

// OnV2BillingRateCardVersionCreated registers a callback to handle notifications about the "v2.billing.rate_card_version.created" event.
func (h *eventNotificationHandlerBase) OnV2BillingRateCardVersionCreated(callback func(ctx context.Context, notif *V2BillingRateCardVersionCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.billing.rate_card_version.created", callback)
}

// OnV2CommerceProductCatalogImportsFailed registers a callback to handle notifications about the "v2.commerce.product_catalog.imports.failed" event.
func (h *eventNotificationHandlerBase) OnV2CommerceProductCatalogImportsFailed(callback func(ctx context.Context, notif *V2CommerceProductCatalogImportsFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.commerce.product_catalog.imports.failed", callback)
}

// OnV2CommerceProductCatalogImportsProcessing registers a callback to handle notifications about the "v2.commerce.product_catalog.imports.processing" event.
func (h *eventNotificationHandlerBase) OnV2CommerceProductCatalogImportsProcessing(callback func(ctx context.Context, notif *V2CommerceProductCatalogImportsProcessingEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.commerce.product_catalog.imports.processing", callback)
}

// OnV2CommerceProductCatalogImportsSucceeded registers a callback to handle notifications about the "v2.commerce.product_catalog.imports.succeeded" event.
func (h *eventNotificationHandlerBase) OnV2CommerceProductCatalogImportsSucceeded(callback func(ctx context.Context, notif *V2CommerceProductCatalogImportsSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.commerce.product_catalog.imports.succeeded", callback)
}

// OnV2CommerceProductCatalogImportsSucceededWithErrors registers a callback to handle notifications about the "v2.commerce.product_catalog.imports.succeeded_with_errors" event.
func (h *eventNotificationHandlerBase) OnV2CommerceProductCatalogImportsSucceededWithErrors(callback func(ctx context.Context, notif *V2CommerceProductCatalogImportsSucceededWithErrorsEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.commerce.product_catalog.imports.succeeded_with_errors", callback)
}

// OnV2CoreAccountClosed registers a callback to handle notifications about the "v2.core.account.closed" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountClosed(callback func(ctx context.Context, notif *V2CoreAccountClosedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account.closed", callback)
}

// OnV2CoreAccountConnected registers a callback to handle notifications about the "v2.core.account.connected" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountConnected(callback func(ctx context.Context, notif *V2CoreAccountConnectedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account.connected", callback)
}

// OnV2CoreAccountCreated registers a callback to handle notifications about the "v2.core.account.created" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountCreated(callback func(ctx context.Context, notif *V2CoreAccountCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account.created", callback)
}

// OnV2CoreAccountDisconnected registers a callback to handle notifications about the "v2.core.account.disconnected" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountDisconnected(callback func(ctx context.Context, notif *V2CoreAccountDisconnectedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account.disconnected", callback)
}

// OnV2CoreAccountUpdated registers a callback to handle notifications about the "v2.core.account.updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountUpdated(callback func(ctx context.Context, notif *V2CoreAccountUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account.updated", callback)
}

// OnV2CoreAccountIncludingConfigurationCardCreatorCapabilityStatusUpdated registers a callback to handle notifications about the "v2.core.account[configuration.card_creator].capability_status_updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountIncludingConfigurationCardCreatorCapabilityStatusUpdated(callback func(ctx context.Context, notif *V2CoreAccountIncludingConfigurationCardCreatorCapabilityStatusUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.account[configuration.card_creator].capability_status_updated", callback)
}

// OnV2CoreAccountIncludingConfigurationCardCreatorUpdated registers a callback to handle notifications about the "v2.core.account[configuration.card_creator].updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountIncludingConfigurationCardCreatorUpdated(callback func(ctx context.Context, notif *V2CoreAccountIncludingConfigurationCardCreatorUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.account[configuration.card_creator].updated", callback)
}

// OnV2CoreAccountIncludingConfigurationCustomerCapabilityStatusUpdated registers a callback to handle notifications about the "v2.core.account[configuration.customer].capability_status_updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountIncludingConfigurationCustomerCapabilityStatusUpdated(callback func(ctx context.Context, notif *V2CoreAccountIncludingConfigurationCustomerCapabilityStatusUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.account[configuration.customer].capability_status_updated", callback)
}

// OnV2CoreAccountIncludingConfigurationCustomerUpdated registers a callback to handle notifications about the "v2.core.account[configuration.customer].updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountIncludingConfigurationCustomerUpdated(callback func(ctx context.Context, notif *V2CoreAccountIncludingConfigurationCustomerUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.account[configuration.customer].updated", callback)
}

// OnV2CoreAccountIncludingConfigurationMerchantCapabilityStatusUpdated registers a callback to handle notifications about the "v2.core.account[configuration.merchant].capability_status_updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountIncludingConfigurationMerchantCapabilityStatusUpdated(callback func(ctx context.Context, notif *V2CoreAccountIncludingConfigurationMerchantCapabilityStatusUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.account[configuration.merchant].capability_status_updated", callback)
}

// OnV2CoreAccountIncludingConfigurationMerchantUpdated registers a callback to handle notifications about the "v2.core.account[configuration.merchant].updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountIncludingConfigurationMerchantUpdated(callback func(ctx context.Context, notif *V2CoreAccountIncludingConfigurationMerchantUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.account[configuration.merchant].updated", callback)
}

// OnV2CoreAccountIncludingConfigurationMoneyManagerCapabilityStatusUpdated registers a callback to handle notifications about the "v2.core.account[configuration.money_manager].capability_status_updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountIncludingConfigurationMoneyManagerCapabilityStatusUpdated(callback func(ctx context.Context, notif *V2CoreAccountIncludingConfigurationMoneyManagerCapabilityStatusUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.account[configuration.money_manager].capability_status_updated", callback)
}

// OnV2CoreAccountIncludingConfigurationMoneyManagerUpdated registers a callback to handle notifications about the "v2.core.account[configuration.money_manager].updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountIncludingConfigurationMoneyManagerUpdated(callback func(ctx context.Context, notif *V2CoreAccountIncludingConfigurationMoneyManagerUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.account[configuration.money_manager].updated", callback)
}

// OnV2CoreAccountIncludingConfigurationRecipientCapabilityStatusUpdated registers a callback to handle notifications about the "v2.core.account[configuration.recipient].capability_status_updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountIncludingConfigurationRecipientCapabilityStatusUpdated(callback func(ctx context.Context, notif *V2CoreAccountIncludingConfigurationRecipientCapabilityStatusUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.account[configuration.recipient].capability_status_updated", callback)
}

// OnV2CoreAccountIncludingConfigurationRecipientUpdated registers a callback to handle notifications about the "v2.core.account[configuration.recipient].updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountIncludingConfigurationRecipientUpdated(callback func(ctx context.Context, notif *V2CoreAccountIncludingConfigurationRecipientUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.account[configuration.recipient].updated", callback)
}

// OnV2CoreAccountIncludingDefaultsUpdated registers a callback to handle notifications about the "v2.core.account[defaults].updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountIncludingDefaultsUpdated(callback func(ctx context.Context, notif *V2CoreAccountIncludingDefaultsUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account[defaults].updated", callback)
}

// OnV2CoreAccountIncludingFutureRequirementsUpdated registers a callback to handle notifications about the "v2.core.account[future_requirements].updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountIncludingFutureRequirementsUpdated(callback func(ctx context.Context, notif *V2CoreAccountIncludingFutureRequirementsUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.account[future_requirements].updated", callback)
}

// OnV2CoreAccountIncludingIdentityUpdated registers a callback to handle notifications about the "v2.core.account[identity].updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountIncludingIdentityUpdated(callback func(ctx context.Context, notif *V2CoreAccountIncludingIdentityUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account[identity].updated", callback)
}

// OnV2CoreAccountIncludingRequirementsUpdated registers a callback to handle notifications about the "v2.core.account[requirements].updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountIncludingRequirementsUpdated(callback func(ctx context.Context, notif *V2CoreAccountIncludingRequirementsUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.account[requirements].updated", callback)
}

// OnV2CoreAccountLinkReturned registers a callback to handle notifications about the "v2.core.account_link.returned" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountLinkReturned(callback func(ctx context.Context, notif *V2CoreAccountLinkReturnedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account_link.returned", callback)
}

// OnV2CoreAccountMergeCreated registers a callback to handle notifications about the "v2.core.account_merge.created" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountMergeCreated(callback func(ctx context.Context, notif *V2CoreAccountMergeCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account_merge.created", callback)
}

// OnV2CoreAccountMergeFailed registers a callback to handle notifications about the "v2.core.account_merge.failed" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountMergeFailed(callback func(ctx context.Context, notif *V2CoreAccountMergeFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account_merge.failed", callback)
}

// OnV2CoreAccountMergePending registers a callback to handle notifications about the "v2.core.account_merge.pending" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountMergePending(callback func(ctx context.Context, notif *V2CoreAccountMergePendingEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account_merge.pending", callback)
}

// OnV2CoreAccountMergeReverted registers a callback to handle notifications about the "v2.core.account_merge.reverted" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountMergeReverted(callback func(ctx context.Context, notif *V2CoreAccountMergeRevertedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account_merge.reverted", callback)
}

// OnV2CoreAccountMergeSucceeded registers a callback to handle notifications about the "v2.core.account_merge.succeeded" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountMergeSucceeded(callback func(ctx context.Context, notif *V2CoreAccountMergeSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account_merge.succeeded", callback)
}

// OnV2CoreAccountMergeUpdated registers a callback to handle notifications about the "v2.core.account_merge.updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountMergeUpdated(callback func(ctx context.Context, notif *V2CoreAccountMergeUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account_merge.updated", callback)
}

// OnV2CoreAccountPersonCreated registers a callback to handle notifications about the "v2.core.account_person.created" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountPersonCreated(callback func(ctx context.Context, notif *V2CoreAccountPersonCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account_person.created", callback)
}

// OnV2CoreAccountPersonDeleted registers a callback to handle notifications about the "v2.core.account_person.deleted" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountPersonDeleted(callback func(ctx context.Context, notif *V2CoreAccountPersonDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account_person.deleted", callback)
}

// OnV2CoreAccountPersonUpdated registers a callback to handle notifications about the "v2.core.account_person.updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountPersonUpdated(callback func(ctx context.Context, notif *V2CoreAccountPersonUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.account_person.updated", callback)
}

// OnV2CoreAccountSignalsFraudulentWebsiteReady registers a callback to handle notifications about the "v2.core.account_signals.fraudulent_website_ready" event.
func (h *eventNotificationHandlerBase) OnV2CoreAccountSignalsFraudulentWebsiteReady(callback func(ctx context.Context, notif *V2CoreAccountSignalsFraudulentWebsiteReadyEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.account_signals.fraudulent_website_ready", callback)
}

// OnV2CoreApprovalRequestApproved registers a callback to handle notifications about the "v2.core.approval_request.approved" event.
func (h *eventNotificationHandlerBase) OnV2CoreApprovalRequestApproved(callback func(ctx context.Context, notif *V2CoreApprovalRequestApprovedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.approval_request.approved", callback)
}

// OnV2CoreApprovalRequestCanceled registers a callback to handle notifications about the "v2.core.approval_request.canceled" event.
func (h *eventNotificationHandlerBase) OnV2CoreApprovalRequestCanceled(callback func(ctx context.Context, notif *V2CoreApprovalRequestCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.approval_request.canceled", callback)
}

// OnV2CoreApprovalRequestCreated registers a callback to handle notifications about the "v2.core.approval_request.created" event.
func (h *eventNotificationHandlerBase) OnV2CoreApprovalRequestCreated(callback func(ctx context.Context, notif *V2CoreApprovalRequestCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.approval_request.created", callback)
}

// OnV2CoreApprovalRequestExpired registers a callback to handle notifications about the "v2.core.approval_request.expired" event.
func (h *eventNotificationHandlerBase) OnV2CoreApprovalRequestExpired(callback func(ctx context.Context, notif *V2CoreApprovalRequestExpiredEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.approval_request.expired", callback)
}

// OnV2CoreApprovalRequestFailed registers a callback to handle notifications about the "v2.core.approval_request.failed" event.
func (h *eventNotificationHandlerBase) OnV2CoreApprovalRequestFailed(callback func(ctx context.Context, notif *V2CoreApprovalRequestFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.approval_request.failed", callback)
}

// OnV2CoreApprovalRequestRejected registers a callback to handle notifications about the "v2.core.approval_request.rejected" event.
func (h *eventNotificationHandlerBase) OnV2CoreApprovalRequestRejected(callback func(ctx context.Context, notif *V2CoreApprovalRequestRejectedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.approval_request.rejected", callback)
}

// OnV2CoreApprovalRequestSucceeded registers a callback to handle notifications about the "v2.core.approval_request.succeeded" event.
func (h *eventNotificationHandlerBase) OnV2CoreApprovalRequestSucceeded(callback func(ctx context.Context, notif *V2CoreApprovalRequestSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.approval_request.succeeded", callback)
}

// OnV2CoreBatchJobBatchFailed registers a callback to handle notifications about the "v2.core.batch_job.batch_failed" event.
func (h *eventNotificationHandlerBase) OnV2CoreBatchJobBatchFailed(callback func(ctx context.Context, notif *V2CoreBatchJobBatchFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.batch_job.batch_failed", callback)
}

// OnV2CoreBatchJobCanceled registers a callback to handle notifications about the "v2.core.batch_job.canceled" event.
func (h *eventNotificationHandlerBase) OnV2CoreBatchJobCanceled(callback func(ctx context.Context, notif *V2CoreBatchJobCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.batch_job.canceled", callback)
}

// OnV2CoreBatchJobCompleted registers a callback to handle notifications about the "v2.core.batch_job.completed" event.
func (h *eventNotificationHandlerBase) OnV2CoreBatchJobCompleted(callback func(ctx context.Context, notif *V2CoreBatchJobCompletedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.batch_job.completed", callback)
}

// OnV2CoreBatchJobCreated registers a callback to handle notifications about the "v2.core.batch_job.created" event.
func (h *eventNotificationHandlerBase) OnV2CoreBatchJobCreated(callback func(ctx context.Context, notif *V2CoreBatchJobCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.batch_job.created", callback)
}

// OnV2CoreBatchJobReadyForUpload registers a callback to handle notifications about the "v2.core.batch_job.ready_for_upload" event.
func (h *eventNotificationHandlerBase) OnV2CoreBatchJobReadyForUpload(callback func(ctx context.Context, notif *V2CoreBatchJobReadyForUploadEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.batch_job.ready_for_upload", callback)
}

// OnV2CoreBatchJobTimeout registers a callback to handle notifications about the "v2.core.batch_job.timeout" event.
func (h *eventNotificationHandlerBase) OnV2CoreBatchJobTimeout(callback func(ctx context.Context, notif *V2CoreBatchJobTimeoutEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.batch_job.timeout", callback)
}

// OnV2CoreBatchJobUpdated registers a callback to handle notifications about the "v2.core.batch_job.updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreBatchJobUpdated(callback func(ctx context.Context, notif *V2CoreBatchJobUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.batch_job.updated", callback)
}

// OnV2CoreBatchJobUploadTimeout registers a callback to handle notifications about the "v2.core.batch_job.upload_timeout" event.
func (h *eventNotificationHandlerBase) OnV2CoreBatchJobUploadTimeout(callback func(ctx context.Context, notif *V2CoreBatchJobUploadTimeoutEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.batch_job.upload_timeout", callback)
}

// OnV2CoreBatchJobValidating registers a callback to handle notifications about the "v2.core.batch_job.validating" event.
func (h *eventNotificationHandlerBase) OnV2CoreBatchJobValidating(callback func(ctx context.Context, notif *V2CoreBatchJobValidatingEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.batch_job.validating", callback)
}

// OnV2CoreBatchJobValidationFailed registers a callback to handle notifications about the "v2.core.batch_job.validation_failed" event.
func (h *eventNotificationHandlerBase) OnV2CoreBatchJobValidationFailed(callback func(ctx context.Context, notif *V2CoreBatchJobValidationFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.batch_job.validation_failed", callback)
}

// OnV2CoreClaimableSandboxClaimed registers a callback to handle notifications about the "v2.core.claimable_sandbox.claimed" event.
func (h *eventNotificationHandlerBase) OnV2CoreClaimableSandboxClaimed(callback func(ctx context.Context, notif *V2CoreClaimableSandboxClaimedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.claimable_sandbox.claimed", callback)
}

// OnV2CoreClaimableSandboxCreated registers a callback to handle notifications about the "v2.core.claimable_sandbox.created" event.
func (h *eventNotificationHandlerBase) OnV2CoreClaimableSandboxCreated(callback func(ctx context.Context, notif *V2CoreClaimableSandboxCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.claimable_sandbox.created", callback)
}

// OnV2CoreClaimableSandboxExpired registers a callback to handle notifications about the "v2.core.claimable_sandbox.expired" event.
func (h *eventNotificationHandlerBase) OnV2CoreClaimableSandboxExpired(callback func(ctx context.Context, notif *V2CoreClaimableSandboxExpiredEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.claimable_sandbox.expired", callback)
}

// OnV2CoreClaimableSandboxExpiring registers a callback to handle notifications about the "v2.core.claimable_sandbox.expiring" event.
func (h *eventNotificationHandlerBase) OnV2CoreClaimableSandboxExpiring(callback func(ctx context.Context, notif *V2CoreClaimableSandboxExpiringEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.claimable_sandbox.expiring", callback)
}

// OnV2CoreClaimableSandboxUpdated registers a callback to handle notifications about the "v2.core.claimable_sandbox.updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreClaimableSandboxUpdated(callback func(ctx context.Context, notif *V2CoreClaimableSandboxUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.claimable_sandbox.updated", callback)
}

// OnV2CoreEventDestinationPing registers a callback to handle notifications about the "v2.core.event_destination.ping" event.
func (h *eventNotificationHandlerBase) OnV2CoreEventDestinationPing(callback func(ctx context.Context, notif *V2CoreEventDestinationPingEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.event_destination.ping", callback)
}

// OnV2CoreHealthAPIErrorFiring registers a callback to handle notifications about the "v2.core.health.api_error.firing" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthAPIErrorFiring(callback func(ctx context.Context, notif *V2CoreHealthAPIErrorFiringEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.health.api_error.firing", callback)
}

// OnV2CoreHealthAPIErrorResolved registers a callback to handle notifications about the "v2.core.health.api_error.resolved" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthAPIErrorResolved(callback func(ctx context.Context, notif *V2CoreHealthAPIErrorResolvedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.health.api_error.resolved", callback)
}

// OnV2CoreHealthAPILatencyFiring registers a callback to handle notifications about the "v2.core.health.api_latency.firing" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthAPILatencyFiring(callback func(ctx context.Context, notif *V2CoreHealthAPILatencyFiringEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.core.health.api_latency.firing", callback)
}

// OnV2CoreHealthAPILatencyResolved registers a callback to handle notifications about the "v2.core.health.api_latency.resolved" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthAPILatencyResolved(callback func(ctx context.Context, notif *V2CoreHealthAPILatencyResolvedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.api_latency.resolved", callback)
}

// OnV2CoreHealthAuthorizationRateDropFiring registers a callback to handle notifications about the "v2.core.health.authorization_rate_drop.firing" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthAuthorizationRateDropFiring(callback func(ctx context.Context, notif *V2CoreHealthAuthorizationRateDropFiringEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.authorization_rate_drop.firing", callback)
}

// OnV2CoreHealthAuthorizationRateDropResolved registers a callback to handle notifications about the "v2.core.health.authorization_rate_drop.resolved" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthAuthorizationRateDropResolved(callback func(ctx context.Context, notif *V2CoreHealthAuthorizationRateDropResolvedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.authorization_rate_drop.resolved", callback)
}

// OnV2CoreHealthCustomPaymentMethodAdapterDegradedFiring registers a callback to handle notifications about the "v2.core.health.custom_payment_method_adapter_degraded.firing" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthCustomPaymentMethodAdapterDegradedFiring(callback func(ctx context.Context, notif *V2CoreHealthCustomPaymentMethodAdapterDegradedFiringEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.custom_payment_method_adapter_degraded.firing", callback)
}

// OnV2CoreHealthCustomPaymentMethodAdapterDegradedResolved registers a callback to handle notifications about the "v2.core.health.custom_payment_method_adapter_degraded.resolved" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthCustomPaymentMethodAdapterDegradedResolved(callback func(ctx context.Context, notif *V2CoreHealthCustomPaymentMethodAdapterDegradedResolvedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.custom_payment_method_adapter_degraded.resolved", callback)
}

// OnV2CoreHealthElementsErrorFiring registers a callback to handle notifications about the "v2.core.health.elements_error.firing" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthElementsErrorFiring(callback func(ctx context.Context, notif *V2CoreHealthElementsErrorFiringEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.elements_error.firing", callback)
}

// OnV2CoreHealthElementsErrorResolved registers a callback to handle notifications about the "v2.core.health.elements_error.resolved" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthElementsErrorResolved(callback func(ctx context.Context, notif *V2CoreHealthElementsErrorResolvedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.elements_error.resolved", callback)
}

// OnV2CoreHealthEventGenerationFailureResolved registers a callback to handle notifications about the "v2.core.health.event_generation_failure.resolved" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthEventGenerationFailureResolved(callback func(ctx context.Context, notif *V2CoreHealthEventGenerationFailureResolvedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.event_generation_failure.resolved", callback)
}

// OnV2CoreHealthFraudRateIncreased registers a callback to handle notifications about the "v2.core.health.fraud_rate.increased" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthFraudRateIncreased(callback func(ctx context.Context, notif *V2CoreHealthFraudRateIncreasedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.fraud_rate.increased", callback)
}

// OnV2CoreHealthInvoiceCountDroppedFiring registers a callback to handle notifications about the "v2.core.health.invoice_count_dropped.firing" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthInvoiceCountDroppedFiring(callback func(ctx context.Context, notif *V2CoreHealthInvoiceCountDroppedFiringEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.invoice_count_dropped.firing", callback)
}

// OnV2CoreHealthInvoiceCountDroppedResolved registers a callback to handle notifications about the "v2.core.health.invoice_count_dropped.resolved" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthInvoiceCountDroppedResolved(callback func(ctx context.Context, notif *V2CoreHealthInvoiceCountDroppedResolvedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.invoice_count_dropped.resolved", callback)
}

// OnV2CoreHealthIssuingAuthorizationRequestErrorsFiring registers a callback to handle notifications about the "v2.core.health.issuing_authorization_request_errors.firing" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthIssuingAuthorizationRequestErrorsFiring(callback func(ctx context.Context, notif *V2CoreHealthIssuingAuthorizationRequestErrorsFiringEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.issuing_authorization_request_errors.firing", callback)
}

// OnV2CoreHealthIssuingAuthorizationRequestErrorsResolved registers a callback to handle notifications about the "v2.core.health.issuing_authorization_request_errors.resolved" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthIssuingAuthorizationRequestErrorsResolved(callback func(ctx context.Context, notif *V2CoreHealthIssuingAuthorizationRequestErrorsResolvedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.issuing_authorization_request_errors.resolved", callback)
}

// OnV2CoreHealthIssuingAuthorizationRequestTimeoutFiring registers a callback to handle notifications about the "v2.core.health.issuing_authorization_request_timeout.firing" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthIssuingAuthorizationRequestTimeoutFiring(callback func(ctx context.Context, notif *V2CoreHealthIssuingAuthorizationRequestTimeoutFiringEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.issuing_authorization_request_timeout.firing", callback)
}

// OnV2CoreHealthIssuingAuthorizationRequestTimeoutResolved registers a callback to handle notifications about the "v2.core.health.issuing_authorization_request_timeout.resolved" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthIssuingAuthorizationRequestTimeoutResolved(callback func(ctx context.Context, notif *V2CoreHealthIssuingAuthorizationRequestTimeoutResolvedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.issuing_authorization_request_timeout.resolved", callback)
}

// OnV2CoreHealthMeterEventSummariesDelayedFiring registers a callback to handle notifications about the "v2.core.health.meter_event_summaries_delayed.firing" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthMeterEventSummariesDelayedFiring(callback func(ctx context.Context, notif *V2CoreHealthMeterEventSummariesDelayedFiringEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.meter_event_summaries_delayed.firing", callback)
}

// OnV2CoreHealthMeterEventSummariesDelayedResolved registers a callback to handle notifications about the "v2.core.health.meter_event_summaries_delayed.resolved" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthMeterEventSummariesDelayedResolved(callback func(ctx context.Context, notif *V2CoreHealthMeterEventSummariesDelayedResolvedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.meter_event_summaries_delayed.resolved", callback)
}

// OnV2CoreHealthMetronomeNotificationLatencyFiring registers a callback to handle notifications about the "v2.core.health.metronome_notification_latency.firing" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthMetronomeNotificationLatencyFiring(callback func(ctx context.Context, notif *V2CoreHealthMetronomeNotificationLatencyFiringEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.metronome_notification_latency.firing", callback)
}

// OnV2CoreHealthMetronomeNotificationLatencyResolved registers a callback to handle notifications about the "v2.core.health.metronome_notification_latency.resolved" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthMetronomeNotificationLatencyResolved(callback func(ctx context.Context, notif *V2CoreHealthMetronomeNotificationLatencyResolvedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.metronome_notification_latency.resolved", callback)
}

// OnV2CoreHealthPaymentMethodErrorFiring registers a callback to handle notifications about the "v2.core.health.payment_method_error.firing" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthPaymentMethodErrorFiring(callback func(ctx context.Context, notif *V2CoreHealthPaymentMethodErrorFiringEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.payment_method_error.firing", callback)
}

// OnV2CoreHealthPaymentMethodErrorResolved registers a callback to handle notifications about the "v2.core.health.payment_method_error.resolved" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthPaymentMethodErrorResolved(callback func(ctx context.Context, notif *V2CoreHealthPaymentMethodErrorResolvedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.payment_method_error.resolved", callback)
}

// OnV2CoreHealthPaymentMethodMaintenanceWindowRescheduled registers a callback to handle notifications about the "v2.core.health.payment_method_maintenance_window.rescheduled" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthPaymentMethodMaintenanceWindowRescheduled(callback func(ctx context.Context, notif *V2CoreHealthPaymentMethodMaintenanceWindowRescheduledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.payment_method_maintenance_window.rescheduled", callback)
}

// OnV2CoreHealthPaymentMethodMaintenanceWindowScheduled registers a callback to handle notifications about the "v2.core.health.payment_method_maintenance_window.scheduled" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthPaymentMethodMaintenanceWindowScheduled(callback func(ctx context.Context, notif *V2CoreHealthPaymentMethodMaintenanceWindowScheduledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.payment_method_maintenance_window.scheduled", callback)
}

// OnV2CoreHealthSEPADebitDelayedFiring registers a callback to handle notifications about the "v2.core.health.sepa_debit_delayed.firing" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthSEPADebitDelayedFiring(callback func(ctx context.Context, notif *V2CoreHealthSEPADebitDelayedFiringEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.sepa_debit_delayed.firing", callback)
}

// OnV2CoreHealthSEPADebitDelayedResolved registers a callback to handle notifications about the "v2.core.health.sepa_debit_delayed.resolved" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthSEPADebitDelayedResolved(callback func(ctx context.Context, notif *V2CoreHealthSEPADebitDelayedResolvedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.sepa_debit_delayed.resolved", callback)
}

// OnV2CoreHealthTrafficVolumeDropFiring registers a callback to handle notifications about the "v2.core.health.traffic_volume_drop.firing" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthTrafficVolumeDropFiring(callback func(ctx context.Context, notif *V2CoreHealthTrafficVolumeDropFiringEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.traffic_volume_drop.firing", callback)
}

// OnV2CoreHealthTrafficVolumeDropResolved registers a callback to handle notifications about the "v2.core.health.traffic_volume_drop.resolved" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthTrafficVolumeDropResolved(callback func(ctx context.Context, notif *V2CoreHealthTrafficVolumeDropResolvedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.traffic_volume_drop.resolved", callback)
}

// OnV2CoreHealthWebhookLatencyFiring registers a callback to handle notifications about the "v2.core.health.webhook_latency.firing" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthWebhookLatencyFiring(callback func(ctx context.Context, notif *V2CoreHealthWebhookLatencyFiringEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.webhook_latency.firing", callback)
}

// OnV2CoreHealthWebhookLatencyResolved registers a callback to handle notifications about the "v2.core.health.webhook_latency.resolved" event.
func (h *eventNotificationHandlerBase) OnV2CoreHealthWebhookLatencyResolved(callback func(ctx context.Context, notif *V2CoreHealthWebhookLatencyResolvedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.health.webhook_latency.resolved", callback)
}

// OnV2CoreVaultNetworkTokenActivated registers a callback to handle notifications about the "v2.core.vault.network_token.activated" event.
func (h *eventNotificationHandlerBase) OnV2CoreVaultNetworkTokenActivated(callback func(ctx context.Context, notif *V2CoreVaultNetworkTokenActivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.vault.network_token.activated", callback)
}

// OnV2CoreVaultNetworkTokenAuthorizationRequirementsChanged registers a callback to handle notifications about the "v2.core.vault.network_token.authorization_requirements_changed" event.
func (h *eventNotificationHandlerBase) OnV2CoreVaultNetworkTokenAuthorizationRequirementsChanged(callback func(ctx context.Context, notif *V2CoreVaultNetworkTokenAuthorizationRequirementsChangedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.vault.network_token.authorization_requirements_changed", callback)
}

// OnV2CoreVaultNetworkTokenDeactivated registers a callback to handle notifications about the "v2.core.vault.network_token.deactivated" event.
func (h *eventNotificationHandlerBase) OnV2CoreVaultNetworkTokenDeactivated(callback func(ctx context.Context, notif *V2CoreVaultNetworkTokenDeactivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.vault.network_token.deactivated", callback)
}

// OnV2CoreVaultNetworkTokenDetailsUpdated registers a callback to handle notifications about the "v2.core.vault.network_token.details_updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreVaultNetworkTokenDetailsUpdated(callback func(ctx context.Context, notif *V2CoreVaultNetworkTokenDetailsUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.vault.network_token.details_updated", callback)
}

// OnV2CoreVaultNetworkTokenSuspended registers a callback to handle notifications about the "v2.core.vault.network_token.suspended" event.
func (h *eventNotificationHandlerBase) OnV2CoreVaultNetworkTokenSuspended(callback func(ctx context.Context, notif *V2CoreVaultNetworkTokenSuspendedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.vault.network_token.suspended", callback)
}

// OnV2CoreVaultNetworkTokenUnderlyingCardUpdated registers a callback to handle notifications about the "v2.core.vault.network_token.underlying_card_updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreVaultNetworkTokenUnderlyingCardUpdated(callback func(ctx context.Context, notif *V2CoreVaultNetworkTokenUnderlyingCardUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.vault.network_token.underlying_card_updated", callback)
}

// OnV2CoreVaultOutboundRouteCreated registers a callback to handle notifications about the "v2.core.vault.outbound_route.created" event.
func (h *eventNotificationHandlerBase) OnV2CoreVaultOutboundRouteCreated(callback func(ctx context.Context, notif *V2CoreVaultOutboundRouteCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.vault.outbound_route.created", callback)
}

// OnV2CoreVaultOutboundRouteDeleted registers a callback to handle notifications about the "v2.core.vault.outbound_route.deleted" event.
func (h *eventNotificationHandlerBase) OnV2CoreVaultOutboundRouteDeleted(callback func(ctx context.Context, notif *V2CoreVaultOutboundRouteDeletedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.vault.outbound_route.deleted", callback)
}

// OnV2CoreVaultOutboundRouteUpdated registers a callback to handle notifications about the "v2.core.vault.outbound_route.updated" event.
func (h *eventNotificationHandlerBase) OnV2CoreVaultOutboundRouteUpdated(callback func(ctx context.Context, notif *V2CoreVaultOutboundRouteUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.core.vault.outbound_route.updated", callback)
}

// OnV2DataQueryRunCreated registers a callback to handle notifications about the "v2.data.query_run.created" event.
func (h *eventNotificationHandlerBase) OnV2DataQueryRunCreated(callback func(ctx context.Context, notif *V2DataQueryRunCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.data.query_run.created", callback)
}

// OnV2DataQueryRunFailed registers a callback to handle notifications about the "v2.data.query_run.failed" event.
func (h *eventNotificationHandlerBase) OnV2DataQueryRunFailed(callback func(ctx context.Context, notif *V2DataQueryRunFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.data.query_run.failed", callback)
}

// OnV2DataQueryRunSucceeded registers a callback to handle notifications about the "v2.data.query_run.succeeded" event.
func (h *eventNotificationHandlerBase) OnV2DataQueryRunSucceeded(callback func(ctx context.Context, notif *V2DataQueryRunSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.data.query_run.succeeded", callback)
}

// OnV2DataQueryRunUpdated registers a callback to handle notifications about the "v2.data.query_run.updated" event.
func (h *eventNotificationHandlerBase) OnV2DataQueryRunUpdated(callback func(ctx context.Context, notif *V2DataQueryRunUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.data.query_run.updated", callback)
}

// OnV2DataReportRunCreated registers a callback to handle notifications about the "v2.data.report_run.created" event.
func (h *eventNotificationHandlerBase) OnV2DataReportRunCreated(callback func(ctx context.Context, notif *V2DataReportRunCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.data.report_run.created", callback)
}

// OnV2DataReportRunFailed registers a callback to handle notifications about the "v2.data.report_run.failed" event.
func (h *eventNotificationHandlerBase) OnV2DataReportRunFailed(callback func(ctx context.Context, notif *V2DataReportRunFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.data.report_run.failed", callback)
}

// OnV2DataReportRunSucceeded registers a callback to handle notifications about the "v2.data.report_run.succeeded" event.
func (h *eventNotificationHandlerBase) OnV2DataReportRunSucceeded(callback func(ctx context.Context, notif *V2DataReportRunSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.data.report_run.succeeded", callback)
}

// OnV2DataReportRunUpdated registers a callback to handle notifications about the "v2.data.report_run.updated" event.
func (h *eventNotificationHandlerBase) OnV2DataReportRunUpdated(callback func(ctx context.Context, notif *V2DataReportRunUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.data.report_run.updated", callback)
}

// OnV2DataReportingQueryRunCreated registers a callback to handle notifications about the "v2.data.reporting.query_run.created" event.
func (h *eventNotificationHandlerBase) OnV2DataReportingQueryRunCreated(callback func(ctx context.Context, notif *V2DataReportingQueryRunCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.data.reporting.query_run.created", callback)
}

// OnV2DataReportingQueryRunFailed registers a callback to handle notifications about the "v2.data.reporting.query_run.failed" event.
func (h *eventNotificationHandlerBase) OnV2DataReportingQueryRunFailed(callback func(ctx context.Context, notif *V2DataReportingQueryRunFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.data.reporting.query_run.failed", callback)
}

// OnV2DataReportingQueryRunSucceeded registers a callback to handle notifications about the "v2.data.reporting.query_run.succeeded" event.
func (h *eventNotificationHandlerBase) OnV2DataReportingQueryRunSucceeded(callback func(ctx context.Context, notif *V2DataReportingQueryRunSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.data.reporting.query_run.succeeded", callback)
}

// OnV2DataReportingQueryRunUpdated registers a callback to handle notifications about the "v2.data.reporting.query_run.updated" event.
func (h *eventNotificationHandlerBase) OnV2DataReportingQueryRunUpdated(callback func(ctx context.Context, notif *V2DataReportingQueryRunUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.data.reporting.query_run.updated", callback)
}

// OnV2ExtendExtensionRunFailed registers a callback to handle notifications about the "v2.extend.extension_run.failed" event.
func (h *eventNotificationHandlerBase) OnV2ExtendExtensionRunFailed(callback func(ctx context.Context, notif *V2ExtendExtensionRunFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.extend.extension_run.failed", callback)
}

// OnV2ExtendObjectDefinitionCreated registers a callback to handle notifications about the "v2.extend.object_definition.created" event.
func (h *eventNotificationHandlerBase) OnV2ExtendObjectDefinitionCreated(callback func(ctx context.Context, notif *V2ExtendObjectDefinitionCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.extend.object_definition.created", callback)
}

// OnV2ExtendObjectDefinitionVersionCreated registers a callback to handle notifications about the "v2.extend.object_definition_version.created" event.
func (h *eventNotificationHandlerBase) OnV2ExtendObjectDefinitionVersionCreated(callback func(ctx context.Context, notif *V2ExtendObjectDefinitionVersionCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.extend.object_definition_version.created", callback)
}

// OnV2ExtendWorkflowRunFailed registers a callback to handle notifications about the "v2.extend.workflow_run.failed" event.
func (h *eventNotificationHandlerBase) OnV2ExtendWorkflowRunFailed(callback func(ctx context.Context, notif *V2ExtendWorkflowRunFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.extend.workflow_run.failed", callback)
}

// OnV2ExtendWorkflowRunStarted registers a callback to handle notifications about the "v2.extend.workflow_run.started" event.
func (h *eventNotificationHandlerBase) OnV2ExtendWorkflowRunStarted(callback func(ctx context.Context, notif *V2ExtendWorkflowRunStartedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.extend.workflow_run.started", callback)
}

// OnV2ExtendWorkflowRunSucceeded registers a callback to handle notifications about the "v2.extend.workflow_run.succeeded" event.
func (h *eventNotificationHandlerBase) OnV2ExtendWorkflowRunSucceeded(callback func(ctx context.Context, notif *V2ExtendWorkflowRunSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.extend.workflow_run.succeeded", callback)
}

// OnV2IamAPIKeyCreated registers a callback to handle notifications about the "v2.iam.api_key.created" event.
func (h *eventNotificationHandlerBase) OnV2IamAPIKeyCreated(callback func(ctx context.Context, notif *V2IamAPIKeyCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.iam.api_key.created", callback)
}

// OnV2IamAPIKeyDefaultSecretRevealed registers a callback to handle notifications about the "v2.iam.api_key.default_secret_revealed" event.
func (h *eventNotificationHandlerBase) OnV2IamAPIKeyDefaultSecretRevealed(callback func(ctx context.Context, notif *V2IamAPIKeyDefaultSecretRevealedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.iam.api_key.default_secret_revealed", callback)
}

// OnV2IamAPIKeyExpired registers a callback to handle notifications about the "v2.iam.api_key.expired" event.
func (h *eventNotificationHandlerBase) OnV2IamAPIKeyExpired(callback func(ctx context.Context, notif *V2IamAPIKeyExpiredEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.iam.api_key.expired", callback)
}

// OnV2IamAPIKeyPermissionsUpdated registers a callback to handle notifications about the "v2.iam.api_key.permissions_updated" event.
func (h *eventNotificationHandlerBase) OnV2IamAPIKeyPermissionsUpdated(callback func(ctx context.Context, notif *V2IamAPIKeyPermissionsUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.iam.api_key.permissions_updated", callback)
}

// OnV2IamAPIKeyRotated registers a callback to handle notifications about the "v2.iam.api_key.rotated" event.
func (h *eventNotificationHandlerBase) OnV2IamAPIKeyRotated(callback func(ctx context.Context, notif *V2IamAPIKeyRotatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.iam.api_key.rotated", callback)
}

// OnV2IamAPIKeyUpdated registers a callback to handle notifications about the "v2.iam.api_key.updated" event.
func (h *eventNotificationHandlerBase) OnV2IamAPIKeyUpdated(callback func(ctx context.Context, notif *V2IamAPIKeyUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.iam.api_key.updated", callback)
}

// OnV2IamStripeAccessGrantApproved registers a callback to handle notifications about the "v2.iam.stripe_access_grant.approved" event.
func (h *eventNotificationHandlerBase) OnV2IamStripeAccessGrantApproved(callback func(ctx context.Context, notif *V2IamStripeAccessGrantApprovedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.iam.stripe_access_grant.approved", callback)
}

// OnV2IamStripeAccessGrantCanceled registers a callback to handle notifications about the "v2.iam.stripe_access_grant.canceled" event.
func (h *eventNotificationHandlerBase) OnV2IamStripeAccessGrantCanceled(callback func(ctx context.Context, notif *V2IamStripeAccessGrantCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.iam.stripe_access_grant.canceled", callback)
}

// OnV2IamStripeAccessGrantDenied registers a callback to handle notifications about the "v2.iam.stripe_access_grant.denied" event.
func (h *eventNotificationHandlerBase) OnV2IamStripeAccessGrantDenied(callback func(ctx context.Context, notif *V2IamStripeAccessGrantDeniedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.iam.stripe_access_grant.denied", callback)
}

// OnV2IamStripeAccessGrantRemoved registers a callback to handle notifications about the "v2.iam.stripe_access_grant.removed" event.
func (h *eventNotificationHandlerBase) OnV2IamStripeAccessGrantRemoved(callback func(ctx context.Context, notif *V2IamStripeAccessGrantRemovedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.iam.stripe_access_grant.removed", callback)
}

// OnV2IamStripeAccessGrantRequested registers a callback to handle notifications about the "v2.iam.stripe_access_grant.requested" event.
func (h *eventNotificationHandlerBase) OnV2IamStripeAccessGrantRequested(callback func(ctx context.Context, notif *V2IamStripeAccessGrantRequestedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.iam.stripe_access_grant.requested", callback)
}

// OnV2IamStripeAccessGrantUpdated registers a callback to handle notifications about the "v2.iam.stripe_access_grant.updated" event.
func (h *eventNotificationHandlerBase) OnV2IamStripeAccessGrantUpdated(callback func(ctx context.Context, notif *V2IamStripeAccessGrantUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.iam.stripe_access_grant.updated", callback)
}

// OnV2MoneyManagementAdjustmentCreated registers a callback to handle notifications about the "v2.money_management.adjustment.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementAdjustmentCreated(callback func(ctx context.Context, notif *V2MoneyManagementAdjustmentCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.adjustment.created", callback)
}

// OnV2MoneyManagementDebitDisputeFailed registers a callback to handle notifications about the "v2.money_management.debit_dispute.failed" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementDebitDisputeFailed(callback func(ctx context.Context, notif *V2MoneyManagementDebitDisputeFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.debit_dispute.failed", callback)
}

// OnV2MoneyManagementDebitDisputeSubmitted registers a callback to handle notifications about the "v2.money_management.debit_dispute.submitted" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementDebitDisputeSubmitted(callback func(ctx context.Context, notif *V2MoneyManagementDebitDisputeSubmittedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.debit_dispute.submitted", callback)
}

// OnV2MoneyManagementDebitDisputeSucceeded registers a callback to handle notifications about the "v2.money_management.debit_dispute.succeeded" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementDebitDisputeSucceeded(callback func(ctx context.Context, notif *V2MoneyManagementDebitDisputeSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.debit_dispute.succeeded", callback)
}

// OnV2MoneyManagementDisputeCreated registers a callback to handle notifications about the "v2.money_management.dispute.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementDisputeCreated(callback func(ctx context.Context, notif *V2MoneyManagementDisputeCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.dispute.created", callback)
}

// OnV2MoneyManagementDisputeLost registers a callback to handle notifications about the "v2.money_management.dispute.lost" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementDisputeLost(callback func(ctx context.Context, notif *V2MoneyManagementDisputeLostEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.money_management.dispute.lost", callback)
}

// OnV2MoneyManagementDisputeUpdated registers a callback to handle notifications about the "v2.money_management.dispute.updated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementDisputeUpdated(callback func(ctx context.Context, notif *V2MoneyManagementDisputeUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.dispute.updated", callback)
}

// OnV2MoneyManagementDisputeWon registers a callback to handle notifications about the "v2.money_management.dispute.won" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementDisputeWon(callback func(ctx context.Context, notif *V2MoneyManagementDisputeWonEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.money_management.dispute.won", callback)
}

// OnV2MoneyManagementDisputeAdjustmentCreated registers a callback to handle notifications about the "v2.money_management.dispute_adjustment.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementDisputeAdjustmentCreated(callback func(ctx context.Context, notif *V2MoneyManagementDisputeAdjustmentCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.dispute_adjustment.created", callback)
}

// OnV2MoneyManagementEarnedCreditSucceeded registers a callback to handle notifications about the "v2.money_management.earned_credit.succeeded" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementEarnedCreditSucceeded(callback func(ctx context.Context, notif *V2MoneyManagementEarnedCreditSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.earned_credit.succeeded", callback)
}

// OnV2MoneyManagementFinancialAccountCreated registers a callback to handle notifications about the "v2.money_management.financial_account.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFinancialAccountCreated(callback func(ctx context.Context, notif *V2MoneyManagementFinancialAccountCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.financial_account.created", callback)
}

// OnV2MoneyManagementFinancialAccountUpdated registers a callback to handle notifications about the "v2.money_management.financial_account.updated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFinancialAccountUpdated(callback func(ctx context.Context, notif *V2MoneyManagementFinancialAccountUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.financial_account.updated", callback)
}

// OnV2MoneyManagementFinancialAccountWalletExportCompleted registers a callback to handle notifications about the "v2.money_management.financial_account.wallet_export.completed" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFinancialAccountWalletExportCompleted(callback func(ctx context.Context, notif *V2MoneyManagementFinancialAccountWalletExportCompletedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.financial_account.wallet_export.completed", callback)
}

// OnV2MoneyManagementFinancialAccountWalletExportPending registers a callback to handle notifications about the "v2.money_management.financial_account.wallet_export.pending" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFinancialAccountWalletExportPending(callback func(ctx context.Context, notif *V2MoneyManagementFinancialAccountWalletExportPendingEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.financial_account.wallet_export.pending", callback)
}

// OnV2MoneyManagementFinancialAccountWalletExportReady registers a callback to handle notifications about the "v2.money_management.financial_account.wallet_export.ready" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFinancialAccountWalletExportReady(callback func(ctx context.Context, notif *V2MoneyManagementFinancialAccountWalletExportReadyEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.financial_account.wallet_export.ready", callback)
}

// OnV2MoneyManagementFinancialAccountStatementCreated registers a callback to handle notifications about the "v2.money_management.financial_account_statement.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFinancialAccountStatementCreated(callback func(ctx context.Context, notif *V2MoneyManagementFinancialAccountStatementCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.financial_account_statement.created", callback)
}

// OnV2MoneyManagementFinancialAccountStatementRestated registers a callback to handle notifications about the "v2.money_management.financial_account_statement.restated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFinancialAccountStatementRestated(callback func(ctx context.Context, notif *V2MoneyManagementFinancialAccountStatementRestatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.financial_account_statement.restated", callback)
}

// OnV2MoneyManagementFinancialAddressActivated registers a callback to handle notifications about the "v2.money_management.financial_address.activated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFinancialAddressActivated(callback func(ctx context.Context, notif *V2MoneyManagementFinancialAddressActivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.financial_address.activated", callback)
}

// OnV2MoneyManagementFinancialAddressFailed registers a callback to handle notifications about the "v2.money_management.financial_address.failed" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFinancialAddressFailed(callback func(ctx context.Context, notif *V2MoneyManagementFinancialAddressFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.financial_address.failed", callback)
}

// OnV2MoneyManagementFundingIntentCanceled registers a callback to handle notifications about the "v2.money_management.funding_intent.canceled" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFundingIntentCanceled(callback func(ctx context.Context, notif *V2MoneyManagementFundingIntentCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.funding_intent.canceled", callback)
}

// OnV2MoneyManagementFundingIntentCreated registers a callback to handle notifications about the "v2.money_management.funding_intent.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFundingIntentCreated(callback func(ctx context.Context, notif *V2MoneyManagementFundingIntentCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.funding_intent.created", callback)
}

// OnV2MoneyManagementFundingIntentProcessing registers a callback to handle notifications about the "v2.money_management.funding_intent.processing" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFundingIntentProcessing(callback func(ctx context.Context, notif *V2MoneyManagementFundingIntentProcessingEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.funding_intent.processing", callback)
}

// OnV2MoneyManagementFundingIntentRequiresAction registers a callback to handle notifications about the "v2.money_management.funding_intent.requires_action" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFundingIntentRequiresAction(callback func(ctx context.Context, notif *V2MoneyManagementFundingIntentRequiresActionEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.funding_intent.requires_action", callback)
}

// OnV2MoneyManagementFundingIntentRequiresConfirmation registers a callback to handle notifications about the "v2.money_management.funding_intent.requires_confirmation" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFundingIntentRequiresConfirmation(callback func(ctx context.Context, notif *V2MoneyManagementFundingIntentRequiresConfirmationEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.funding_intent.requires_confirmation", callback)
}

// OnV2MoneyManagementFundingIntentSucceeded registers a callback to handle notifications about the "v2.money_management.funding_intent.succeeded" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFundingIntentSucceeded(callback func(ctx context.Context, notif *V2MoneyManagementFundingIntentSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.funding_intent.succeeded", callback)
}

// OnV2MoneyManagementFundingIntentUpdated registers a callback to handle notifications about the "v2.money_management.funding_intent.updated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFundingIntentUpdated(callback func(ctx context.Context, notif *V2MoneyManagementFundingIntentUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.funding_intent.updated", callback)
}

// OnV2MoneyManagementFundingIntentValidating registers a callback to handle notifications about the "v2.money_management.funding_intent.validating" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementFundingIntentValidating(callback func(ctx context.Context, notif *V2MoneyManagementFundingIntentValidatingEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.funding_intent.validating", callback)
}

// OnV2MoneyManagementInboundFundingAvailable registers a callback to handle notifications about the "v2.money_management.inbound_funding.available" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundFundingAvailable(callback func(ctx context.Context, notif *V2MoneyManagementInboundFundingAvailableEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_funding.available", callback)
}

// OnV2MoneyManagementInboundFundingCheckFailed registers a callback to handle notifications about the "v2.money_management.inbound_funding.check_failed" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundFundingCheckFailed(callback func(ctx context.Context, notif *V2MoneyManagementInboundFundingCheckFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_funding.check_failed", callback)
}

// OnV2MoneyManagementInboundFundingCheckProcessing registers a callback to handle notifications about the "v2.money_management.inbound_funding.check_processing" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundFundingCheckProcessing(callback func(ctx context.Context, notif *V2MoneyManagementInboundFundingCheckProcessingEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_funding.check_processing", callback)
}

// OnV2MoneyManagementInboundFundingCheckQueued registers a callback to handle notifications about the "v2.money_management.inbound_funding.check_queued" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundFundingCheckQueued(callback func(ctx context.Context, notif *V2MoneyManagementInboundFundingCheckQueuedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_funding.check_queued", callback)
}

// OnV2MoneyManagementInboundFundingCheckReturned registers a callback to handle notifications about the "v2.money_management.inbound_funding.check_returned" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundFundingCheckReturned(callback func(ctx context.Context, notif *V2MoneyManagementInboundFundingCheckReturnedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_funding.check_returned", callback)
}

// OnV2MoneyManagementInboundFundingCheckSucceeded registers a callback to handle notifications about the "v2.money_management.inbound_funding.check_succeeded" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundFundingCheckSucceeded(callback func(ctx context.Context, notif *V2MoneyManagementInboundFundingCheckSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_funding.check_succeeded", callback)
}

// OnV2MoneyManagementInboundFundingCreated registers a callback to handle notifications about the "v2.money_management.inbound_funding.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundFundingCreated(callback func(ctx context.Context, notif *V2MoneyManagementInboundFundingCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_funding.created", callback)
}

// OnV2MoneyManagementInboundFundingUpdated registers a callback to handle notifications about the "v2.money_management.inbound_funding.updated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundFundingUpdated(callback func(ctx context.Context, notif *V2MoneyManagementInboundFundingUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_funding.updated", callback)
}

// OnV2MoneyManagementInboundTransferAvailable registers a callback to handle notifications about the "v2.money_management.inbound_transfer.available" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundTransferAvailable(callback func(ctx context.Context, notif *V2MoneyManagementInboundTransferAvailableEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_transfer.available", callback)
}

// OnV2MoneyManagementInboundTransferBankDebitFailed registers a callback to handle notifications about the "v2.money_management.inbound_transfer.bank_debit_failed" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundTransferBankDebitFailed(callback func(ctx context.Context, notif *V2MoneyManagementInboundTransferBankDebitFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_transfer.bank_debit_failed", callback)
}

// OnV2MoneyManagementInboundTransferBankDebitProcessing registers a callback to handle notifications about the "v2.money_management.inbound_transfer.bank_debit_processing" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundTransferBankDebitProcessing(callback func(ctx context.Context, notif *V2MoneyManagementInboundTransferBankDebitProcessingEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_transfer.bank_debit_processing", callback)
}

// OnV2MoneyManagementInboundTransferBankDebitQueued registers a callback to handle notifications about the "v2.money_management.inbound_transfer.bank_debit_queued" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundTransferBankDebitQueued(callback func(ctx context.Context, notif *V2MoneyManagementInboundTransferBankDebitQueuedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_transfer.bank_debit_queued", callback)
}

// OnV2MoneyManagementInboundTransferBankDebitReturned registers a callback to handle notifications about the "v2.money_management.inbound_transfer.bank_debit_returned" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundTransferBankDebitReturned(callback func(ctx context.Context, notif *V2MoneyManagementInboundTransferBankDebitReturnedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_transfer.bank_debit_returned", callback)
}

// OnV2MoneyManagementInboundTransferBankDebitSucceeded registers a callback to handle notifications about the "v2.money_management.inbound_transfer.bank_debit_succeeded" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundTransferBankDebitSucceeded(callback func(ctx context.Context, notif *V2MoneyManagementInboundTransferBankDebitSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_transfer.bank_debit_succeeded", callback)
}

// OnV2MoneyManagementInboundTransferMandateActivated registers a callback to handle notifications about the "v2.money_management.inbound_transfer_mandate.activated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundTransferMandateActivated(callback func(ctx context.Context, notif *V2MoneyManagementInboundTransferMandateActivatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_transfer_mandate.activated", callback)
}

// OnV2MoneyManagementInboundTransferMandateCreated registers a callback to handle notifications about the "v2.money_management.inbound_transfer_mandate.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundTransferMandateCreated(callback func(ctx context.Context, notif *V2MoneyManagementInboundTransferMandateCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_transfer_mandate.created", callback)
}

// OnV2MoneyManagementInboundTransferMandateExpired registers a callback to handle notifications about the "v2.money_management.inbound_transfer_mandate.expired" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundTransferMandateExpired(callback func(ctx context.Context, notif *V2MoneyManagementInboundTransferMandateExpiredEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_transfer_mandate.expired", callback)
}

// OnV2MoneyManagementInboundTransferMandateRefused registers a callback to handle notifications about the "v2.money_management.inbound_transfer_mandate.refused" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundTransferMandateRefused(callback func(ctx context.Context, notif *V2MoneyManagementInboundTransferMandateRefusedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_transfer_mandate.refused", callback)
}

// OnV2MoneyManagementInboundTransferMandateRevoked registers a callback to handle notifications about the "v2.money_management.inbound_transfer_mandate.revoked" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementInboundTransferMandateRevoked(callback func(ctx context.Context, notif *V2MoneyManagementInboundTransferMandateRevokedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.inbound_transfer_mandate.revoked", callback)
}

// OnV2MoneyManagementOutboundPaymentCanceled registers a callback to handle notifications about the "v2.money_management.outbound_payment.canceled" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementOutboundPaymentCanceled(callback func(ctx context.Context, notif *V2MoneyManagementOutboundPaymentCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.outbound_payment.canceled", callback)
}

// OnV2MoneyManagementOutboundPaymentCreated registers a callback to handle notifications about the "v2.money_management.outbound_payment.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementOutboundPaymentCreated(callback func(ctx context.Context, notif *V2MoneyManagementOutboundPaymentCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.outbound_payment.created", callback)
}

// OnV2MoneyManagementOutboundPaymentFailed registers a callback to handle notifications about the "v2.money_management.outbound_payment.failed" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementOutboundPaymentFailed(callback func(ctx context.Context, notif *V2MoneyManagementOutboundPaymentFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.outbound_payment.failed", callback)
}

// OnV2MoneyManagementOutboundPaymentPosted registers a callback to handle notifications about the "v2.money_management.outbound_payment.posted" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementOutboundPaymentPosted(callback func(ctx context.Context, notif *V2MoneyManagementOutboundPaymentPostedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.outbound_payment.posted", callback)
}

// OnV2MoneyManagementOutboundPaymentReturned registers a callback to handle notifications about the "v2.money_management.outbound_payment.returned" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementOutboundPaymentReturned(callback func(ctx context.Context, notif *V2MoneyManagementOutboundPaymentReturnedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.outbound_payment.returned", callback)
}

// OnV2MoneyManagementOutboundPaymentUnderReview registers a callback to handle notifications about the "v2.money_management.outbound_payment.under_review" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementOutboundPaymentUnderReview(callback func(ctx context.Context, notif *V2MoneyManagementOutboundPaymentUnderReviewEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.outbound_payment.under_review", callback)
}

// OnV2MoneyManagementOutboundPaymentUpdated registers a callback to handle notifications about the "v2.money_management.outbound_payment.updated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementOutboundPaymentUpdated(callback func(ctx context.Context, notif *V2MoneyManagementOutboundPaymentUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.outbound_payment.updated", callback)
}

// OnV2MoneyManagementOutboundTransferCanceled registers a callback to handle notifications about the "v2.money_management.outbound_transfer.canceled" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementOutboundTransferCanceled(callback func(ctx context.Context, notif *V2MoneyManagementOutboundTransferCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.outbound_transfer.canceled", callback)
}

// OnV2MoneyManagementOutboundTransferCreated registers a callback to handle notifications about the "v2.money_management.outbound_transfer.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementOutboundTransferCreated(callback func(ctx context.Context, notif *V2MoneyManagementOutboundTransferCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.outbound_transfer.created", callback)
}

// OnV2MoneyManagementOutboundTransferFailed registers a callback to handle notifications about the "v2.money_management.outbound_transfer.failed" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementOutboundTransferFailed(callback func(ctx context.Context, notif *V2MoneyManagementOutboundTransferFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.outbound_transfer.failed", callback)
}

// OnV2MoneyManagementOutboundTransferPosted registers a callback to handle notifications about the "v2.money_management.outbound_transfer.posted" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementOutboundTransferPosted(callback func(ctx context.Context, notif *V2MoneyManagementOutboundTransferPostedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.outbound_transfer.posted", callback)
}

// OnV2MoneyManagementOutboundTransferReturned registers a callback to handle notifications about the "v2.money_management.outbound_transfer.returned" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementOutboundTransferReturned(callback func(ctx context.Context, notif *V2MoneyManagementOutboundTransferReturnedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.outbound_transfer.returned", callback)
}

// OnV2MoneyManagementOutboundTransferUnderReview registers a callback to handle notifications about the "v2.money_management.outbound_transfer.under_review" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementOutboundTransferUnderReview(callback func(ctx context.Context, notif *V2MoneyManagementOutboundTransferUnderReviewEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.outbound_transfer.under_review", callback)
}

// OnV2MoneyManagementOutboundTransferUpdated registers a callback to handle notifications about the "v2.money_management.outbound_transfer.updated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementOutboundTransferUpdated(callback func(ctx context.Context, notif *V2MoneyManagementOutboundTransferUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.outbound_transfer.updated", callback)
}

// OnV2MoneyManagementPayoutIntentCanceled registers a callback to handle notifications about the "v2.money_management.payout_intent.canceled" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementPayoutIntentCanceled(callback func(ctx context.Context, notif *V2MoneyManagementPayoutIntentCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.payout_intent.canceled", callback)
}

// OnV2MoneyManagementPayoutIntentCreated registers a callback to handle notifications about the "v2.money_management.payout_intent.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementPayoutIntentCreated(callback func(ctx context.Context, notif *V2MoneyManagementPayoutIntentCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.payout_intent.created", callback)
}

// OnV2MoneyManagementPayoutIntentPending registers a callback to handle notifications about the "v2.money_management.payout_intent.pending" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementPayoutIntentPending(callback func(ctx context.Context, notif *V2MoneyManagementPayoutIntentPendingEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.payout_intent.pending", callback)
}

// OnV2MoneyManagementPayoutIntentPosted registers a callback to handle notifications about the "v2.money_management.payout_intent.posted" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementPayoutIntentPosted(callback func(ctx context.Context, notif *V2MoneyManagementPayoutIntentPostedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.payout_intent.posted", callback)
}

// OnV2MoneyManagementPayoutIntentProcessing registers a callback to handle notifications about the "v2.money_management.payout_intent.processing" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementPayoutIntentProcessing(callback func(ctx context.Context, notif *V2MoneyManagementPayoutIntentProcessingEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.payout_intent.processing", callback)
}

// OnV2MoneyManagementPayoutIntentRequiresAction registers a callback to handle notifications about the "v2.money_management.payout_intent.requires_action" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementPayoutIntentRequiresAction(callback func(ctx context.Context, notif *V2MoneyManagementPayoutIntentRequiresActionEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.payout_intent.requires_action", callback)
}

// OnV2MoneyManagementPayoutIntentUpdated registers a callback to handle notifications about the "v2.money_management.payout_intent.updated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementPayoutIntentUpdated(callback func(ctx context.Context, notif *V2MoneyManagementPayoutIntentUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.payout_intent.updated", callback)
}

// OnV2MoneyManagementPayoutMethodCreated registers a callback to handle notifications about the "v2.money_management.payout_method.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementPayoutMethodCreated(callback func(ctx context.Context, notif *V2MoneyManagementPayoutMethodCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.payout_method.created", callback)
}

// OnV2MoneyManagementPayoutMethodUpdated registers a callback to handle notifications about the "v2.money_management.payout_method.updated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementPayoutMethodUpdated(callback func(ctx context.Context, notif *V2MoneyManagementPayoutMethodUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.payout_method.updated", callback)
}

// OnV2MoneyManagementReceivedCreditAvailable registers a callback to handle notifications about the "v2.money_management.received_credit.available" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedCreditAvailable(callback func(ctx context.Context, notif *V2MoneyManagementReceivedCreditAvailableEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_credit.available", callback)
}

// OnV2MoneyManagementReceivedCreditFailed registers a callback to handle notifications about the "v2.money_management.received_credit.failed" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedCreditFailed(callback func(ctx context.Context, notif *V2MoneyManagementReceivedCreditFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_credit.failed", callback)
}

// OnV2MoneyManagementReceivedCreditReturned registers a callback to handle notifications about the "v2.money_management.received_credit.returned" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedCreditReturned(callback func(ctx context.Context, notif *V2MoneyManagementReceivedCreditReturnedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_credit.returned", callback)
}

// OnV2MoneyManagementReceivedCreditSucceeded registers a callback to handle notifications about the "v2.money_management.received_credit.succeeded" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedCreditSucceeded(callback func(ctx context.Context, notif *V2MoneyManagementReceivedCreditSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_credit.succeeded", callback)
}

// OnV2MoneyManagementReceivedDebitCanceled registers a callback to handle notifications about the "v2.money_management.received_debit.canceled" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedDebitCanceled(callback func(ctx context.Context, notif *V2MoneyManagementReceivedDebitCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_debit.canceled", callback)
}

// OnV2MoneyManagementReceivedDebitCreated registers a callback to handle notifications about the "v2.money_management.received_debit.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedDebitCreated(callback func(ctx context.Context, notif *V2MoneyManagementReceivedDebitCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_debit.created", callback)
}

// OnV2MoneyManagementReceivedDebitFailed registers a callback to handle notifications about the "v2.money_management.received_debit.failed" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedDebitFailed(callback func(ctx context.Context, notif *V2MoneyManagementReceivedDebitFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_debit.failed", callback)
}

// OnV2MoneyManagementReceivedDebitPending registers a callback to handle notifications about the "v2.money_management.received_debit.pending" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedDebitPending(callback func(ctx context.Context, notif *V2MoneyManagementReceivedDebitPendingEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_debit.pending", callback)
}

// OnV2MoneyManagementReceivedDebitScheduled registers a callback to handle notifications about the "v2.money_management.received_debit.scheduled" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedDebitScheduled(callback func(ctx context.Context, notif *V2MoneyManagementReceivedDebitScheduledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_debit.scheduled", callback)
}

// OnV2MoneyManagementReceivedDebitSucceeded registers a callback to handle notifications about the "v2.money_management.received_debit.succeeded" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedDebitSucceeded(callback func(ctx context.Context, notif *V2MoneyManagementReceivedDebitSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_debit.succeeded", callback)
}

// OnV2MoneyManagementReceivedDebitUpdated registers a callback to handle notifications about the "v2.money_management.received_debit.updated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedDebitUpdated(callback func(ctx context.Context, notif *V2MoneyManagementReceivedDebitUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_debit.updated", callback)
}

// OnV2MoneyManagementReceivedDebitMandateCanceled registers a callback to handle notifications about the "v2.money_management.received_debit_mandate.canceled" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedDebitMandateCanceled(callback func(ctx context.Context, notif *V2MoneyManagementReceivedDebitMandateCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_debit_mandate.canceled", callback)
}

// OnV2MoneyManagementReceivedDebitMandateCreated registers a callback to handle notifications about the "v2.money_management.received_debit_mandate.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedDebitMandateCreated(callback func(ctx context.Context, notif *V2MoneyManagementReceivedDebitMandateCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_debit_mandate.created", callback)
}

// OnV2MoneyManagementReceivedDebitMandateExpired registers a callback to handle notifications about the "v2.money_management.received_debit_mandate.expired" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedDebitMandateExpired(callback func(ctx context.Context, notif *V2MoneyManagementReceivedDebitMandateExpiredEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_debit_mandate.expired", callback)
}

// OnV2MoneyManagementReceivedDebitMandatePendingCancellation registers a callback to handle notifications about the "v2.money_management.received_debit_mandate.pending_cancellation" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedDebitMandatePendingCancellation(callback func(ctx context.Context, notif *V2MoneyManagementReceivedDebitMandatePendingCancellationEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_debit_mandate.pending_cancellation", callback)
}

// OnV2MoneyManagementReceivedDebitMandateUpdated registers a callback to handle notifications about the "v2.money_management.received_debit_mandate.updated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementReceivedDebitMandateUpdated(callback func(ctx context.Context, notif *V2MoneyManagementReceivedDebitMandateUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.received_debit_mandate.updated", callback)
}

// OnV2MoneyManagementRecipientVerificationCreated registers a callback to handle notifications about the "v2.money_management.recipient_verification.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementRecipientVerificationCreated(callback func(ctx context.Context, notif *V2MoneyManagementRecipientVerificationCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.recipient_verification.created", callback)
}

// OnV2MoneyManagementRecipientVerificationUpdated registers a callback to handle notifications about the "v2.money_management.recipient_verification.updated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementRecipientVerificationUpdated(callback func(ctx context.Context, notif *V2MoneyManagementRecipientVerificationUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.recipient_verification.updated", callback)
}

// OnV2MoneyManagementRewardProgramRewardEarned registers a callback to handle notifications about the "v2.money_management.reward_program.reward_earned" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementRewardProgramRewardEarned(callback func(ctx context.Context, notif *V2MoneyManagementRewardProgramRewardEarnedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.reward_program.reward_earned", callback)
}

// OnV2MoneyManagementRewardProgramRewardReversed registers a callback to handle notifications about the "v2.money_management.reward_program.reward_reversed" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementRewardProgramRewardReversed(callback func(ctx context.Context, notif *V2MoneyManagementRewardProgramRewardReversedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.reward_program.reward_reversed", callback)
}

// OnV2MoneyManagementSpendingMandateCanceled registers a callback to handle notifications about the "v2.money_management.spending_mandate.canceled" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementSpendingMandateCanceled(callback func(ctx context.Context, notif *V2MoneyManagementSpendingMandateCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.spending_mandate.canceled", callback)
}

// OnV2MoneyManagementSpendingMandateCreated registers a callback to handle notifications about the "v2.money_management.spending_mandate.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementSpendingMandateCreated(callback func(ctx context.Context, notif *V2MoneyManagementSpendingMandateCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.spending_mandate.created", callback)
}

// OnV2MoneyManagementSpendingMandateExpired registers a callback to handle notifications about the "v2.money_management.spending_mandate.expired" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementSpendingMandateExpired(callback func(ctx context.Context, notif *V2MoneyManagementSpendingMandateExpiredEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.spending_mandate.expired", callback)
}

// OnV2MoneyManagementSpendingMandatePendingCancellation registers a callback to handle notifications about the "v2.money_management.spending_mandate.pending_cancellation" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementSpendingMandatePendingCancellation(callback func(ctx context.Context, notif *V2MoneyManagementSpendingMandatePendingCancellationEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.spending_mandate.pending_cancellation", callback)
}

// OnV2MoneyManagementSpendingMandateUpdated registers a callback to handle notifications about the "v2.money_management.spending_mandate.updated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementSpendingMandateUpdated(callback func(ctx context.Context, notif *V2MoneyManagementSpendingMandateUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.spending_mandate.updated", callback)
}

// OnV2MoneyManagementTransactionCreated registers a callback to handle notifications about the "v2.money_management.transaction.created" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementTransactionCreated(callback func(ctx context.Context, notif *V2MoneyManagementTransactionCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.transaction.created", callback)
}

// OnV2MoneyManagementTransactionUpdated registers a callback to handle notifications about the "v2.money_management.transaction.updated" event.
func (h *eventNotificationHandlerBase) OnV2MoneyManagementTransactionUpdated(callback func(ctx context.Context, notif *V2MoneyManagementTransactionUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.money_management.transaction.updated", callback)
}

// OnV2OrchestratedCommerceAgreementConfirmed registers a callback to handle notifications about the "v2.orchestrated_commerce.agreement.confirmed" event.
func (h *eventNotificationHandlerBase) OnV2OrchestratedCommerceAgreementConfirmed(callback func(ctx context.Context, notif *V2OrchestratedCommerceAgreementConfirmedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.orchestrated_commerce.agreement.confirmed", callback)
}

// OnV2OrchestratedCommerceAgreementCreated registers a callback to handle notifications about the "v2.orchestrated_commerce.agreement.created" event.
func (h *eventNotificationHandlerBase) OnV2OrchestratedCommerceAgreementCreated(callback func(ctx context.Context, notif *V2OrchestratedCommerceAgreementCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.orchestrated_commerce.agreement.created", callback)
}

// OnV2OrchestratedCommerceAgreementPartiallyConfirmed registers a callback to handle notifications about the "v2.orchestrated_commerce.agreement.partially_confirmed" event.
func (h *eventNotificationHandlerBase) OnV2OrchestratedCommerceAgreementPartiallyConfirmed(callback func(ctx context.Context, notif *V2OrchestratedCommerceAgreementPartiallyConfirmedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.orchestrated_commerce.agreement.partially_confirmed", callback)
}

// OnV2OrchestratedCommerceAgreementTerminated registers a callback to handle notifications about the "v2.orchestrated_commerce.agreement.terminated" event.
func (h *eventNotificationHandlerBase) OnV2OrchestratedCommerceAgreementTerminated(callback func(ctx context.Context, notif *V2OrchestratedCommerceAgreementTerminatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.orchestrated_commerce.agreement.terminated", callback)
}

// OnV2PaymentsOffSessionPaymentAttemptFailed registers a callback to handle notifications about the "v2.payments.off_session_payment.attempt_failed" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsOffSessionPaymentAttemptFailed(callback func(ctx context.Context, notif *V2PaymentsOffSessionPaymentAttemptFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.off_session_payment.attempt_failed", callback)
}

// OnV2PaymentsOffSessionPaymentAttemptStarted registers a callback to handle notifications about the "v2.payments.off_session_payment.attempt_started" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsOffSessionPaymentAttemptStarted(callback func(ctx context.Context, notif *V2PaymentsOffSessionPaymentAttemptStartedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.off_session_payment.attempt_started", callback)
}

// OnV2PaymentsOffSessionPaymentCanceled registers a callback to handle notifications about the "v2.payments.off_session_payment.canceled" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsOffSessionPaymentCanceled(callback func(ctx context.Context, notif *V2PaymentsOffSessionPaymentCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.off_session_payment.canceled", callback)
}

// OnV2PaymentsOffSessionPaymentCreated registers a callback to handle notifications about the "v2.payments.off_session_payment.created" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsOffSessionPaymentCreated(callback func(ctx context.Context, notif *V2PaymentsOffSessionPaymentCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.off_session_payment.created", callback)
}

// OnV2PaymentsOffSessionPaymentFailed registers a callback to handle notifications about the "v2.payments.off_session_payment.failed" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsOffSessionPaymentFailed(callback func(ctx context.Context, notif *V2PaymentsOffSessionPaymentFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.off_session_payment.failed", callback)
}

// OnV2PaymentsOffSessionPaymentPaused registers a callback to handle notifications about the "v2.payments.off_session_payment.paused" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsOffSessionPaymentPaused(callback func(ctx context.Context, notif *V2PaymentsOffSessionPaymentPausedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.off_session_payment.paused", callback)
}

// OnV2PaymentsOffSessionPaymentResumed registers a callback to handle notifications about the "v2.payments.off_session_payment.resumed" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsOffSessionPaymentResumed(callback func(ctx context.Context, notif *V2PaymentsOffSessionPaymentResumedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.off_session_payment.resumed", callback)
}

// OnV2PaymentsOffSessionPaymentSucceeded registers a callback to handle notifications about the "v2.payments.off_session_payment.succeeded" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsOffSessionPaymentSucceeded(callback func(ctx context.Context, notif *V2PaymentsOffSessionPaymentSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.off_session_payment.succeeded", callback)
}

// OnV2PaymentsSettlementAllocationIntentCanceled registers a callback to handle notifications about the "v2.payments.settlement_allocation_intent.canceled" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsSettlementAllocationIntentCanceled(callback func(ctx context.Context, notif *V2PaymentsSettlementAllocationIntentCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.settlement_allocation_intent.canceled", callback)
}

// OnV2PaymentsSettlementAllocationIntentCreated registers a callback to handle notifications about the "v2.payments.settlement_allocation_intent.created" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsSettlementAllocationIntentCreated(callback func(ctx context.Context, notif *V2PaymentsSettlementAllocationIntentCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.settlement_allocation_intent.created", callback)
}

// OnV2PaymentsSettlementAllocationIntentErrored registers a callback to handle notifications about the "v2.payments.settlement_allocation_intent.errored" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsSettlementAllocationIntentErrored(callback func(ctx context.Context, notif *V2PaymentsSettlementAllocationIntentErroredEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.settlement_allocation_intent.errored", callback)
}

// OnV2PaymentsSettlementAllocationIntentFundsNotReceived registers a callback to handle notifications about the "v2.payments.settlement_allocation_intent.funds_not_received" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsSettlementAllocationIntentFundsNotReceived(callback func(ctx context.Context, notif *V2PaymentsSettlementAllocationIntentFundsNotReceivedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.settlement_allocation_intent.funds_not_received", callback)
}

// OnV2PaymentsSettlementAllocationIntentMatched registers a callback to handle notifications about the "v2.payments.settlement_allocation_intent.matched" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsSettlementAllocationIntentMatched(callback func(ctx context.Context, notif *V2PaymentsSettlementAllocationIntentMatchedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.settlement_allocation_intent.matched", callback)
}

// OnV2PaymentsSettlementAllocationIntentNotFound registers a callback to handle notifications about the "v2.payments.settlement_allocation_intent.not_found" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsSettlementAllocationIntentNotFound(callback func(ctx context.Context, notif *V2PaymentsSettlementAllocationIntentNotFoundEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.settlement_allocation_intent.not_found", callback)
}

// OnV2PaymentsSettlementAllocationIntentSettled registers a callback to handle notifications about the "v2.payments.settlement_allocation_intent.settled" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsSettlementAllocationIntentSettled(callback func(ctx context.Context, notif *V2PaymentsSettlementAllocationIntentSettledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.settlement_allocation_intent.settled", callback)
}

// OnV2PaymentsSettlementAllocationIntentSubmitted registers a callback to handle notifications about the "v2.payments.settlement_allocation_intent.submitted" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsSettlementAllocationIntentSubmitted(callback func(ctx context.Context, notif *V2PaymentsSettlementAllocationIntentSubmittedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.settlement_allocation_intent.submitted", callback)
}

// OnV2PaymentsSettlementAllocationIntentSplitCanceled registers a callback to handle notifications about the "v2.payments.settlement_allocation_intent_split.canceled" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsSettlementAllocationIntentSplitCanceled(callback func(ctx context.Context, notif *V2PaymentsSettlementAllocationIntentSplitCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.settlement_allocation_intent_split.canceled", callback)
}

// OnV2PaymentsSettlementAllocationIntentSplitCreated registers a callback to handle notifications about the "v2.payments.settlement_allocation_intent_split.created" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsSettlementAllocationIntentSplitCreated(callback func(ctx context.Context, notif *V2PaymentsSettlementAllocationIntentSplitCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.settlement_allocation_intent_split.created", callback)
}

// OnV2PaymentsSettlementAllocationIntentSplitSettled registers a callback to handle notifications about the "v2.payments.settlement_allocation_intent_split.settled" event.
func (h *eventNotificationHandlerBase) OnV2PaymentsSettlementAllocationIntentSplitSettled(callback func(ctx context.Context, notif *V2PaymentsSettlementAllocationIntentSplitSettledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.payments.settlement_allocation_intent_split.settled", callback)
}

// OnV2ReportingReportRunCreated registers a callback to handle notifications about the "v2.reporting.report_run.created" event.
func (h *eventNotificationHandlerBase) OnV2ReportingReportRunCreated(callback func(ctx context.Context, notif *V2ReportingReportRunCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.reporting.report_run.created", callback)
}

// OnV2ReportingReportRunFailed registers a callback to handle notifications about the "v2.reporting.report_run.failed" event.
func (h *eventNotificationHandlerBase) OnV2ReportingReportRunFailed(callback func(ctx context.Context, notif *V2ReportingReportRunFailedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.reporting.report_run.failed", callback)
}

// OnV2ReportingReportRunSucceeded registers a callback to handle notifications about the "v2.reporting.report_run.succeeded" event.
func (h *eventNotificationHandlerBase) OnV2ReportingReportRunSucceeded(callback func(ctx context.Context, notif *V2ReportingReportRunSucceededEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.reporting.report_run.succeeded", callback)
}

// OnV2ReportingReportRunUpdated registers a callback to handle notifications about the "v2.reporting.report_run.updated" event.
func (h *eventNotificationHandlerBase) OnV2ReportingReportRunUpdated(callback func(ctx context.Context, notif *V2ReportingReportRunUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(h, "v2.reporting.report_run.updated", callback)
}

// OnV2RiskEvaluationOutcomeDelinquencyReady registers a callback to handle notifications about the "v2.risk.evaluation_outcome.delinquency_ready" event.
func (h *eventNotificationHandlerBase) OnV2RiskEvaluationOutcomeDelinquencyReady(callback func(ctx context.Context, notif *V2RiskEvaluationOutcomeDelinquencyReadyEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.risk.evaluation_outcome.delinquency_ready", callback)
}

// OnV2SignalsAccountEvaluationComplete registers a callback to handle notifications about the "v2.signals.account_evaluation.complete" event.
func (h *eventNotificationHandlerBase) OnV2SignalsAccountEvaluationComplete(callback func(ctx context.Context, notif *V2SignalsAccountEvaluationCompleteEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.signals.account_evaluation.complete", callback)
}

// OnV2SignalsAccountSignalCustomerRiskReady registers a callback to handle notifications about the "v2.signals.account_signal.customer_risk_ready" event.
func (h *eventNotificationHandlerBase) OnV2SignalsAccountSignalCustomerRiskReady(callback func(ctx context.Context, notif *V2SignalsAccountSignalCustomerRiskReadyEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.signals.account_signal.customer_risk_ready", callback)
}

// OnV2SignalsAccountSignalFraudulentMerchantReady registers a callback to handle notifications about the "v2.signals.account_signal.fraudulent_merchant_ready" event.
func (h *eventNotificationHandlerBase) OnV2SignalsAccountSignalFraudulentMerchantReady(callback func(ctx context.Context, notif *V2SignalsAccountSignalFraudulentMerchantReadyEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.signals.account_signal.fraudulent_merchant_ready", callback)
}

// OnV2SignalsAccountSignalFraudulentWebsiteReady registers a callback to handle notifications about the "v2.signals.account_signal.fraudulent_website_ready" event.
func (h *eventNotificationHandlerBase) OnV2SignalsAccountSignalFraudulentWebsiteReady(callback func(ctx context.Context, notif *V2SignalsAccountSignalFraudulentWebsiteReadyEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.signals.account_signal.fraudulent_website_ready", callback)
}

// OnV2SignalsAccountSignalMerchantDelinquencyReady registers a callback to handle notifications about the "v2.signals.account_signal.merchant_delinquency_ready" event.
func (h *eventNotificationHandlerBase) OnV2SignalsAccountSignalMerchantDelinquencyReady(callback func(ctx context.Context, notif *V2SignalsAccountSignalMerchantDelinquencyReadyEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.signals.account_signal.merchant_delinquency_ready", callback)
}

// OnV2SignalsAccountSignalPaymentDelinquencyExposureReady registers a callback to handle notifications about the "v2.signals.account_signal.payment_delinquency_exposure_ready" event.
func (h *eventNotificationHandlerBase) OnV2SignalsAccountSignalPaymentDelinquencyExposureReady(callback func(ctx context.Context, notif *V2SignalsAccountSignalPaymentDelinquencyExposureReadyEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.signals.account_signal.payment_delinquency_exposure_ready", callback)
}

// OnV2SignalsPaymentRetryEvaluationCanceled registers a callback to handle notifications about the "v2.signals.payment_retry_evaluation.canceled" event.
func (h *eventNotificationHandlerBase) OnV2SignalsPaymentRetryEvaluationCanceled(callback func(ctx context.Context, notif *V2SignalsPaymentRetryEvaluationCanceledEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.signals.payment_retry_evaluation.canceled", callback)
}

// OnV2SignalsPaymentRetryEvaluationCompleted registers a callback to handle notifications about the "v2.signals.payment_retry_evaluation.completed" event.
func (h *eventNotificationHandlerBase) OnV2SignalsPaymentRetryEvaluationCompleted(callback func(ctx context.Context, notif *V2SignalsPaymentRetryEvaluationCompletedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.signals.payment_retry_evaluation.completed", callback)
}

// OnV2SignalsPaymentRetryEvaluationCreated registers a callback to handle notifications about the "v2.signals.payment_retry_evaluation.created" event.
func (h *eventNotificationHandlerBase) OnV2SignalsPaymentRetryEvaluationCreated(callback func(ctx context.Context, notif *V2SignalsPaymentRetryEvaluationCreatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.signals.payment_retry_evaluation.created", callback)
}

// OnV2SignalsPaymentRetryEvaluationExpired registers a callback to handle notifications about the "v2.signals.payment_retry_evaluation.expired" event.
func (h *eventNotificationHandlerBase) OnV2SignalsPaymentRetryEvaluationExpired(callback func(ctx context.Context, notif *V2SignalsPaymentRetryEvaluationExpiredEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.signals.payment_retry_evaluation.expired", callback)
}

// OnV2SignalsPaymentRetryEvaluationUpdated registers a callback to handle notifications about the "v2.signals.payment_retry_evaluation.updated" event.
func (h *eventNotificationHandlerBase) OnV2SignalsPaymentRetryEvaluationUpdated(callback func(ctx context.Context, notif *V2SignalsPaymentRetryEvaluationUpdatedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.signals.payment_retry_evaluation.updated", callback)
}

// OnV2SignalsPaymentRetryEvaluationsRetryRecommended registers a callback to handle notifications about the "v2.signals.payment_retry_evaluations.retry_recommended" event.
func (h *eventNotificationHandlerBase) OnV2SignalsPaymentRetryEvaluationsRetryRecommended(callback func(ctx context.Context, notif *V2SignalsPaymentRetryEvaluationsRetryRecommendedEventNotification, client *Client) error) error {
	return registerTypedHandler(
		h, "v2.signals.payment_retry_evaluations.retry_recommended", callback)
}

// event-handler-methods: The end of the section generated from our OpenAPI spec

// Handle processes an incoming webhook payload by routing it to the appropriate CallbackFunc (or the FallbackCallbackFunc if none is available).
func (h *EventNotificationHandler) Handle(ctx context.Context, webhookBody []byte, sigHeader string) error {
	// intentionally not worried about concurrency because we expect all registrations to happen
	// synchronously on startup, so it'll only be read after it's done being written.
	h.hasHandledEvent = true

	notif, err := h.client.ParseEventNotification(webhookBody, sigHeader, h.webhookSecret)
	if err != nil {
		return err
	}

	return h.dispatch(ctx, notif)
}

func (h *eventNotificationHandlerBase) dispatch(ctx context.Context, notif EventNotificationContainer) error {
	n := notif.GetEventNotification()
	eventType := n.Type

	// Create a new client with the event's context instead of modifying the shared backend
	// This makes the code thread-safe for parallel webhook processing
	stripeContext := ""
	if c := n.Context.StringPtr(); c != nil {
		stripeContext = *c
	}
	scoped := h.client.withStripeContext(stripeContext)
	clientWithContext := &scoped

	if h.preHandleFunc != nil {
		shouldContinue, err := h.preHandleFunc(ctx, notif, clientWithContext)
		if err != nil {
			return err
		}
		if !shouldContinue {
			return nil
		}
	}

	callback, ok := h.eventHandlers[eventType]
	if !ok {
		_, isUnknownEventType := notif.(*UnknownEventNotification)
		details := UnhandledNotificationDetails{
			IsKnownEventType: !isUnknownEventType,
		}
		return h.fallbackCallback(ctx, notif, clientWithContext, details)
	}

	return callback(ctx, notif, clientWithContext)
}

// EventNotificationHandlerWithoutVerification routes incoming Stripe event
// notifications to registered handlers without verifying webhook signatures.
// Intended for pre-authenticated channels like AWS EventBridge, Azure Event Grid,
// or your own pre-authenticated event queue.
//
// Use NewEventNotificationHandlerWithoutVerification to create an instance.
type EventNotificationHandlerWithoutVerification struct {
	*eventNotificationHandlerBase
}

// NewEventNotificationHandlerWithoutVerification creates a handler that processes
// events without webhook signature verification.
func NewEventNotificationHandlerWithoutVerification(client *Client, fallbackCallback FallbackCallbackFunc) *EventNotificationHandlerWithoutVerification {
	return &EventNotificationHandlerWithoutVerification{
		eventNotificationHandlerBase: newEventNotificationHandlerBase(client, fallbackCallback),
	}
}

// Handle processes an incoming webhook payload without signature verification,
// routing it to the appropriate CallbackFunc (or the FallbackCallbackFunc if none is available).
func (h *EventNotificationHandlerWithoutVerification) Handle(ctx context.Context, webhookBody []byte) error {
	h.hasHandledEvent = true

	notif, err := h.client.ParseEventNotificationWithoutVerification(webhookBody)
	if err != nil {
		return err
	}

	return h.dispatch(ctx, notif)
}
