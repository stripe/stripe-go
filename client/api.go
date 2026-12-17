//
//
// File generated from our OpenAPI spec
//
//

// Package client provides a Stripe client for invoking APIs across all resources
//
// Deprecated: This package is deprecated. All functionality of [API] is now available in [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
package client

import (
	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/account"
	"github.com/stripe/stripe-go/v87/accountlink"
	"github.com/stripe/stripe-go/v87/accountnotice"
	"github.com/stripe/stripe-go/v87/accountsession"
	"github.com/stripe/stripe-go/v87/accountsignals"
	"github.com/stripe/stripe-go/v87/applepaydomain"
	"github.com/stripe/stripe-go/v87/applicationfee"
	appsinstall "github.com/stripe/stripe-go/v87/apps/install"
	appssecret "github.com/stripe/stripe-go/v87/apps/secret"
	"github.com/stripe/stripe-go/v87/balance"
	"github.com/stripe/stripe-go/v87/balancesettings"
	"github.com/stripe/stripe-go/v87/balancetransaction"
	"github.com/stripe/stripe-go/v87/balancetransfer"
	"github.com/stripe/stripe-go/v87/bankaccount"
	billingalert "github.com/stripe/stripe-go/v87/billing/alert"
	billingalertnotification "github.com/stripe/stripe-go/v87/billing/alertnotification"
	billinganalyticsmeterusage "github.com/stripe/stripe-go/v87/billing/analytics/meterusage"
	billingcreditbalancesummary "github.com/stripe/stripe-go/v87/billing/creditbalancesummary"
	billingcreditbalancetransaction "github.com/stripe/stripe-go/v87/billing/creditbalancetransaction"
	billingcreditgrant "github.com/stripe/stripe-go/v87/billing/creditgrant"
	billingfeedbackoption "github.com/stripe/stripe-go/v87/billing/feedbackoption"
	billingmeter "github.com/stripe/stripe-go/v87/billing/meter"
	billingmeterevent "github.com/stripe/stripe-go/v87/billing/meterevent"
	billingmetereventadjustment "github.com/stripe/stripe-go/v87/billing/metereventadjustment"
	billingmetereventsummary "github.com/stripe/stripe-go/v87/billing/metereventsummary"
	billingportalconfiguration "github.com/stripe/stripe-go/v87/billingportal/configuration"
	billingportalsession "github.com/stripe/stripe-go/v87/billingportal/session"
	"github.com/stripe/stripe-go/v87/capability"
	capitalfinancingoffer "github.com/stripe/stripe-go/v87/capital/financingoffer"
	capitalfinancingsummary "github.com/stripe/stripe-go/v87/capital/financingsummary"
	capitalfinancingtransaction "github.com/stripe/stripe-go/v87/capital/financingtransaction"
	"github.com/stripe/stripe-go/v87/card"
	"github.com/stripe/stripe-go/v87/cashbalance"
	"github.com/stripe/stripe-go/v87/charge"
	checkoutsession "github.com/stripe/stripe-go/v87/checkout/session"
	climateorder "github.com/stripe/stripe-go/v87/climate/order"
	climateproduct "github.com/stripe/stripe-go/v87/climate/product"
	climatesupplier "github.com/stripe/stripe-go/v87/climate/supplier"
	"github.com/stripe/stripe-go/v87/confirmationtoken"
	"github.com/stripe/stripe-go/v87/countryspec"
	"github.com/stripe/stripe-go/v87/coupon"
	"github.com/stripe/stripe-go/v87/creditnote"
	cryptocustomer "github.com/stripe/stripe-go/v87/crypto/customer"
	cryptocustomerconsumerwallet "github.com/stripe/stripe-go/v87/crypto/customerconsumerwallet"
	cryptocustomerpaymenttoken "github.com/stripe/stripe-go/v87/crypto/customerpaymenttoken"
	cryptodepositaddress "github.com/stripe/stripe-go/v87/crypto/depositaddress"
	cryptoonrampsession "github.com/stripe/stripe-go/v87/crypto/onrampsession"
	cryptoonramptransactionlimits "github.com/stripe/stripe-go/v87/crypto/onramptransactionlimits"
	"github.com/stripe/stripe-go/v87/customer"
	"github.com/stripe/stripe-go/v87/customerbalancetransaction"
	"github.com/stripe/stripe-go/v87/customercashbalancetransaction"
	"github.com/stripe/stripe-go/v87/customersession"
	"github.com/stripe/stripe-go/v87/customertaxexemption"
	delegatedcheckoutorder "github.com/stripe/stripe-go/v87/delegatedcheckout/order"
	delegatedcheckoutrequestedsession "github.com/stripe/stripe-go/v87/delegatedcheckout/requestedsession"
	"github.com/stripe/stripe-go/v87/dispute"
	entitlementsactiveentitlement "github.com/stripe/stripe-go/v87/entitlements/activeentitlement"
	entitlementsfeature "github.com/stripe/stripe-go/v87/entitlements/feature"
	"github.com/stripe/stripe-go/v87/ephemeralkey"
	"github.com/stripe/stripe-go/v87/event"
	"github.com/stripe/stripe-go/v87/externalaccount"
	"github.com/stripe/stripe-go/v87/feerefund"
	"github.com/stripe/stripe-go/v87/file"
	"github.com/stripe/stripe-go/v87/filelink"
	financialconnectionsaccount "github.com/stripe/stripe-go/v87/financialconnections/account"
	financialconnectionsaccountinferredbalance "github.com/stripe/stripe-go/v87/financialconnections/accountinferredbalance"
	financialconnectionsauthorization "github.com/stripe/stripe-go/v87/financialconnections/authorization"
	financialconnectionsconsent "github.com/stripe/stripe-go/v87/financialconnections/consent"
	financialconnectionsinstitution "github.com/stripe/stripe-go/v87/financialconnections/institution"
	financialconnectionssession "github.com/stripe/stripe-go/v87/financialconnections/session"
	financialconnectionstransaction "github.com/stripe/stripe-go/v87/financialconnections/transaction"
	forwardingrequest "github.com/stripe/stripe-go/v87/forwarding/request"
	"github.com/stripe/stripe-go/v87/fxquote"
	"github.com/stripe/stripe-go/v87/giftcard"
	"github.com/stripe/stripe-go/v87/giftcardoperation"
	identityblocklistentry "github.com/stripe/stripe-go/v87/identity/blocklistentry"
	identityverificationreport "github.com/stripe/stripe-go/v87/identity/verificationreport"
	identityverificationsession "github.com/stripe/stripe-go/v87/identity/verificationsession"
	"github.com/stripe/stripe-go/v87/invoice"
	"github.com/stripe/stripe-go/v87/invoiceitem"
	"github.com/stripe/stripe-go/v87/invoicelineitem"
	"github.com/stripe/stripe-go/v87/invoicepayment"
	"github.com/stripe/stripe-go/v87/invoicerenderingtemplate"
	issuingauthorization "github.com/stripe/stripe-go/v87/issuing/authorization"
	issuingcard "github.com/stripe/stripe-go/v87/issuing/card"
	issuingcardholder "github.com/stripe/stripe-go/v87/issuing/cardholder"
	issuingcreditunderwritingrecord "github.com/stripe/stripe-go/v87/issuing/creditunderwritingrecord"
	issuingdispute "github.com/stripe/stripe-go/v87/issuing/dispute"
	issuingdisputesettlementdetail "github.com/stripe/stripe-go/v87/issuing/disputesettlementdetail"
	issuingfraudliabilitydebit "github.com/stripe/stripe-go/v87/issuing/fraudliabilitydebit"
	issuingpersonalizationdesign "github.com/stripe/stripe-go/v87/issuing/personalizationdesign"
	issuingphysicalbundle "github.com/stripe/stripe-go/v87/issuing/physicalbundle"
	issuingprogram "github.com/stripe/stripe-go/v87/issuing/program"
	issuingtoken "github.com/stripe/stripe-go/v87/issuing/token"
	issuingtransaction "github.com/stripe/stripe-go/v87/issuing/transaction"
	"github.com/stripe/stripe-go/v87/loginlink"
	"github.com/stripe/stripe-go/v87/mandate"
	"github.com/stripe/stripe-go/v87/margin"
	"github.com/stripe/stripe-go/v87/oauth"
	orchestrationpaymentattempt "github.com/stripe/stripe-go/v87/orchestration/paymentattempt"
	"github.com/stripe/stripe-go/v87/order"
	"github.com/stripe/stripe-go/v87/paymentattemptrecord"
	"github.com/stripe/stripe-go/v87/paymentintent"
	"github.com/stripe/stripe-go/v87/paymentintentamountdetailslineitem"
	"github.com/stripe/stripe-go/v87/paymentlink"
	"github.com/stripe/stripe-go/v87/paymentlocation"
	"github.com/stripe/stripe-go/v87/paymentlocationcapability"
	"github.com/stripe/stripe-go/v87/paymentmethod"
	"github.com/stripe/stripe-go/v87/paymentmethodconfiguration"
	"github.com/stripe/stripe-go/v87/paymentmethoddomain"
	"github.com/stripe/stripe-go/v87/paymentplan"
	"github.com/stripe/stripe-go/v87/paymentrecord"
	"github.com/stripe/stripe-go/v87/paymentsource"
	"github.com/stripe/stripe-go/v87/payout"
	"github.com/stripe/stripe-go/v87/person"
	"github.com/stripe/stripe-go/v87/plan"
	"github.com/stripe/stripe-go/v87/price"
	"github.com/stripe/stripe-go/v87/pricingexperiment"
	privacyredactionjob "github.com/stripe/stripe-go/v87/privacy/redactionjob"
	privacyredactionjobvalidationerror "github.com/stripe/stripe-go/v87/privacy/redactionjobvalidationerror"
	"github.com/stripe/stripe-go/v87/product"
	productcatalogtrialoffer "github.com/stripe/stripe-go/v87/productcatalog/trialoffer"
	"github.com/stripe/stripe-go/v87/productfeature"
	"github.com/stripe/stripe-go/v87/promotioncode"
	"github.com/stripe/stripe-go/v87/quote"
	"github.com/stripe/stripe-go/v87/quotepreviewinvoice"
	"github.com/stripe/stripe-go/v87/quotepreviewsubscriptionschedule"
	radaraccountevaluation "github.com/stripe/stripe-go/v87/radar/accountevaluation"
	radarbillingevaluation "github.com/stripe/stripe-go/v87/radar/billingevaluation"
	radarcustomerevaluation "github.com/stripe/stripe-go/v87/radar/customerevaluation"
	radarearlyfraudwarning "github.com/stripe/stripe-go/v87/radar/earlyfraudwarning"
	radarissuingauthorizationevaluation "github.com/stripe/stripe-go/v87/radar/issuingauthorizationevaluation"
	radarpaymentevaluation "github.com/stripe/stripe-go/v87/radar/paymentevaluation"
	radarvaluelist "github.com/stripe/stripe-go/v87/radar/valuelist"
	radarvaluelistitem "github.com/stripe/stripe-go/v87/radar/valuelistitem"
	"github.com/stripe/stripe-go/v87/refund"
	reportingreportrun "github.com/stripe/stripe-go/v87/reporting/reportrun"
	reportingreporttype "github.com/stripe/stripe-go/v87/reporting/reporttype"
	reservehold "github.com/stripe/stripe-go/v87/reserve/hold"
	reserveplan "github.com/stripe/stripe-go/v87/reserve/plan"
	reserverelease "github.com/stripe/stripe-go/v87/reserve/release"
	"github.com/stripe/stripe-go/v87/review"
	riskform "github.com/stripe/stripe-go/v87/risk/form"
	"github.com/stripe/stripe-go/v87/setupattempt"
	"github.com/stripe/stripe-go/v87/setupintent"
	sharedpaymentgrantedtoken "github.com/stripe/stripe-go/v87/sharedpayment/grantedtoken"
	sharedpaymentissuedtoken "github.com/stripe/stripe-go/v87/sharedpayment/issuedtoken"
	"github.com/stripe/stripe-go/v87/shippingrate"
	sigmascheduledqueryrun "github.com/stripe/stripe-go/v87/sigma/scheduledqueryrun"
	"github.com/stripe/stripe-go/v87/source"
	"github.com/stripe/stripe-go/v87/sourcetransaction"
	"github.com/stripe/stripe-go/v87/subscription"
	"github.com/stripe/stripe-go/v87/subscriptionitem"
	"github.com/stripe/stripe-go/v87/subscriptionschedule"
	taxassociation "github.com/stripe/stripe-go/v87/tax/association"
	taxcalculation "github.com/stripe/stripe-go/v87/tax/calculation"
	taxcertificate "github.com/stripe/stripe-go/v87/tax/certificate"
	taxform "github.com/stripe/stripe-go/v87/tax/form"
	taxlocation "github.com/stripe/stripe-go/v87/tax/location"
	taxregistration "github.com/stripe/stripe-go/v87/tax/registration"
	taxsettings "github.com/stripe/stripe-go/v87/tax/settings"
	taxtransaction "github.com/stripe/stripe-go/v87/tax/transaction"
	"github.com/stripe/stripe-go/v87/taxcode"
	"github.com/stripe/stripe-go/v87/taxfund"
	"github.com/stripe/stripe-go/v87/taxid"
	"github.com/stripe/stripe-go/v87/taxrate"
	terminalconfiguration "github.com/stripe/stripe-go/v87/terminal/configuration"
	terminalconnectiontoken "github.com/stripe/stripe-go/v87/terminal/connectiontoken"
	terminaldeployplan "github.com/stripe/stripe-go/v87/terminal/deployplan"
	terminaldeviceasset "github.com/stripe/stripe-go/v87/terminal/deviceasset"
	terminaldeviceassetversion "github.com/stripe/stripe-go/v87/terminal/deviceassetversion"
	terminaldevicedeploygroup "github.com/stripe/stripe-go/v87/terminal/devicedeploygroup"
	terminallocation "github.com/stripe/stripe-go/v87/terminal/location"
	terminalonboardinglink "github.com/stripe/stripe-go/v87/terminal/onboardinglink"
	terminalreader "github.com/stripe/stripe-go/v87/terminal/reader"
	terminalreadercollecteddata "github.com/stripe/stripe-go/v87/terminal/readercollecteddata"
	testhelperscapitalfinancingoffer "github.com/stripe/stripe-go/v87/testhelpers/capital/financingoffer"
	testhelpersconfirmationtoken "github.com/stripe/stripe-go/v87/testhelpers/confirmationtoken"
	testhelperscustomer "github.com/stripe/stripe-go/v87/testhelpers/customer"
	testhelpersissuingauthorization "github.com/stripe/stripe-go/v87/testhelpers/issuing/authorization"
	testhelpersissuingcard "github.com/stripe/stripe-go/v87/testhelpers/issuing/card"
	testhelpersissuingdispute "github.com/stripe/stripe-go/v87/testhelpers/issuing/dispute"
	testhelpersissuingpersonalizationdesign "github.com/stripe/stripe-go/v87/testhelpers/issuing/personalizationdesign"
	testhelpersissuingtransaction "github.com/stripe/stripe-go/v87/testhelpers/issuing/transaction"
	testhelperspaymentintent "github.com/stripe/stripe-go/v87/testhelpers/paymentintent"
	testhelpersrefund "github.com/stripe/stripe-go/v87/testhelpers/refund"
	testhelperssharedpaymentgrantedtoken "github.com/stripe/stripe-go/v87/testhelpers/sharedpayment/grantedtoken"
	testhelpersterminalreader "github.com/stripe/stripe-go/v87/testhelpers/terminal/reader"
	testhelperstestclock "github.com/stripe/stripe-go/v87/testhelpers/testclock"
	testhelperstreasuryinboundtransfer "github.com/stripe/stripe-go/v87/testhelpers/treasury/inboundtransfer"
	testhelperstreasuryoutboundpayment "github.com/stripe/stripe-go/v87/testhelpers/treasury/outboundpayment"
	testhelperstreasuryoutboundtransfer "github.com/stripe/stripe-go/v87/testhelpers/treasury/outboundtransfer"
	testhelperstreasuryreceivedcredit "github.com/stripe/stripe-go/v87/testhelpers/treasury/receivedcredit"
	testhelperstreasuryreceiveddebit "github.com/stripe/stripe-go/v87/testhelpers/treasury/receiveddebit"
	threedsecureauthentication "github.com/stripe/stripe-go/v87/threedsecure/authentication"
	"github.com/stripe/stripe-go/v87/token"
	"github.com/stripe/stripe-go/v87/topup"
	"github.com/stripe/stripe-go/v87/transfer"
	"github.com/stripe/stripe-go/v87/transferreversal"
	treasurycreditreversal "github.com/stripe/stripe-go/v87/treasury/creditreversal"
	treasurydebitreversal "github.com/stripe/stripe-go/v87/treasury/debitreversal"
	treasuryfinancialaccount "github.com/stripe/stripe-go/v87/treasury/financialaccount"
	treasuryinboundtransfer "github.com/stripe/stripe-go/v87/treasury/inboundtransfer"
	treasuryoutboundpayment "github.com/stripe/stripe-go/v87/treasury/outboundpayment"
	treasuryoutboundtransfer "github.com/stripe/stripe-go/v87/treasury/outboundtransfer"
	treasuryreceivedcredit "github.com/stripe/stripe-go/v87/treasury/receivedcredit"
	treasuryreceiveddebit "github.com/stripe/stripe-go/v87/treasury/receiveddebit"
	treasurytransaction "github.com/stripe/stripe-go/v87/treasury/transaction"
	treasurytransactionentry "github.com/stripe/stripe-go/v87/treasury/transactionentry"
	v2billingbillsetting "github.com/stripe/stripe-go/v87/v2/billing/billsetting"
	v2billingbillsettingsversion "github.com/stripe/stripe-go/v87/v2/billing/billsettings/version"
	v2billingcollectionsetting "github.com/stripe/stripe-go/v87/v2/billing/collectionsetting"
	v2billingcollectionsettingsversion "github.com/stripe/stripe-go/v87/v2/billing/collectionsettings/version"
	v2billingcontract "github.com/stripe/stripe-go/v87/v2/billing/contract"
	v2billingcontractsterm "github.com/stripe/stripe-go/v87/v2/billing/contracts/term"
	v2billingcontractstermsquantitychange "github.com/stripe/stripe-go/v87/v2/billing/contracts/terms/quantitychange"
	v2billingcustompricingunit "github.com/stripe/stripe-go/v87/v2/billing/custompricingunit"
	v2billinggroup "github.com/stripe/stripe-go/v87/v2/billing/group"
	v2billinggroupsinvoice "github.com/stripe/stripe-go/v87/v2/billing/groups/invoice"
	v2billinggroupsspendmodifierrule "github.com/stripe/stripe-go/v87/v2/billing/groups/spendmodifierrule"
	v2billingintent "github.com/stripe/stripe-go/v87/v2/billing/intent"
	v2billingintentsaction "github.com/stripe/stripe-go/v87/v2/billing/intents/action"
	v2billinglicenseditem "github.com/stripe/stripe-go/v87/v2/billing/licenseditem"
	v2billinglicensefee "github.com/stripe/stripe-go/v87/v2/billing/licensefee"
	v2billinglicensefeesversion "github.com/stripe/stripe-go/v87/v2/billing/licensefees/version"
	v2billingmetereditem "github.com/stripe/stripe-go/v87/v2/billing/metereditem"
	v2billingmeterevent "github.com/stripe/stripe-go/v87/v2/billing/meterevent"
	v2billingmetereventadjustment "github.com/stripe/stripe-go/v87/v2/billing/metereventadjustment"
	v2billingmetereventsession "github.com/stripe/stripe-go/v87/v2/billing/metereventsession"
	v2billingmetereventstream "github.com/stripe/stripe-go/v87/v2/billing/metereventstream"
	v2billingonetimeitem "github.com/stripe/stripe-go/v87/v2/billing/onetimeitem"
	v2billingpricingplan "github.com/stripe/stripe-go/v87/v2/billing/pricingplan"
	v2billingpricingplanscomponent "github.com/stripe/stripe-go/v87/v2/billing/pricingplans/component"
	v2billingpricingplansversion "github.com/stripe/stripe-go/v87/v2/billing/pricingplans/version"
	v2billingpricingplansubscription "github.com/stripe/stripe-go/v87/v2/billing/pricingplansubscription"
	v2billingprofile "github.com/stripe/stripe-go/v87/v2/billing/profile"
	v2billingratecard "github.com/stripe/stripe-go/v87/v2/billing/ratecard"
	v2billingratecardscustompricingunitoveragerate "github.com/stripe/stripe-go/v87/v2/billing/ratecards/custompricingunitoveragerate"
	v2billingratecardsrate "github.com/stripe/stripe-go/v87/v2/billing/ratecards/rate"
	v2billingratecardsversion "github.com/stripe/stripe-go/v87/v2/billing/ratecards/version"
	v2billingratecardsubscription "github.com/stripe/stripe-go/v87/v2/billing/ratecardsubscription"
	v2billingserviceaction "github.com/stripe/stripe-go/v87/v2/billing/serviceaction"
	v2coreaccount "github.com/stripe/stripe-go/v87/v2/core/account"
	v2coreaccountevaluation "github.com/stripe/stripe-go/v87/v2/core/accountevaluation"
	v2coreaccountlink "github.com/stripe/stripe-go/v87/v2/core/accountlink"
	v2coreaccountsmerge "github.com/stripe/stripe-go/v87/v2/core/accounts/merge"
	v2coreaccountsperson "github.com/stripe/stripe-go/v87/v2/core/accounts/person"
	v2coreaccountspersontoken "github.com/stripe/stripe-go/v87/v2/core/accounts/persontoken"
	v2coreaccountsession "github.com/stripe/stripe-go/v87/v2/core/accountsession"
	v2coreaccounttoken "github.com/stripe/stripe-go/v87/v2/core/accounttoken"
	v2coreapprovalrequest "github.com/stripe/stripe-go/v87/v2/core/approvalrequest"
	v2corebatchjob "github.com/stripe/stripe-go/v87/v2/core/batchjob"
	v2coreclaimablesandbox "github.com/stripe/stripe-go/v87/v2/core/claimablesandbox"
	v2coreconnectionsession "github.com/stripe/stripe-go/v87/v2/core/connectionsession"
	v2coreevent "github.com/stripe/stripe-go/v87/v2/core/event"
	v2coreeventdestination "github.com/stripe/stripe-go/v87/v2/core/eventdestination"
	v2corefeebatch "github.com/stripe/stripe-go/v87/v2/core/feebatch"
	v2corefeeentry "github.com/stripe/stripe-go/v87/v2/core/feeentry"
	v2corehealthalert "github.com/stripe/stripe-go/v87/v2/core/health/alert"
	v2corehealthalertshistory "github.com/stripe/stripe-go/v87/v2/core/health/alerts/history"
	v2corevaultgbbankaccount "github.com/stripe/stripe-go/v87/v2/core/vault/gbbankaccount"
	v2corevaultnetworktoken "github.com/stripe/stripe-go/v87/v2/core/vault/networktoken"
	v2corevaultoutboundroute "github.com/stripe/stripe-go/v87/v2/core/vault/outboundroute"
	v2corevaultusbankaccount "github.com/stripe/stripe-go/v87/v2/core/vault/usbankaccount"
	v2dataanalyticsmetricquery "github.com/stripe/stripe-go/v87/v2/data/analytics/metricquery"
	v2dataoperation "github.com/stripe/stripe-go/v87/v2/data/operation"
	v2dataqueryrun "github.com/stripe/stripe-go/v87/v2/data/queryrun"
	v2datareport "github.com/stripe/stripe-go/v87/v2/data/report"
	v2datareportingqueryrun "github.com/stripe/stripe-go/v87/v2/data/reporting/queryrun"
	v2datareportrun "github.com/stripe/stripe-go/v87/v2/data/reportrun"
	v2dataschema "github.com/stripe/stripe-go/v87/v2/data/schema"
	v2extendextension "github.com/stripe/stripe-go/v87/v2/extend/extension"
	v2extendextensionsversion "github.com/stripe/stripe-go/v87/v2/extend/extensions/version"
	v2extendobjectdefinition "github.com/stripe/stripe-go/v87/v2/extend/objectdefinition"
	v2extendobjectdefinitionsversion "github.com/stripe/stripe-go/v87/v2/extend/objectdefinitions/version"
	v2extendworkflow "github.com/stripe/stripe-go/v87/v2/extend/workflow"
	v2extendworkflowrun "github.com/stripe/stripe-go/v87/v2/extend/workflowrun"
	v2iamactivitylog "github.com/stripe/stripe-go/v87/v2/iam/activitylog"
	v2iamapikey "github.com/stripe/stripe-go/v87/v2/iam/apikey"
	v2moneymanagementadjustment "github.com/stripe/stripe-go/v87/v2/moneymanagement/adjustment"
	v2moneymanagementcurrencyconversion "github.com/stripe/stripe-go/v87/v2/moneymanagement/currencyconversion"
	v2moneymanagementdebitdispute "github.com/stripe/stripe-go/v87/v2/moneymanagement/debitdispute"
	v2moneymanagementdispute "github.com/stripe/stripe-go/v87/v2/moneymanagement/dispute"
	v2moneymanagementdisputeadjustment "github.com/stripe/stripe-go/v87/v2/moneymanagement/disputeadjustment"
	v2moneymanagementearnedcredit "github.com/stripe/stripe-go/v87/v2/moneymanagement/earnedcredit"
	v2moneymanagementfinancialaccount "github.com/stripe/stripe-go/v87/v2/moneymanagement/financialaccount"
	v2moneymanagementfinancialaccountsstatement "github.com/stripe/stripe-go/v87/v2/moneymanagement/financialaccounts/statement"
	v2moneymanagementfinancialaccountswalletexport "github.com/stripe/stripe-go/v87/v2/moneymanagement/financialaccounts/walletexport"
	v2moneymanagementfinancialaddress "github.com/stripe/stripe-go/v87/v2/moneymanagement/financialaddress"
	v2moneymanagementfundingintent "github.com/stripe/stripe-go/v87/v2/moneymanagement/fundingintent"
	v2moneymanagementfundingsession "github.com/stripe/stripe-go/v87/v2/moneymanagement/fundingsession"
	v2moneymanagementinboundfunding "github.com/stripe/stripe-go/v87/v2/moneymanagement/inboundfunding"
	v2moneymanagementinboundtransfer "github.com/stripe/stripe-go/v87/v2/moneymanagement/inboundtransfer"
	v2moneymanagementinboundtransfermandate "github.com/stripe/stripe-go/v87/v2/moneymanagement/inboundtransfermandate"
	v2moneymanagementoutboundpayment "github.com/stripe/stripe-go/v87/v2/moneymanagement/outboundpayment"
	v2moneymanagementoutboundpaymentquote "github.com/stripe/stripe-go/v87/v2/moneymanagement/outboundpaymentquote"
	v2moneymanagementoutboundsetupintent "github.com/stripe/stripe-go/v87/v2/moneymanagement/outboundsetupintent"
	v2moneymanagementoutboundtransfer "github.com/stripe/stripe-go/v87/v2/moneymanagement/outboundtransfer"
	v2moneymanagementpayoutintent "github.com/stripe/stripe-go/v87/v2/moneymanagement/payoutintent"
	v2moneymanagementpayoutmethod "github.com/stripe/stripe-go/v87/v2/moneymanagement/payoutmethod"
	v2moneymanagementpayoutmethodsbankaccountspec "github.com/stripe/stripe-go/v87/v2/moneymanagement/payoutmethodsbankaccountspec"
	v2moneymanagementreceivedcredit "github.com/stripe/stripe-go/v87/v2/moneymanagement/receivedcredit"
	v2moneymanagementreceiveddebit "github.com/stripe/stripe-go/v87/v2/moneymanagement/receiveddebit"
	v2moneymanagementreceiveddebitmandate "github.com/stripe/stripe-go/v87/v2/moneymanagement/receiveddebitmandate"
	v2moneymanagementrecipientverification "github.com/stripe/stripe-go/v87/v2/moneymanagement/recipientverification"
	v2moneymanagementrewardprogram "github.com/stripe/stripe-go/v87/v2/moneymanagement/rewardprogram"
	v2moneymanagementrewardprogramenrollment "github.com/stripe/stripe-go/v87/v2/moneymanagement/rewardprogramenrollment"
	v2moneymanagementrewardprogramsrule "github.com/stripe/stripe-go/v87/v2/moneymanagement/rewardprograms/rule"
	v2moneymanagementspendingmandate "github.com/stripe/stripe-go/v87/v2/moneymanagement/spendingmandate"
	v2moneymanagementtesthelper "github.com/stripe/stripe-go/v87/v2/moneymanagement/testhelper"
	v2moneymanagementtesthelpersfinancialaddress "github.com/stripe/stripe-go/v87/v2/moneymanagement/testhelpers/financialaddress"
	v2moneymanagementtransaction "github.com/stripe/stripe-go/v87/v2/moneymanagement/transaction"
	v2moneymanagementtransactionentry "github.com/stripe/stripe-go/v87/v2/moneymanagement/transactionentry"
	v2networkbusinessprofile "github.com/stripe/stripe-go/v87/v2/network/businessprofile"
	v2orchestratedcommerceagreement "github.com/stripe/stripe-go/v87/v2/orchestratedcommerce/agreement"
	v2paymentsoffsessionpayment "github.com/stripe/stripe-go/v87/v2/payments/offsessionpayment"
	v2paymentssettlementallocationintent "github.com/stripe/stripe-go/v87/v2/payments/settlementallocationintent"
	v2paymentssettlementallocationintentssplit "github.com/stripe/stripe-go/v87/v2/payments/settlementallocationintents/split"
	v2provisioningcatalogprovider "github.com/stripe/stripe-go/v87/v2/provisioning/catalog/provider"
	v2provisioningcatalogservice "github.com/stripe/stripe-go/v87/v2/provisioning/catalog/service"
	v2provisioningeligibility "github.com/stripe/stripe-go/v87/v2/provisioning/eligibility"
	v2provisioningpaymentmethodrequest "github.com/stripe/stripe-go/v87/v2/provisioning/paymentmethodrequest"
	v2provisioningpaymentprofile "github.com/stripe/stripe-go/v87/v2/provisioning/paymentprofile"
	v2provisioningproject "github.com/stripe/stripe-go/v87/v2/provisioning/project"
	v2provisioningproviderconnection "github.com/stripe/stripe-go/v87/v2/provisioning/providerconnection"
	v2provisioningproviderconnectionrequest "github.com/stripe/stripe-go/v87/v2/provisioning/providerconnectionrequest"
	v2provisioningresource "github.com/stripe/stripe-go/v87/v2/provisioning/resource"
	v2reportingreport "github.com/stripe/stripe-go/v87/v2/reporting/report"
	v2reportingreportrun "github.com/stripe/stripe-go/v87/v2/reporting/reportrun"
	v2riskevaluationoutcome "github.com/stripe/stripe-go/v87/v2/risk/evaluationoutcome"
	v2riskform "github.com/stripe/stripe-go/v87/v2/risk/form"
	v2signalsaccountactivity "github.com/stripe/stripe-go/v87/v2/signals/accountactivity"
	v2signalsaccountevaluation "github.com/stripe/stripe-go/v87/v2/signals/accountevaluation"
	v2signalsaccountsignal "github.com/stripe/stripe-go/v87/v2/signals/accountsignal"
	v2signalspaymentretryevaluation "github.com/stripe/stripe-go/v87/v2/signals/paymentretryevaluation"
	v2signalspaymentretrysignal "github.com/stripe/stripe-go/v87/v2/signals/paymentretrysignal"
	v2taxintegrationconfiguration "github.com/stripe/stripe-go/v87/v2/tax/integrationconfiguration"
	v2taxmanualrule "github.com/stripe/stripe-go/v87/v2/tax/manualrule"
	v2taxoperation "github.com/stripe/stripe-go/v87/v2/tax/operation"
	v2testhelpersmoneymanagement "github.com/stripe/stripe-go/v87/v2/testhelpers/moneymanagement"
	v2testhelpersmoneymanagementinboundtransfer "github.com/stripe/stripe-go/v87/v2/testhelpers/moneymanagement/inboundtransfer"
	"github.com/stripe/stripe-go/v87/webhookendpoint"
)

// API is the Stripe client. It contains all the different resources available.
//
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type API struct {
	// AccountLinks is the client used to invoke /v1/account_links APIs.
	AccountLinks *accountlink.Client
	// AccountNotices is the client used to invoke /v1/account_notices APIs.
	AccountNotices *accountnotice.Client
	// Accounts is the client used to invoke /v1/accounts APIs.
	Accounts *account.Client
	// AccountSessions is the client used to invoke /v1/account_sessions APIs.
	AccountSessions *accountsession.Client
	// AccountSignals is the client used to invoke /v1/accounts/{account_id}/signals APIs.
	AccountSignals *accountsignals.Client
	// ApplePayDomains is the client used to invoke /v1/apple_pay/domains APIs.
	ApplePayDomains *applepaydomain.Client
	// ApplicationFees is the client used to invoke /v1/application_fees APIs.
	ApplicationFees *applicationfee.Client
	// AppsInstalls is the client used to invoke /v1/apps/installs APIs.
	AppsInstalls *appsinstall.Client
	// AppsSecrets is the client used to invoke /v1/apps/secrets APIs.
	AppsSecrets *appssecret.Client
	// Balance is the client used to invoke /v1/balance APIs.
	Balance *balance.Client
	// BalanceSettings is the client used to invoke /v1/balance_settings APIs.
	BalanceSettings *balancesettings.Client
	// BalanceTransactions is the client used to invoke /v1/balance_transactions APIs.
	BalanceTransactions *balancetransaction.Client
	// BalanceTransfers is the client used to invoke /v1/balance_transfers APIs.
	BalanceTransfers *balancetransfer.Client
	// BankAccounts is the client used to invoke /v1/accounts/{account}/external_accounts APIs.
	BankAccounts *bankaccount.Client
	// BillingAlertNotifications is the client used to invoke /v1/billing/alerts/{id}/notifications APIs.
	BillingAlertNotifications *billingalertnotification.Client
	// BillingAlerts is the client used to invoke /v1/billing/alerts APIs.
	BillingAlerts *billingalert.Client
	// BillingAnalyticsMeterUsage is the client used to invoke /v1/billing/analytics/meter_usage APIs.
	BillingAnalyticsMeterUsage *billinganalyticsmeterusage.Client
	// BillingCreditBalanceSummary is the client used to invoke /v1/billing/credit_balance_summary APIs.
	BillingCreditBalanceSummary *billingcreditbalancesummary.Client
	// BillingCreditBalanceTransactions is the client used to invoke /v1/billing/credit_balance_transactions APIs.
	BillingCreditBalanceTransactions *billingcreditbalancetransaction.Client
	// BillingCreditGrants is the client used to invoke /v1/billing/credit_grants APIs.
	BillingCreditGrants *billingcreditgrant.Client
	// BillingFeedbackOptions is the client used to invoke /v1/billing/feedback_options APIs.
	BillingFeedbackOptions *billingfeedbackoption.Client
	// BillingMeterEventAdjustments is the client used to invoke /v1/billing/meter_event_adjustments APIs.
	BillingMeterEventAdjustments *billingmetereventadjustment.Client
	// BillingMeterEvents is the client used to invoke /v1/billing/meter_events APIs.
	BillingMeterEvents *billingmeterevent.Client
	// BillingMeterEventSummaries is the client used to invoke /v1/billing/meters/{id}/event_summaries APIs.
	BillingMeterEventSummaries *billingmetereventsummary.Client
	// BillingMeters is the client used to invoke /v1/billing/meters APIs.
	BillingMeters *billingmeter.Client
	// BillingPortalConfigurations is the client used to invoke /v1/billing_portal/configurations APIs.
	BillingPortalConfigurations *billingportalconfiguration.Client
	// BillingPortalSessions is the client used to invoke /v1/billing_portal/sessions APIs.
	BillingPortalSessions *billingportalsession.Client
	// Capabilities is the client used to invoke /v1/accounts/{account}/capabilities APIs.
	Capabilities *capability.Client
	// CapitalFinancingOffers is the client used to invoke /v1/capital/financing_offers APIs.
	CapitalFinancingOffers *capitalfinancingoffer.Client
	// CapitalFinancingSummary is the client used to invoke /v1/capital/financing_summary APIs.
	CapitalFinancingSummary *capitalfinancingsummary.Client
	// CapitalFinancingTransactions is the client used to invoke /v1/capital/financing_transactions APIs.
	CapitalFinancingTransactions *capitalfinancingtransaction.Client
	// Cards is the client used to invoke /v1/accounts/{account}/external_accounts APIs.
	Cards *card.Client
	// CashBalances is the client used to invoke /v1/customers/{customer}/cash_balance APIs.
	CashBalances *cashbalance.Client
	// Charges is the client used to invoke /v1/charges APIs.
	Charges *charge.Client
	// CheckoutSessions is the client used to invoke /v1/checkout/sessions APIs.
	CheckoutSessions *checkoutsession.Client
	// ClimateOrders is the client used to invoke /v1/climate/orders APIs.
	ClimateOrders *climateorder.Client
	// ClimateProducts is the client used to invoke /v1/climate/products APIs.
	ClimateProducts *climateproduct.Client
	// ClimateSuppliers is the client used to invoke /v1/climate/suppliers APIs.
	ClimateSuppliers *climatesupplier.Client
	// ConfirmationTokens is the client used to invoke /v1/confirmation_tokens APIs.
	ConfirmationTokens *confirmationtoken.Client
	// CountrySpecs is the client used to invoke /v1/country_specs APIs.
	CountrySpecs *countryspec.Client
	// Coupons is the client used to invoke /v1/coupons APIs.
	Coupons *coupon.Client
	// CreditNotes is the client used to invoke /v1/credit_notes APIs.
	CreditNotes *creditnote.Client
	// CryptoCustomerConsumerWallets is the client used to invoke /v1/crypto/customers/{id}/crypto_consumer_wallets APIs.
	CryptoCustomerConsumerWallets *cryptocustomerconsumerwallet.Client
	// CryptoCustomerPaymentTokens is the client used to invoke /v1/crypto/customers/{id}/payment_tokens APIs.
	CryptoCustomerPaymentTokens *cryptocustomerpaymenttoken.Client
	// CryptoCustomers is the client used to invoke /v1/crypto/customers APIs.
	CryptoCustomers *cryptocustomer.Client
	// CryptoDepositAddresses is the client used to invoke /v1/crypto/deposit_addresses APIs.
	CryptoDepositAddresses *cryptodepositaddress.Client
	// CryptoOnrampSessions is the client used to invoke /v1/crypto/onramp_sessions APIs.
	CryptoOnrampSessions *cryptoonrampsession.Client
	// CryptoOnrampTransactionLimits is the client used to invoke /v1/crypto/onramp_transaction_limits APIs.
	CryptoOnrampTransactionLimits *cryptoonramptransactionlimits.Client
	// CustomerBalanceTransactions is the client used to invoke /v1/customers/{customer}/balance_transactions APIs.
	CustomerBalanceTransactions *customerbalancetransaction.Client
	// CustomerCashBalanceTransactions is the client used to invoke /v1/customers/{customer}/cash_balance_transactions APIs.
	CustomerCashBalanceTransactions *customercashbalancetransaction.Client
	// Customers is the client used to invoke /v1/customers APIs.
	Customers *customer.Client
	// CustomerSessions is the client used to invoke /v1/customer_sessions APIs.
	CustomerSessions *customersession.Client
	// CustomerTaxExemptions is the client used to invoke /v1/customers/{customer}/tax_exemptions APIs.
	CustomerTaxExemptions *customertaxexemption.Client
	// DelegatedCheckoutOrders is the client used to invoke /v1/delegated_checkout/orders APIs.
	DelegatedCheckoutOrders *delegatedcheckoutorder.Client
	// DelegatedCheckoutRequestedSessions is the client used to invoke /v1/delegated_checkout/requested_sessions APIs.
	DelegatedCheckoutRequestedSessions *delegatedcheckoutrequestedsession.Client
	// Disputes is the client used to invoke /v1/disputes APIs.
	Disputes *dispute.Client
	// EntitlementsActiveEntitlements is the client used to invoke /v1/entitlements/active_entitlements APIs.
	EntitlementsActiveEntitlements *entitlementsactiveentitlement.Client
	// EntitlementsFeatures is the client used to invoke /v1/entitlements/features APIs.
	EntitlementsFeatures *entitlementsfeature.Client
	// EphemeralKeys is the client used to invoke /v1/ephemeral_keys APIs.
	EphemeralKeys *ephemeralkey.Client
	// Events is the client used to invoke /v1/events APIs.
	Events *event.Client
	// ExternalAccounts is the client used to invoke /v1/external_accounts APIs.
	ExternalAccounts *externalaccount.Client
	// FeeRefunds is the client used to invoke /v1/application_fees/{id}/refunds APIs.
	FeeRefunds *feerefund.Client
	// FileLinks is the client used to invoke /v1/file_links APIs.
	FileLinks *filelink.Client
	// Files is the client used to invoke /v1/files APIs.
	Files *file.Client
	// FinancialConnectionsAccountInferredBalances is the client used to invoke /v1/financial_connections/accounts/{account}/inferred_balances APIs.
	FinancialConnectionsAccountInferredBalances *financialconnectionsaccountinferredbalance.Client
	// FinancialConnectionsAccounts is the client used to invoke /v1/financial_connections/accounts APIs.
	FinancialConnectionsAccounts *financialconnectionsaccount.Client
	// FinancialConnectionsAuthorizations is the client used to invoke /v1/financial_connections/authorizations APIs.
	FinancialConnectionsAuthorizations *financialconnectionsauthorization.Client
	// FinancialConnectionsConsents is the client used to invoke /v1/financial_connections/consents APIs.
	FinancialConnectionsConsents *financialconnectionsconsent.Client
	// FinancialConnectionsInstitutions is the client used to invoke /v1/financial_connections/institutions APIs.
	FinancialConnectionsInstitutions *financialconnectionsinstitution.Client
	// FinancialConnectionsSessions is the client used to invoke /v1/financial_connections/sessions APIs.
	FinancialConnectionsSessions *financialconnectionssession.Client
	// FinancialConnectionsTransactions is the client used to invoke /v1/financial_connections/transactions APIs.
	FinancialConnectionsTransactions *financialconnectionstransaction.Client
	// ForwardingRequests is the client used to invoke /v1/forwarding/requests APIs.
	ForwardingRequests *forwardingrequest.Client
	// FxQuotes is the client used to invoke /v1/fx_quotes APIs.
	FxQuotes *fxquote.Client
	// GiftCardOperations is the client used to invoke /v1/gift_card_operations APIs.
	GiftCardOperations *giftcardoperation.Client
	// GiftCards is the client used to invoke /v1/gift_cards APIs.
	GiftCards *giftcard.Client
	// IdentityBlocklistEntries is the client used to invoke /v1/identity/blocklist_entries APIs.
	IdentityBlocklistEntries *identityblocklistentry.Client
	// IdentityVerificationReports is the client used to invoke /v1/identity/verification_reports APIs.
	IdentityVerificationReports *identityverificationreport.Client
	// IdentityVerificationSessions is the client used to invoke /v1/identity/verification_sessions APIs.
	IdentityVerificationSessions *identityverificationsession.Client
	// InvoiceItems is the client used to invoke /v1/invoiceitems APIs.
	InvoiceItems *invoiceitem.Client
	// InvoiceLineItems is the client used to invoke /v1/invoices/{invoice}/lines APIs.
	InvoiceLineItems *invoicelineitem.Client
	// InvoicePayments is the client used to invoke /v1/invoice_payments APIs.
	InvoicePayments *invoicepayment.Client
	// InvoiceRenderingTemplates is the client used to invoke /v1/invoice_rendering_templates APIs.
	InvoiceRenderingTemplates *invoicerenderingtemplate.Client
	// Invoices is the client used to invoke /v1/invoices APIs.
	Invoices *invoice.Client
	// IssuingAuthorizations is the client used to invoke /v1/issuing/authorizations APIs.
	IssuingAuthorizations *issuingauthorization.Client
	// IssuingCardholders is the client used to invoke /v1/issuing/cardholders APIs.
	IssuingCardholders *issuingcardholder.Client
	// IssuingCards is the client used to invoke /v1/issuing/cards APIs.
	IssuingCards *issuingcard.Client
	// IssuingCreditUnderwritingRecords is the client used to invoke /v1/issuing/credit_underwriting_records APIs.
	IssuingCreditUnderwritingRecords *issuingcreditunderwritingrecord.Client
	// IssuingDisputes is the client used to invoke /v1/issuing/disputes APIs.
	IssuingDisputes *issuingdispute.Client
	// IssuingDisputeSettlementDetails is the client used to invoke /v1/issuing/dispute_settlement_details APIs.
	IssuingDisputeSettlementDetails *issuingdisputesettlementdetail.Client
	// IssuingFraudLiabilityDebits is the client used to invoke /v1/issuing/fraud_liability_debits APIs.
	IssuingFraudLiabilityDebits *issuingfraudliabilitydebit.Client
	// IssuingPersonalizationDesigns is the client used to invoke /v1/issuing/personalization_designs APIs.
	IssuingPersonalizationDesigns *issuingpersonalizationdesign.Client
	// IssuingPhysicalBundles is the client used to invoke /v1/issuing/physical_bundles APIs.
	IssuingPhysicalBundles *issuingphysicalbundle.Client
	// IssuingPrograms is the client used to invoke /v1/issuing/programs APIs.
	IssuingPrograms *issuingprogram.Client
	// IssuingTokens is the client used to invoke /v1/issuing/tokens APIs.
	IssuingTokens *issuingtoken.Client
	// IssuingTransactions is the client used to invoke /v1/issuing/transactions APIs.
	IssuingTransactions *issuingtransaction.Client
	// LoginLinks is the client used to invoke /v1/accounts/{account}/login_links APIs.
	LoginLinks *loginlink.Client
	// Mandates is the client used to invoke /v1/mandates APIs.
	Mandates *mandate.Client
	// Margins is the client used to invoke /v1/billing/margins APIs.
	Margins *margin.Client
	// OAuth is the client used to invoke /oauth APIs
	OAuth *oauth.Client
	// OrchestrationPaymentAttempts is the client used to invoke /v1/orchestration/payment_attempts APIs.
	OrchestrationPaymentAttempts *orchestrationpaymentattempt.Client
	// Orders is the client used to invoke /v1/orders APIs.
	Orders *order.Client
	// PaymentAttemptRecords is the client used to invoke /v1/payment_attempt_records APIs.
	PaymentAttemptRecords *paymentattemptrecord.Client
	// PaymentIntentAmountDetailsLineItems is the client used to invoke /v1/payment_intents/{intent}/amount_details_line_items APIs.
	PaymentIntentAmountDetailsLineItems *paymentintentamountdetailslineitem.Client
	// PaymentIntents is the client used to invoke /v1/payment_intents APIs.
	PaymentIntents *paymentintent.Client
	// PaymentLinks is the client used to invoke /v1/payment_links APIs.
	PaymentLinks *paymentlink.Client
	// PaymentLocationCapabilities is the client used to invoke /v1/payment_location_capabilities APIs.
	PaymentLocationCapabilities *paymentlocationcapability.Client
	// PaymentLocations is the client used to invoke /v1/payment_locations APIs.
	PaymentLocations *paymentlocation.Client
	// PaymentMethodConfigurations is the client used to invoke /v1/payment_method_configurations APIs.
	PaymentMethodConfigurations *paymentmethodconfiguration.Client
	// PaymentMethodDomains is the client used to invoke /v1/payment_method_domains APIs.
	PaymentMethodDomains *paymentmethoddomain.Client
	// PaymentMethods is the client used to invoke /v1/payment_methods APIs.
	PaymentMethods *paymentmethod.Client
	// PaymentPlans is the client used to invoke /v1/payment_plans APIs.
	PaymentPlans *paymentplan.Client
	// PaymentRecords is the client used to invoke /v1/payment_records APIs.
	PaymentRecords *paymentrecord.Client
	// PaymentSources is the client used to invoke /v1/customers/{customer}/sources APIs.
	PaymentSources *paymentsource.Client
	// Payouts is the client used to invoke /v1/payouts APIs.
	Payouts *payout.Client
	// Persons is the client used to invoke /v1/accounts/{account}/persons APIs.
	Persons *person.Client
	// Plans is the client used to invoke /v1/plans APIs.
	Plans *plan.Client
	// Prices is the client used to invoke /v1/prices APIs.
	Prices *price.Client
	// PricingExperiments is the client used to invoke /v1/pricing_experiments APIs.
	PricingExperiments *pricingexperiment.Client
	// PrivacyRedactionJobs is the client used to invoke /v1/privacy/redaction_jobs APIs.
	PrivacyRedactionJobs *privacyredactionjob.Client
	// PrivacyRedactionJobValidationErrors is the client used to invoke /v1/privacy/redaction_jobs/{job}/validation_errors APIs.
	PrivacyRedactionJobValidationErrors *privacyredactionjobvalidationerror.Client
	// ProductCatalogTrialOffers is the client used to invoke /v1/product_catalog/trial_offers APIs.
	ProductCatalogTrialOffers *productcatalogtrialoffer.Client
	// ProductFeatures is the client used to invoke /v1/products/{product}/features APIs.
	ProductFeatures *productfeature.Client
	// Products is the client used to invoke /v1/products APIs.
	Products *product.Client
	// PromotionCodes is the client used to invoke /v1/promotion_codes APIs.
	PromotionCodes *promotioncode.Client
	// QuotePreviewInvoices is the client used to invoke /v1/quotes/{quote}/preview_invoices APIs.
	QuotePreviewInvoices *quotepreviewinvoice.Client
	// QuotePreviewSubscriptionSchedules is the client used to invoke /v1/quotes/{quote}/preview_subscription_schedules APIs.
	QuotePreviewSubscriptionSchedules *quotepreviewsubscriptionschedule.Client
	// Quotes is the client used to invoke /v1/quotes APIs.
	Quotes *quote.Client
	// RadarAccountEvaluations is the client used to invoke /v1/radar/account_evaluations APIs.
	RadarAccountEvaluations *radaraccountevaluation.Client
	// RadarBillingEvaluations is the client used to invoke /v1/radar/billing_evaluations APIs.
	RadarBillingEvaluations *radarbillingevaluation.Client
	// RadarCustomerEvaluations is the client used to invoke /v1/radar/customer_evaluations APIs.
	RadarCustomerEvaluations *radarcustomerevaluation.Client
	// RadarEarlyFraudWarnings is the client used to invoke /v1/radar/early_fraud_warnings APIs.
	RadarEarlyFraudWarnings *radarearlyfraudwarning.Client
	// RadarIssuingAuthorizationEvaluations is the client used to invoke /v1/radar/issuing_authorization_evaluations APIs.
	RadarIssuingAuthorizationEvaluations *radarissuingauthorizationevaluation.Client
	// RadarPaymentEvaluations is the client used to invoke /v1/radar/payment_evaluations APIs.
	RadarPaymentEvaluations *radarpaymentevaluation.Client
	// RadarValueListItems is the client used to invoke /v1/radar/value_list_items APIs.
	RadarValueListItems *radarvaluelistitem.Client
	// RadarValueLists is the client used to invoke /v1/radar/value_lists APIs.
	RadarValueLists *radarvaluelist.Client
	// Refunds is the client used to invoke /v1/refunds APIs.
	Refunds *refund.Client
	// ReportingReportRuns is the client used to invoke /v1/reporting/report_runs APIs.
	ReportingReportRuns *reportingreportrun.Client
	// ReportingReportTypes is the client used to invoke /v1/reporting/report_types APIs.
	ReportingReportTypes *reportingreporttype.Client
	// ReserveHolds is the client used to invoke /v1/reserve/holds APIs.
	ReserveHolds *reservehold.Client
	// ReservePlans is the client used to invoke /v1/reserve/plans APIs.
	ReservePlans *reserveplan.Client
	// ReserveReleases is the client used to invoke /v1/reserve/releases APIs.
	ReserveReleases *reserverelease.Client
	// Reviews is the client used to invoke /v1/reviews APIs.
	Reviews *review.Client
	// RiskForms is the client used to invoke /v1/risk/forms APIs.
	RiskForms *riskform.Client
	// SetupAttempts is the client used to invoke /v1/setup_attempts APIs.
	SetupAttempts *setupattempt.Client
	// SetupIntents is the client used to invoke /v1/setup_intents APIs.
	SetupIntents *setupintent.Client
	// SharedPaymentGrantedTokens is the client used to invoke /v1/shared_payment/granted_tokens APIs.
	SharedPaymentGrantedTokens *sharedpaymentgrantedtoken.Client
	// SharedPaymentIssuedTokens is the client used to invoke /v1/shared_payment/issued_tokens APIs.
	SharedPaymentIssuedTokens *sharedpaymentissuedtoken.Client
	// ShippingRates is the client used to invoke /v1/shipping_rates APIs.
	ShippingRates *shippingrate.Client
	// SigmaScheduledQueryRuns is the client used to invoke /v1/sigma/scheduled_query_runs APIs.
	SigmaScheduledQueryRuns *sigmascheduledqueryrun.Client
	// Sources is the client used to invoke /v1/sources APIs.
	Sources *source.Client
	// SourceTransactions is the client used to invoke /v1/sources/{source}/source_transactions APIs.
	SourceTransactions *sourcetransaction.Client
	// SubscriptionItems is the client used to invoke /v1/subscription_items APIs.
	SubscriptionItems *subscriptionitem.Client
	// Subscriptions is the client used to invoke /v1/subscriptions APIs.
	Subscriptions *subscription.Client
	// SubscriptionSchedules is the client used to invoke /v1/subscription_schedules APIs.
	SubscriptionSchedules *subscriptionschedule.Client
	// TaxAssociations is the client used to invoke association related APIs.
	TaxAssociations *taxassociation.Client
	// TaxCalculations is the client used to invoke /v1/tax/calculations APIs.
	TaxCalculations *taxcalculation.Client
	// TaxCertificates is the client used to invoke /v1/tax/certificates APIs.
	TaxCertificates *taxcertificate.Client
	// TaxCodes is the client used to invoke /v1/tax_codes APIs.
	TaxCodes *taxcode.Client
	// TaxForms is the client used to invoke /v1/tax/forms APIs.
	TaxForms *taxform.Client
	// TaxFunds is the client used to invoke /v1/tax_funds APIs.
	TaxFunds *taxfund.Client
	// TaxIDs is the client used to invoke /v1/tax_ids APIs.
	TaxIDs *taxid.Client
	// TaxLocations is the client used to invoke /v1/tax/locations APIs.
	TaxLocations *taxlocation.Client
	// TaxRates is the client used to invoke /v1/tax_rates APIs.
	TaxRates *taxrate.Client
	// TaxRegistrations is the client used to invoke /v1/tax/registrations APIs.
	TaxRegistrations *taxregistration.Client
	// TaxSettings is the client used to invoke /v1/tax/settings APIs.
	TaxSettings *taxsettings.Client
	// TaxTransactions is the client used to invoke /v1/tax/transactions APIs.
	TaxTransactions *taxtransaction.Client
	// TerminalConfigurations is the client used to invoke /v1/terminal/configurations APIs.
	TerminalConfigurations *terminalconfiguration.Client
	// TerminalConnectionTokens is the client used to invoke /v1/terminal/connection_tokens APIs.
	TerminalConnectionTokens *terminalconnectiontoken.Client
	// TerminalDeployPlans is the client used to invoke /v1/terminal/deploy_plans APIs.
	TerminalDeployPlans *terminaldeployplan.Client
	// TerminalDeviceAssets is the client used to invoke /v1/terminal/device_assets APIs.
	TerminalDeviceAssets *terminaldeviceasset.Client
	// TerminalDeviceAssetVersions is the client used to invoke /v1/terminal/device_asset_versions APIs.
	TerminalDeviceAssetVersions *terminaldeviceassetversion.Client
	// TerminalDeviceDeployGroups is the client used to invoke /v1/terminal/device_deploy_groups APIs.
	TerminalDeviceDeployGroups *terminaldevicedeploygroup.Client
	// TerminalLocations is the client used to invoke /v1/terminal/locations APIs.
	TerminalLocations *terminallocation.Client
	// TerminalOnboardingLinks is the client used to invoke /v1/terminal/onboarding_links APIs.
	TerminalOnboardingLinks *terminalonboardinglink.Client
	// TerminalReaderCollectedData is the client used to invoke /v1/terminal/reader_collected_data APIs.
	TerminalReaderCollectedData *terminalreadercollecteddata.Client
	// TerminalReaders is the client used to invoke /v1/terminal/readers APIs.
	TerminalReaders *terminalreader.Client
	// TestHelpersCapitalFinancingOffers is the client used to invoke /v1/capital/financing_offers APIs.
	TestHelpersCapitalFinancingOffers *testhelperscapitalfinancingoffer.Client
	// TestHelpersConfirmationTokens is the client used to invoke /v1/confirmation_tokens APIs.
	TestHelpersConfirmationTokens *testhelpersconfirmationtoken.Client
	// TestHelpersCustomers is the client used to invoke /v1/customers APIs.
	TestHelpersCustomers *testhelperscustomer.Client
	// TestHelpersIssuingAuthorizations is the client used to invoke /v1/issuing/authorizations APIs.
	TestHelpersIssuingAuthorizations *testhelpersissuingauthorization.Client
	// TestHelpersIssuingCards is the client used to invoke /v1/issuing/cards APIs.
	TestHelpersIssuingCards *testhelpersissuingcard.Client
	// TestHelpersIssuingDisputes is the client used to invoke /v1/issuing/disputes APIs.
	TestHelpersIssuingDisputes *testhelpersissuingdispute.Client
	// TestHelpersIssuingPersonalizationDesigns is the client used to invoke /v1/issuing/personalization_designs APIs.
	TestHelpersIssuingPersonalizationDesigns *testhelpersissuingpersonalizationdesign.Client
	// TestHelpersIssuingTransactions is the client used to invoke /v1/issuing/transactions APIs.
	TestHelpersIssuingTransactions *testhelpersissuingtransaction.Client
	// TestHelpersPaymentIntents is the client used to invoke /v1/payment_intents APIs.
	TestHelpersPaymentIntents *testhelperspaymentintent.Client
	// TestHelpersRefunds is the client used to invoke /v1/refunds APIs.
	TestHelpersRefunds *testhelpersrefund.Client
	// TestHelpersSharedPaymentGrantedTokens is the client used to invoke /v1/shared_payment/granted_tokens APIs.
	TestHelpersSharedPaymentGrantedTokens *testhelperssharedpaymentgrantedtoken.Client
	// TestHelpersTerminalReaders is the client used to invoke /v1/terminal/readers APIs.
	TestHelpersTerminalReaders *testhelpersterminalreader.Client
	// TestHelpersTestClocks is the client used to invoke /v1/test_helpers/test_clocks APIs.
	TestHelpersTestClocks *testhelperstestclock.Client
	// TestHelpersTreasuryInboundTransfers is the client used to invoke /v1/treasury/inbound_transfers APIs.
	TestHelpersTreasuryInboundTransfers *testhelperstreasuryinboundtransfer.Client
	// TestHelpersTreasuryOutboundPayments is the client used to invoke /v1/treasury/outbound_payments APIs.
	TestHelpersTreasuryOutboundPayments *testhelperstreasuryoutboundpayment.Client
	// TestHelpersTreasuryOutboundTransfers is the client used to invoke /v1/treasury/outbound_transfers APIs.
	TestHelpersTreasuryOutboundTransfers *testhelperstreasuryoutboundtransfer.Client
	// TestHelpersTreasuryReceivedCredits is the client used to invoke /v1/treasury/received_credits APIs.
	TestHelpersTreasuryReceivedCredits *testhelperstreasuryreceivedcredit.Client
	// TestHelpersTreasuryReceivedDebits is the client used to invoke /v1/treasury/received_debits APIs.
	TestHelpersTreasuryReceivedDebits *testhelperstreasuryreceiveddebit.Client
	// ThreeDSecureAuthentications is the client used to invoke /v1/three_d_secure/authentications APIs.
	ThreeDSecureAuthentications *threedsecureauthentication.Client
	// Tokens is the client used to invoke /v1/tokens APIs.
	Tokens *token.Client
	// Topups is the client used to invoke /v1/topups APIs.
	Topups *topup.Client
	// TransferReversals is the client used to invoke /v1/transfers/{id}/reversals APIs.
	TransferReversals *transferreversal.Client
	// Transfers is the client used to invoke /v1/transfers APIs.
	Transfers *transfer.Client
	// TreasuryCreditReversals is the client used to invoke /v1/treasury/credit_reversals APIs.
	TreasuryCreditReversals *treasurycreditreversal.Client
	// TreasuryDebitReversals is the client used to invoke /v1/treasury/debit_reversals APIs.
	TreasuryDebitReversals *treasurydebitreversal.Client
	// TreasuryFinancialAccounts is the client used to invoke /v1/treasury/financial_accounts APIs.
	TreasuryFinancialAccounts *treasuryfinancialaccount.Client
	// TreasuryInboundTransfers is the client used to invoke /v1/treasury/inbound_transfers APIs.
	TreasuryInboundTransfers *treasuryinboundtransfer.Client
	// TreasuryOutboundPayments is the client used to invoke /v1/treasury/outbound_payments APIs.
	TreasuryOutboundPayments *treasuryoutboundpayment.Client
	// TreasuryOutboundTransfers is the client used to invoke /v1/treasury/outbound_transfers APIs.
	TreasuryOutboundTransfers *treasuryoutboundtransfer.Client
	// TreasuryReceivedCredits is the client used to invoke /v1/treasury/received_credits APIs.
	TreasuryReceivedCredits *treasuryreceivedcredit.Client
	// TreasuryReceivedDebits is the client used to invoke /v1/treasury/received_debits APIs.
	TreasuryReceivedDebits *treasuryreceiveddebit.Client
	// TreasuryTransactionEntries is the client used to invoke /v1/treasury/transaction_entries APIs.
	TreasuryTransactionEntries *treasurytransactionentry.Client
	// TreasuryTransactions is the client used to invoke /v1/treasury/transactions APIs.
	TreasuryTransactions *treasurytransaction.Client
	// V2BillingBillSettings is the client used to invoke /v2/billing/bill_settings APIs.
	V2BillingBillSettings *v2billingbillsetting.Client
	// V2BillingBillSettingsVersions is the client used to invoke /v2/billing/bill_settings/{bill_setting_id}/versions APIs.
	V2BillingBillSettingsVersions *v2billingbillsettingsversion.Client
	// V2BillingCollectionSettings is the client used to invoke /v2/billing/collection_settings APIs.
	V2BillingCollectionSettings *v2billingcollectionsetting.Client
	// V2BillingCollectionSettingsVersions is the client used to invoke /v2/billing/collection_settings/{collection_setting_id}/versions APIs.
	V2BillingCollectionSettingsVersions *v2billingcollectionsettingsversion.Client
	// V2BillingContracts is the client used to invoke /v2/billing/contracts APIs.
	V2BillingContracts *v2billingcontract.Client
	// V2BillingContractsTerms is the client used to invoke term related APIs.
	V2BillingContractsTerms *v2billingcontractsterm.Client
	// V2BillingContractsTermsQuantityChanges is the client used to invoke quantitychange related APIs.
	V2BillingContractsTermsQuantityChanges *v2billingcontractstermsquantitychange.Client
	// V2BillingCustomPricingUnits is the client used to invoke /v2/billing/custom_pricing_units APIs.
	V2BillingCustomPricingUnits *v2billingcustompricingunit.Client
	// V2BillingGroups is the client used to invoke /v2/billing/groups APIs.
	V2BillingGroups *v2billinggroup.Client
	// V2BillingGroupsInvoices is the client used to invoke /v2/billing/groups/{id}/invoices APIs.
	V2BillingGroupsInvoices *v2billinggroupsinvoice.Client
	// V2BillingGroupsSpendModifierRules is the client used to invoke /v2/billing/groups/{group_id}/spend_modifier_rules APIs.
	V2BillingGroupsSpendModifierRules *v2billinggroupsspendmodifierrule.Client
	// V2BillingIntents is the client used to invoke /v2/billing/intents APIs.
	V2BillingIntents *v2billingintent.Client
	// V2BillingIntentsActions is the client used to invoke /v2/billing/intents/{intent_id}/actions APIs.
	V2BillingIntentsActions *v2billingintentsaction.Client
	// V2BillingLicensedItems is the client used to invoke /v2/billing/licensed_items APIs.
	V2BillingLicensedItems *v2billinglicenseditem.Client
	// V2BillingLicenseFees is the client used to invoke /v2/billing/license_fees APIs.
	V2BillingLicenseFees *v2billinglicensefee.Client
	// V2BillingLicenseFeesVersions is the client used to invoke /v2/billing/license_fees/{license_fee_id}/versions APIs.
	V2BillingLicenseFeesVersions *v2billinglicensefeesversion.Client
	// V2BillingMeteredItems is the client used to invoke /v2/billing/metered_items APIs.
	V2BillingMeteredItems *v2billingmetereditem.Client
	// V2BillingMeterEventAdjustments is the client used to invoke /v2/billing/meter_event_adjustments APIs.
	V2BillingMeterEventAdjustments *v2billingmetereventadjustment.Client
	// V2BillingMeterEvents is the client used to invoke /v2/billing/meter_events APIs.
	V2BillingMeterEvents *v2billingmeterevent.Client
	// V2BillingMeterEventSessions is the client used to invoke /v2/billing/meter_event_session APIs.
	V2BillingMeterEventSessions *v2billingmetereventsession.Client
	// V2BillingMeterEventStreams is the client used to invoke /v2/billing/meter_event_stream APIs.
	V2BillingMeterEventStreams *v2billingmetereventstream.Client
	// V2BillingOneTimeItems is the client used to invoke /v2/billing/one_time_items APIs.
	V2BillingOneTimeItems *v2billingonetimeitem.Client
	// V2BillingPricingPlans is the client used to invoke /v2/billing/pricing_plans APIs.
	V2BillingPricingPlans *v2billingpricingplan.Client
	// V2BillingPricingPlansComponents is the client used to invoke /v2/billing/pricing_plans/{pricing_plan_id}/components APIs.
	V2BillingPricingPlansComponents *v2billingpricingplanscomponent.Client
	// V2BillingPricingPlanSubscriptions is the client used to invoke /v2/billing/pricing_plan_subscriptions APIs.
	V2BillingPricingPlanSubscriptions *v2billingpricingplansubscription.Client
	// V2BillingPricingPlansVersions is the client used to invoke /v2/billing/pricing_plans/{pricing_plan_id}/versions APIs.
	V2BillingPricingPlansVersions *v2billingpricingplansversion.Client
	// V2BillingProfiles is the client used to invoke /v2/billing/profiles APIs.
	V2BillingProfiles *v2billingprofile.Client
	// V2BillingRateCards is the client used to invoke /v2/billing/rate_cards APIs.
	V2BillingRateCards *v2billingratecard.Client
	// V2BillingRateCardsCustomPricingUnitOverageRates is the client used to invoke /v2/billing/rate_cards/{rate_card_id}/custom_pricing_unit_overage_rates APIs.
	V2BillingRateCardsCustomPricingUnitOverageRates *v2billingratecardscustompricingunitoveragerate.Client
	// V2BillingRateCardsRates is the client used to invoke /v2/billing/rate_cards/{rate_card_id}/rates APIs.
	V2BillingRateCardsRates *v2billingratecardsrate.Client
	// V2BillingRateCardSubscriptions is the client used to invoke /v2/billing/rate_card_subscriptions APIs.
	V2BillingRateCardSubscriptions *v2billingratecardsubscription.Client
	// V2BillingRateCardsVersions is the client used to invoke /v2/billing/rate_cards/{rate_card_id}/versions APIs.
	V2BillingRateCardsVersions *v2billingratecardsversion.Client
	// V2BillingServiceActions is the client used to invoke /v2/billing/service_actions APIs.
	V2BillingServiceActions *v2billingserviceaction.Client
	// V2CoreAccountEvaluations is the client used to invoke /v2/core/account_evaluations APIs.
	V2CoreAccountEvaluations *v2coreaccountevaluation.Client
	// V2CoreAccountLinks is the client used to invoke /v2/core/account_links APIs.
	V2CoreAccountLinks *v2coreaccountlink.Client
	// V2CoreAccounts is the client used to invoke /v2/core/accounts APIs.
	V2CoreAccounts *v2coreaccount.Client
	// V2CoreAccountSessions is the client used to invoke /v2/core/account_sessions APIs.
	V2CoreAccountSessions *v2coreaccountsession.Client
	// V2CoreAccountsMerges is the client used to invoke /v2/core/accounts/{account_id}/merges APIs.
	V2CoreAccountsMerges *v2coreaccountsmerge.Client
	// V2CoreAccountsPersons is the client used to invoke /v2/core/accounts/{account_id}/persons APIs.
	V2CoreAccountsPersons *v2coreaccountsperson.Client
	// V2CoreAccountsPersonTokens is the client used to invoke /v2/core/accounts/{account_id}/person_tokens APIs.
	V2CoreAccountsPersonTokens *v2coreaccountspersontoken.Client
	// V2CoreAccountTokens is the client used to invoke /v2/core/account_tokens APIs.
	V2CoreAccountTokens *v2coreaccounttoken.Client
	// V2CoreApprovalRequests is the client used to invoke /v2/core/approval_requests APIs.
	V2CoreApprovalRequests *v2coreapprovalrequest.Client
	// V2CoreBatchJobs is the client used to invoke /v2/core/batch_jobs APIs.
	V2CoreBatchJobs *v2corebatchjob.Client
	// V2CoreClaimableSandboxes is the client used to invoke /v2/core/claimable_sandboxes APIs.
	V2CoreClaimableSandboxes *v2coreclaimablesandbox.Client
	// V2CoreConnectionSessions is the client used to invoke /v2/core/connection_sessions APIs.
	V2CoreConnectionSessions *v2coreconnectionsession.Client
	// V2CoreEventDestinations is the client used to invoke /v2/core/event_destinations APIs.
	V2CoreEventDestinations *v2coreeventdestination.Client
	// V2CoreEvents is the client used to invoke /v2/core/events APIs.
	V2CoreEvents *v2coreevent.Client
	// V2CoreFeeBatches is the client used to invoke /v2/core/fee_batches APIs.
	V2CoreFeeBatches *v2corefeebatch.Client
	// V2CoreFeeEntries is the client used to invoke /v2/core/fee_entries APIs.
	V2CoreFeeEntries *v2corefeeentry.Client
	// V2CoreHealthAlerts is the client used to invoke /v2/core/health/alerts APIs.
	V2CoreHealthAlerts *v2corehealthalert.Client
	// V2CoreHealthAlertsHistories is the client used to invoke /v2/core/health/alerts/{id}/history APIs.
	V2CoreHealthAlertsHistories *v2corehealthalertshistory.Client
	// V2CoreVaultGBBankAccounts is the client used to invoke /v2/core/vault/gb_bank_accounts APIs.
	V2CoreVaultGBBankAccounts *v2corevaultgbbankaccount.Client
	// V2CoreVaultNetworkTokens is the client used to invoke /v2/core/vault/network_tokens APIs.
	V2CoreVaultNetworkTokens *v2corevaultnetworktoken.Client
	// V2CoreVaultOutboundRoutes is the client used to invoke /v2/core/vault/outbound_routes APIs.
	V2CoreVaultOutboundRoutes *v2corevaultoutboundroute.Client
	// V2CoreVaultUSBankAccounts is the client used to invoke /v2/core/vault/us_bank_accounts APIs.
	V2CoreVaultUSBankAccounts *v2corevaultusbankaccount.Client
	// V2DataAnalyticsMetricQueries is the client used to invoke /v2/data/analytics/metric_query APIs.
	V2DataAnalyticsMetricQueries *v2dataanalyticsmetricquery.Client
	// V2DataOperations is the client used to invoke operation related APIs.
	V2DataOperations *v2dataoperation.Client
	// V2DataQueryRuns is the client used to invoke /v2/data/query_runs APIs.
	V2DataQueryRuns *v2dataqueryrun.Client
	// V2DataReportingQueryRuns is the client used to invoke /v2/data/reporting/query_runs APIs.
	V2DataReportingQueryRuns *v2datareportingqueryrun.Client
	// V2DataReportRuns is the client used to invoke /v2/data/report_runs APIs.
	V2DataReportRuns *v2datareportrun.Client
	// V2DataReports is the client used to invoke /v2/data/reports APIs.
	V2DataReports *v2datareport.Client
	// V2DataSchemas is the client used to invoke /v2/data/schemas APIs.
	V2DataSchemas *v2dataschema.Client
	// V2ExtendExtensions is the client used to invoke /v2/extend/extensions APIs.
	V2ExtendExtensions *v2extendextension.Client
	// V2ExtendExtensionsVersions is the client used to invoke /v2/extend/extensions/{extension_id}/versions APIs.
	V2ExtendExtensionsVersions *v2extendextensionsversion.Client
	// V2ExtendObjectDefinitions is the client used to invoke /v2/extend/object_definitions APIs.
	V2ExtendObjectDefinitions *v2extendobjectdefinition.Client
	// V2ExtendObjectDefinitionsVersions is the client used to invoke /v2/extend/object_definitions/{object_definition_id}/versions APIs.
	V2ExtendObjectDefinitionsVersions *v2extendobjectdefinitionsversion.Client
	// V2ExtendWorkflowRuns is the client used to invoke /v2/extend/workflow_runs APIs.
	V2ExtendWorkflowRuns *v2extendworkflowrun.Client
	// V2ExtendWorkflows is the client used to invoke /v2/extend/workflows APIs.
	V2ExtendWorkflows *v2extendworkflow.Client
	// V2IamActivityLogs is the client used to invoke /v2/iam/activity_logs APIs.
	V2IamActivityLogs *v2iamactivitylog.Client
	// V2IamAPIKeys is the client used to invoke /v2/iam/api_keys APIs.
	V2IamAPIKeys *v2iamapikey.Client
	// V2MoneyManagementAdjustments is the client used to invoke /v2/money_management/adjustments APIs.
	V2MoneyManagementAdjustments *v2moneymanagementadjustment.Client
	// V2MoneyManagementCurrencyConversions is the client used to invoke /v2/money_management/currency_conversions APIs.
	V2MoneyManagementCurrencyConversions *v2moneymanagementcurrencyconversion.Client
	// V2MoneyManagementDebitDisputes is the client used to invoke /v2/money_management/debit_disputes APIs.
	V2MoneyManagementDebitDisputes *v2moneymanagementdebitdispute.Client
	// V2MoneyManagementDisputeAdjustments is the client used to invoke /v2/money_management/dispute_adjustments APIs.
	V2MoneyManagementDisputeAdjustments *v2moneymanagementdisputeadjustment.Client
	// V2MoneyManagementDisputes is the client used to invoke /v2/money_management/disputes APIs.
	V2MoneyManagementDisputes *v2moneymanagementdispute.Client
	// V2MoneyManagementEarnedCredits is the client used to invoke /v2/money_management/earned_credits APIs.
	V2MoneyManagementEarnedCredits *v2moneymanagementearnedcredit.Client
	// V2MoneyManagementFinancialAccounts is the client used to invoke /v2/money_management/financial_accounts APIs.
	V2MoneyManagementFinancialAccounts *v2moneymanagementfinancialaccount.Client
	// V2MoneyManagementFinancialAccountsStatements is the client used to invoke /v2/money_management/financial_accounts/{financial_account_id}/statements APIs.
	V2MoneyManagementFinancialAccountsStatements *v2moneymanagementfinancialaccountsstatement.Client
	// V2MoneyManagementFinancialAccountsWalletExports is the client used to invoke walletexport related APIs.
	V2MoneyManagementFinancialAccountsWalletExports *v2moneymanagementfinancialaccountswalletexport.Client
	// V2MoneyManagementFinancialAddresses is the client used to invoke /v2/money_management/financial_addresses APIs.
	V2MoneyManagementFinancialAddresses *v2moneymanagementfinancialaddress.Client
	// V2MoneyManagementFundingIntents is the client used to invoke /v2/money_management/funding_intents APIs.
	V2MoneyManagementFundingIntents *v2moneymanagementfundingintent.Client
	// V2MoneyManagementFundingSessions is the client used to invoke /v2/money_management/funding_sessions APIs.
	V2MoneyManagementFundingSessions *v2moneymanagementfundingsession.Client
	// V2MoneyManagementInboundFundings is the client used to invoke /v2/money_management/inbound_fundings APIs.
	V2MoneyManagementInboundFundings *v2moneymanagementinboundfunding.Client
	// V2MoneyManagementInboundTransferMandates is the client used to invoke /v2/money_management/inbound_transfer_mandates APIs.
	V2MoneyManagementInboundTransferMandates *v2moneymanagementinboundtransfermandate.Client
	// V2MoneyManagementInboundTransfers is the client used to invoke /v2/money_management/inbound_transfers APIs.
	V2MoneyManagementInboundTransfers *v2moneymanagementinboundtransfer.Client
	// V2MoneyManagementOutboundPaymentQuotes is the client used to invoke /v2/money_management/outbound_payment_quotes APIs.
	V2MoneyManagementOutboundPaymentQuotes *v2moneymanagementoutboundpaymentquote.Client
	// V2MoneyManagementOutboundPayments is the client used to invoke /v2/money_management/outbound_payments APIs.
	V2MoneyManagementOutboundPayments *v2moneymanagementoutboundpayment.Client
	// V2MoneyManagementOutboundSetupIntents is the client used to invoke /v2/money_management/outbound_setup_intents APIs.
	V2MoneyManagementOutboundSetupIntents *v2moneymanagementoutboundsetupintent.Client
	// V2MoneyManagementOutboundTransfers is the client used to invoke /v2/money_management/outbound_transfers APIs.
	V2MoneyManagementOutboundTransfers *v2moneymanagementoutboundtransfer.Client
	// V2MoneyManagementPayoutIntents is the client used to invoke /v2/money_management/payout_intents APIs.
	V2MoneyManagementPayoutIntents *v2moneymanagementpayoutintent.Client
	// V2MoneyManagementPayoutMethods is the client used to invoke /v2/money_management/payout_methods APIs.
	V2MoneyManagementPayoutMethods *v2moneymanagementpayoutmethod.Client
	// V2MoneyManagementPayoutMethodsBankAccountSpecs is the client used to invoke payoutmethodsbankaccountspec related APIs.
	V2MoneyManagementPayoutMethodsBankAccountSpecs *v2moneymanagementpayoutmethodsbankaccountspec.Client
	// V2MoneyManagementReceivedCredits is the client used to invoke /v2/money_management/received_credits APIs.
	V2MoneyManagementReceivedCredits *v2moneymanagementreceivedcredit.Client
	// V2MoneyManagementReceivedDebitMandates is the client used to invoke /v2/money_management/received_debit_mandates APIs.
	V2MoneyManagementReceivedDebitMandates *v2moneymanagementreceiveddebitmandate.Client
	// V2MoneyManagementReceivedDebits is the client used to invoke /v2/money_management/received_debits APIs.
	V2MoneyManagementReceivedDebits *v2moneymanagementreceiveddebit.Client
	// V2MoneyManagementRecipientVerifications is the client used to invoke /v2/money_management/recipient_verifications APIs.
	V2MoneyManagementRecipientVerifications *v2moneymanagementrecipientverification.Client
	// V2MoneyManagementRewardProgramEnrollments is the client used to invoke /v2/money_management/reward_program_enrollments APIs.
	V2MoneyManagementRewardProgramEnrollments *v2moneymanagementrewardprogramenrollment.Client
	// V2MoneyManagementRewardPrograms is the client used to invoke /v2/money_management/reward_programs APIs.
	V2MoneyManagementRewardPrograms *v2moneymanagementrewardprogram.Client
	// V2MoneyManagementRewardProgramsRules is the client used to invoke /v2/money_management/reward_programs/{reward_program_id}/rules APIs.
	V2MoneyManagementRewardProgramsRules *v2moneymanagementrewardprogramsrule.Client
	// V2MoneyManagementSpendingMandates is the client used to invoke /v2/money_management/spending_mandates APIs.
	V2MoneyManagementSpendingMandates *v2moneymanagementspendingmandate.Client
	// V2MoneyManagementTestHelpers is the client used to invoke testhelper related APIs.
	V2MoneyManagementTestHelpers *v2moneymanagementtesthelper.Client
	// V2MoneyManagementTestHelpersFinancialAddresses is the client used to invoke financialaddress related APIs.
	V2MoneyManagementTestHelpersFinancialAddresses *v2moneymanagementtesthelpersfinancialaddress.Client
	// V2MoneyManagementTransactionEntries is the client used to invoke /v2/money_management/transaction_entries APIs.
	V2MoneyManagementTransactionEntries *v2moneymanagementtransactionentry.Client
	// V2MoneyManagementTransactions is the client used to invoke /v2/money_management/transactions APIs.
	V2MoneyManagementTransactions *v2moneymanagementtransaction.Client
	// V2NetworkBusinessProfiles is the client used to invoke businessprofile related APIs.
	V2NetworkBusinessProfiles *v2networkbusinessprofile.Client
	// V2OrchestratedCommerceAgreements is the client used to invoke /v2/orchestrated_commerce/agreements APIs.
	V2OrchestratedCommerceAgreements *v2orchestratedcommerceagreement.Client
	// V2PaymentsOffSessionPayments is the client used to invoke /v2/payments/off_session_payments APIs.
	V2PaymentsOffSessionPayments *v2paymentsoffsessionpayment.Client
	// V2PaymentsSettlementAllocationIntents is the client used to invoke /v2/payments/settlement_allocation_intents APIs.
	V2PaymentsSettlementAllocationIntents *v2paymentssettlementallocationintent.Client
	// V2PaymentsSettlementAllocationIntentsSplits is the client used to invoke /v2/payments/settlement_allocation_intents/{settlement_allocation_intent_id}/splits APIs.
	V2PaymentsSettlementAllocationIntentsSplits *v2paymentssettlementallocationintentssplit.Client
	// V2ProvisioningCatalogProviders is the client used to invoke /v2/provisioning/catalog/providers APIs.
	V2ProvisioningCatalogProviders *v2provisioningcatalogprovider.Client
	// V2ProvisioningCatalogServices is the client used to invoke /v2/provisioning/catalog/services APIs.
	V2ProvisioningCatalogServices *v2provisioningcatalogservice.Client
	// V2ProvisioningEligibilities is the client used to invoke eligibility related APIs.
	V2ProvisioningEligibilities *v2provisioningeligibility.Client
	// V2ProvisioningPaymentMethodRequests is the client used to invoke /v2/provisioning/payment_method_requests APIs.
	V2ProvisioningPaymentMethodRequests *v2provisioningpaymentmethodrequest.Client
	// V2ProvisioningPaymentProfiles is the client used to invoke paymentprofile related APIs.
	V2ProvisioningPaymentProfiles *v2provisioningpaymentprofile.Client
	// V2ProvisioningProjects is the client used to invoke /v2/provisioning/projects APIs.
	V2ProvisioningProjects *v2provisioningproject.Client
	// V2ProvisioningProviderConnectionRequests is the client used to invoke /v2/provisioning/provider_connection_requests APIs.
	V2ProvisioningProviderConnectionRequests *v2provisioningproviderconnectionrequest.Client
	// V2ProvisioningProviderConnections is the client used to invoke /v2/provisioning/provider_connections APIs.
	V2ProvisioningProviderConnections *v2provisioningproviderconnection.Client
	// V2ProvisioningResources is the client used to invoke /v2/provisioning/resources APIs.
	V2ProvisioningResources *v2provisioningresource.Client
	// V2ReportingReportRuns is the client used to invoke /v2/reporting/report_runs APIs.
	V2ReportingReportRuns *v2reportingreportrun.Client
	// V2ReportingReports is the client used to invoke report related APIs.
	V2ReportingReports *v2reportingreport.Client
	// V2RiskEvaluationOutcomes is the client used to invoke /v2/risk/evaluation_outcomes APIs.
	V2RiskEvaluationOutcomes *v2riskevaluationoutcome.Client
	// V2RiskForms is the client used to invoke form related APIs.
	V2RiskForms *v2riskform.Client
	// V2SignalsAccountActivities is the client used to invoke /v2/signals/account_activities APIs.
	V2SignalsAccountActivities *v2signalsaccountactivity.Client
	// V2SignalsAccountEvaluations is the client used to invoke /v2/signals/account_evaluations APIs.
	V2SignalsAccountEvaluations *v2signalsaccountevaluation.Client
	// V2SignalsAccountSignals is the client used to invoke /v2/signals/account_signals APIs.
	V2SignalsAccountSignals *v2signalsaccountsignal.Client
	// V2SignalsPaymentRetryEvaluations is the client used to invoke /v2/signals/payment_retry_evaluations APIs.
	V2SignalsPaymentRetryEvaluations *v2signalspaymentretryevaluation.Client
	// V2SignalsPaymentRetrySignals is the client used to invoke paymentretrysignal related APIs.
	V2SignalsPaymentRetrySignals *v2signalspaymentretrysignal.Client
	// V2TaxIntegrationConfigurations is the client used to invoke integrationconfiguration related APIs.
	V2TaxIntegrationConfigurations *v2taxintegrationconfiguration.Client
	// V2TaxManualRules is the client used to invoke /v2/tax/manual_rules APIs.
	V2TaxManualRules *v2taxmanualrule.Client
	// V2TaxOperations is the client used to invoke operation related APIs.
	V2TaxOperations *v2taxoperation.Client
	// V2TestHelpersMoneyManagementInboundTransfers is the client used to invoke inboundtransfer related APIs.
	V2TestHelpersMoneyManagementInboundTransfers *v2testhelpersmoneymanagementinboundtransfer.Client
	// V2TestHelpersMoneyManagements is the client used to invoke moneymanagement related APIs.
	V2TestHelpersMoneyManagements *v2testhelpersmoneymanagement.Client
	// WebhookEndpoints is the client used to invoke /v1/webhook_endpoints APIs.
	WebhookEndpoints *webhookendpoint.Client
}

// Deprecated: Use [stripe.NewClient] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (a *API) Init(key string, backends *stripe.Backends) {
	usage := []string{"stripe_client"}
	if backends == nil {
		backends = &stripe.Backends{
			API:         &stripe.UsageBackend{B: stripe.GetBackend(stripe.APIBackend), Usage: usage},
			Connect:     &stripe.UsageBackend{B: stripe.GetBackend(stripe.ConnectBackend), Usage: usage},
			Uploads:     &stripe.UsageBackend{B: stripe.GetBackend(stripe.UploadsBackend), Usage: usage},
			MeterEvents: &stripe.UsageBackend{B: stripe.GetBackend(stripe.MeterEventsBackend), Usage: usage},
		}
	}

	a.AccountLinks = &accountlink.Client{B: backends.API, Key: key}
	a.AccountNotices = &accountnotice.Client{B: backends.API, Key: key}
	a.Accounts = &account.Client{B: backends.API, Key: key}
	a.AccountSessions = &accountsession.Client{B: backends.API, Key: key}
	a.AccountSignals = &accountsignals.Client{B: backends.API, Key: key}
	a.ApplePayDomains = &applepaydomain.Client{B: backends.API, Key: key}
	a.ApplicationFees = &applicationfee.Client{B: backends.API, Key: key}
	a.AppsInstalls = &appsinstall.Client{B: backends.API, Key: key}
	a.AppsSecrets = &appssecret.Client{B: backends.API, Key: key}
	a.Balance = &balance.Client{B: backends.API, Key: key}
	a.BalanceSettings = &balancesettings.Client{B: backends.API, Key: key}
	a.BalanceTransactions = &balancetransaction.Client{B: backends.API, Key: key}
	a.BalanceTransfers = &balancetransfer.Client{B: backends.API, Key: key}
	a.BankAccounts = &bankaccount.Client{B: backends.API, Key: key}
	a.BillingAlertNotifications = &billingalertnotification.Client{B: backends.API, Key: key}
	a.BillingAlerts = &billingalert.Client{B: backends.API, Key: key}
	a.BillingAnalyticsMeterUsage = &billinganalyticsmeterusage.Client{B: backends.API, Key: key}
	a.BillingCreditBalanceSummary = &billingcreditbalancesummary.Client{B: backends.API, Key: key}
	a.BillingCreditBalanceTransactions = &billingcreditbalancetransaction.Client{B: backends.API, Key: key}
	a.BillingCreditGrants = &billingcreditgrant.Client{B: backends.API, Key: key}
	a.BillingFeedbackOptions = &billingfeedbackoption.Client{B: backends.API, Key: key}
	a.BillingMeterEventAdjustments = &billingmetereventadjustment.Client{B: backends.API, Key: key}
	a.BillingMeterEvents = &billingmeterevent.Client{B: backends.API, Key: key}
	a.BillingMeterEventSummaries = &billingmetereventsummary.Client{B: backends.API, Key: key}
	a.BillingMeters = &billingmeter.Client{B: backends.API, Key: key}
	a.BillingPortalConfigurations = &billingportalconfiguration.Client{B: backends.API, Key: key}
	a.BillingPortalSessions = &billingportalsession.Client{B: backends.API, Key: key}
	a.Capabilities = &capability.Client{B: backends.API, Key: key}
	a.CapitalFinancingOffers = &capitalfinancingoffer.Client{B: backends.API, Key: key}
	a.CapitalFinancingSummary = &capitalfinancingsummary.Client{B: backends.API, Key: key}
	a.CapitalFinancingTransactions = &capitalfinancingtransaction.Client{B: backends.API, Key: key}
	a.Cards = &card.Client{B: backends.API, Key: key}
	a.CashBalances = &cashbalance.Client{B: backends.API, Key: key}
	a.Charges = &charge.Client{B: backends.API, Key: key}
	a.CheckoutSessions = &checkoutsession.Client{B: backends.API, Key: key}
	a.ClimateOrders = &climateorder.Client{B: backends.API, Key: key}
	a.ClimateProducts = &climateproduct.Client{B: backends.API, Key: key}
	a.ClimateSuppliers = &climatesupplier.Client{B: backends.API, Key: key}
	a.ConfirmationTokens = &confirmationtoken.Client{B: backends.API, Key: key}
	a.CountrySpecs = &countryspec.Client{B: backends.API, Key: key}
	a.Coupons = &coupon.Client{B: backends.API, Key: key}
	a.CreditNotes = &creditnote.Client{B: backends.API, Key: key}
	a.CryptoCustomerConsumerWallets = &cryptocustomerconsumerwallet.Client{B: backends.API, Key: key}
	a.CryptoCustomerPaymentTokens = &cryptocustomerpaymenttoken.Client{B: backends.API, Key: key}
	a.CryptoCustomers = &cryptocustomer.Client{B: backends.API, Key: key}
	a.CryptoDepositAddresses = &cryptodepositaddress.Client{B: backends.API, Key: key}
	a.CryptoOnrampSessions = &cryptoonrampsession.Client{B: backends.API, Key: key}
	a.CryptoOnrampTransactionLimits = &cryptoonramptransactionlimits.Client{B: backends.API, Key: key}
	a.CustomerBalanceTransactions = &customerbalancetransaction.Client{B: backends.API, Key: key}
	a.CustomerCashBalanceTransactions = &customercashbalancetransaction.Client{B: backends.API, Key: key}
	a.Customers = &customer.Client{B: backends.API, Key: key}
	a.CustomerSessions = &customersession.Client{B: backends.API, Key: key}
	a.CustomerTaxExemptions = &customertaxexemption.Client{B: backends.API, Key: key}
	a.DelegatedCheckoutOrders = &delegatedcheckoutorder.Client{B: backends.API, Key: key}
	a.DelegatedCheckoutRequestedSessions = &delegatedcheckoutrequestedsession.Client{B: backends.API, Key: key}
	a.Disputes = &dispute.Client{B: backends.API, Key: key}
	a.EntitlementsActiveEntitlements = &entitlementsactiveentitlement.Client{B: backends.API, Key: key}
	a.EntitlementsFeatures = &entitlementsfeature.Client{B: backends.API, Key: key}
	a.EphemeralKeys = &ephemeralkey.Client{B: backends.API, Key: key}
	a.Events = &event.Client{B: backends.API, Key: key}
	a.ExternalAccounts = &externalaccount.Client{B: backends.API, Key: key}
	a.FeeRefunds = &feerefund.Client{B: backends.API, Key: key}
	a.FileLinks = &filelink.Client{B: backends.API, Key: key}
	a.Files = &file.Client{B: backends.API, BUploads: backends.Uploads, Key: key}
	a.FinancialConnectionsAccountInferredBalances = &financialconnectionsaccountinferredbalance.Client{B: backends.API, Key: key}
	a.FinancialConnectionsAccounts = &financialconnectionsaccount.Client{B: backends.API, Key: key}
	a.FinancialConnectionsAuthorizations = &financialconnectionsauthorization.Client{B: backends.API, Key: key}
	a.FinancialConnectionsConsents = &financialconnectionsconsent.Client{B: backends.API, Key: key}
	a.FinancialConnectionsInstitutions = &financialconnectionsinstitution.Client{B: backends.API, Key: key}
	a.FinancialConnectionsSessions = &financialconnectionssession.Client{B: backends.API, Key: key}
	a.FinancialConnectionsTransactions = &financialconnectionstransaction.Client{B: backends.API, Key: key}
	a.ForwardingRequests = &forwardingrequest.Client{B: backends.API, Key: key}
	a.FxQuotes = &fxquote.Client{B: backends.API, Key: key}
	a.GiftCardOperations = &giftcardoperation.Client{B: backends.API, Key: key}
	a.GiftCards = &giftcard.Client{B: backends.API, Key: key}
	a.IdentityBlocklistEntries = &identityblocklistentry.Client{B: backends.API, Key: key}
	a.IdentityVerificationReports = &identityverificationreport.Client{B: backends.API, Key: key}
	a.IdentityVerificationSessions = &identityverificationsession.Client{B: backends.API, Key: key}
	a.InvoiceItems = &invoiceitem.Client{B: backends.API, Key: key}
	a.InvoiceLineItems = &invoicelineitem.Client{B: backends.API, Key: key}
	a.InvoicePayments = &invoicepayment.Client{B: backends.API, Key: key}
	a.InvoiceRenderingTemplates = &invoicerenderingtemplate.Client{B: backends.API, Key: key}
	a.Invoices = &invoice.Client{B: backends.API, Key: key}
	a.IssuingAuthorizations = &issuingauthorization.Client{B: backends.API, Key: key}
	a.IssuingCardholders = &issuingcardholder.Client{B: backends.API, Key: key}
	a.IssuingCards = &issuingcard.Client{B: backends.API, Key: key}
	a.IssuingCreditUnderwritingRecords = &issuingcreditunderwritingrecord.Client{B: backends.API, Key: key}
	a.IssuingDisputes = &issuingdispute.Client{B: backends.API, Key: key}
	a.IssuingDisputeSettlementDetails = &issuingdisputesettlementdetail.Client{B: backends.API, Key: key}
	a.IssuingFraudLiabilityDebits = &issuingfraudliabilitydebit.Client{B: backends.API, Key: key}
	a.IssuingPersonalizationDesigns = &issuingpersonalizationdesign.Client{B: backends.API, Key: key}
	a.IssuingPhysicalBundles = &issuingphysicalbundle.Client{B: backends.API, Key: key}
	a.IssuingPrograms = &issuingprogram.Client{B: backends.API, Key: key}
	a.IssuingTokens = &issuingtoken.Client{B: backends.API, Key: key}
	a.IssuingTransactions = &issuingtransaction.Client{B: backends.API, Key: key}
	a.LoginLinks = &loginlink.Client{B: backends.API, Key: key}
	a.Mandates = &mandate.Client{B: backends.API, Key: key}
	a.Margins = &margin.Client{B: backends.API, Key: key}
	a.OAuth = &oauth.Client{B: backends.Connect, Key: key}
	a.OrchestrationPaymentAttempts = &orchestrationpaymentattempt.Client{B: backends.API, Key: key}
	a.Orders = &order.Client{B: backends.API, Key: key}
	a.PaymentAttemptRecords = &paymentattemptrecord.Client{B: backends.API, Key: key}
	a.PaymentIntentAmountDetailsLineItems = &paymentintentamountdetailslineitem.Client{B: backends.API, Key: key}
	a.PaymentIntents = &paymentintent.Client{B: backends.API, Key: key}
	a.PaymentLinks = &paymentlink.Client{B: backends.API, Key: key}
	a.PaymentLocationCapabilities = &paymentlocationcapability.Client{B: backends.API, Key: key}
	a.PaymentLocations = &paymentlocation.Client{B: backends.API, Key: key}
	a.PaymentMethodConfigurations = &paymentmethodconfiguration.Client{B: backends.API, Key: key}
	a.PaymentMethodDomains = &paymentmethoddomain.Client{B: backends.API, Key: key}
	a.PaymentMethods = &paymentmethod.Client{B: backends.API, Key: key}
	a.PaymentPlans = &paymentplan.Client{B: backends.API, Key: key}
	a.PaymentRecords = &paymentrecord.Client{B: backends.API, Key: key}
	a.PaymentSources = &paymentsource.Client{B: backends.API, Key: key}
	a.Payouts = &payout.Client{B: backends.API, Key: key}
	a.Persons = &person.Client{B: backends.API, Key: key}
	a.Plans = &plan.Client{B: backends.API, Key: key}
	a.Prices = &price.Client{B: backends.API, Key: key}
	a.PricingExperiments = &pricingexperiment.Client{B: backends.API, Key: key}
	a.PrivacyRedactionJobs = &privacyredactionjob.Client{B: backends.API, Key: key}
	a.PrivacyRedactionJobValidationErrors = &privacyredactionjobvalidationerror.Client{B: backends.API, Key: key}
	a.ProductCatalogTrialOffers = &productcatalogtrialoffer.Client{B: backends.API, Key: key}
	a.ProductFeatures = &productfeature.Client{B: backends.API, Key: key}
	a.Products = &product.Client{B: backends.API, Key: key}
	a.PromotionCodes = &promotioncode.Client{B: backends.API, Key: key}
	a.QuotePreviewInvoices = &quotepreviewinvoice.Client{B: backends.API, Key: key}
	a.QuotePreviewSubscriptionSchedules = &quotepreviewsubscriptionschedule.Client{B: backends.API, Key: key}
	a.Quotes = &quote.Client{B: backends.API, BUploads: backends.Uploads, Key: key}
	a.RadarAccountEvaluations = &radaraccountevaluation.Client{B: backends.API, Key: key}
	a.RadarBillingEvaluations = &radarbillingevaluation.Client{B: backends.API, Key: key}
	a.RadarCustomerEvaluations = &radarcustomerevaluation.Client{B: backends.API, Key: key}
	a.RadarEarlyFraudWarnings = &radarearlyfraudwarning.Client{B: backends.API, Key: key}
	a.RadarIssuingAuthorizationEvaluations = &radarissuingauthorizationevaluation.Client{B: backends.API, Key: key}
	a.RadarPaymentEvaluations = &radarpaymentevaluation.Client{B: backends.API, Key: key}
	a.RadarValueListItems = &radarvaluelistitem.Client{B: backends.API, Key: key}
	a.RadarValueLists = &radarvaluelist.Client{B: backends.API, Key: key}
	a.Refunds = &refund.Client{B: backends.API, Key: key}
	a.ReportingReportRuns = &reportingreportrun.Client{B: backends.API, Key: key}
	a.ReportingReportTypes = &reportingreporttype.Client{B: backends.API, Key: key}
	a.ReserveHolds = &reservehold.Client{B: backends.API, Key: key}
	a.ReservePlans = &reserveplan.Client{B: backends.API, Key: key}
	a.ReserveReleases = &reserverelease.Client{B: backends.API, Key: key}
	a.Reviews = &review.Client{B: backends.API, Key: key}
	a.RiskForms = &riskform.Client{B: backends.API, Key: key}
	a.SetupAttempts = &setupattempt.Client{B: backends.API, Key: key}
	a.SetupIntents = &setupintent.Client{B: backends.API, Key: key}
	a.SharedPaymentGrantedTokens = &sharedpaymentgrantedtoken.Client{B: backends.API, Key: key}
	a.SharedPaymentIssuedTokens = &sharedpaymentissuedtoken.Client{B: backends.API, Key: key}
	a.ShippingRates = &shippingrate.Client{B: backends.API, Key: key}
	a.SigmaScheduledQueryRuns = &sigmascheduledqueryrun.Client{B: backends.API, Key: key}
	a.Sources = &source.Client{B: backends.API, Key: key}
	a.SourceTransactions = &sourcetransaction.Client{B: backends.API, Key: key}
	a.SubscriptionItems = &subscriptionitem.Client{B: backends.API, Key: key}
	a.Subscriptions = &subscription.Client{B: backends.API, Key: key}
	a.SubscriptionSchedules = &subscriptionschedule.Client{B: backends.API, Key: key}
	a.TaxAssociations = &taxassociation.Client{B: backends.API, Key: key}
	a.TaxCalculations = &taxcalculation.Client{B: backends.API, Key: key}
	a.TaxCertificates = &taxcertificate.Client{B: backends.API, Key: key}
	a.TaxCodes = &taxcode.Client{B: backends.API, Key: key}
	a.TaxForms = &taxform.Client{B: backends.API, BUploads: backends.Uploads, Key: key}
	a.TaxFunds = &taxfund.Client{B: backends.API, Key: key}
	a.TaxIDs = &taxid.Client{B: backends.API, Key: key}
	a.TaxLocations = &taxlocation.Client{B: backends.API, Key: key}
	a.TaxRates = &taxrate.Client{B: backends.API, Key: key}
	a.TaxRegistrations = &taxregistration.Client{B: backends.API, Key: key}
	a.TaxSettings = &taxsettings.Client{B: backends.API, Key: key}
	a.TaxTransactions = &taxtransaction.Client{B: backends.API, Key: key}
	a.TerminalConfigurations = &terminalconfiguration.Client{B: backends.API, Key: key}
	a.TerminalConnectionTokens = &terminalconnectiontoken.Client{B: backends.API, Key: key}
	a.TerminalDeployPlans = &terminaldeployplan.Client{B: backends.API, Key: key}
	a.TerminalDeviceAssets = &terminaldeviceasset.Client{B: backends.API, Key: key}
	a.TerminalDeviceAssetVersions = &terminaldeviceassetversion.Client{B: backends.API, Key: key}
	a.TerminalDeviceDeployGroups = &terminaldevicedeploygroup.Client{B: backends.API, Key: key}
	a.TerminalLocations = &terminallocation.Client{B: backends.API, Key: key}
	a.TerminalOnboardingLinks = &terminalonboardinglink.Client{B: backends.API, Key: key}
	a.TerminalReaderCollectedData = &terminalreadercollecteddata.Client{B: backends.API, Key: key}
	a.TerminalReaders = &terminalreader.Client{B: backends.API, Key: key}
	a.TestHelpersCapitalFinancingOffers = &testhelperscapitalfinancingoffer.Client{B: backends.API, Key: key}
	a.TestHelpersConfirmationTokens = &testhelpersconfirmationtoken.Client{B: backends.API, Key: key}
	a.TestHelpersCustomers = &testhelperscustomer.Client{B: backends.API, Key: key}
	a.TestHelpersIssuingAuthorizations = &testhelpersissuingauthorization.Client{B: backends.API, Key: key}
	a.TestHelpersIssuingCards = &testhelpersissuingcard.Client{B: backends.API, Key: key}
	a.TestHelpersIssuingDisputes = &testhelpersissuingdispute.Client{B: backends.API, Key: key}
	a.TestHelpersIssuingPersonalizationDesigns = &testhelpersissuingpersonalizationdesign.Client{B: backends.API, Key: key}
	a.TestHelpersIssuingTransactions = &testhelpersissuingtransaction.Client{B: backends.API, Key: key}
	a.TestHelpersPaymentIntents = &testhelperspaymentintent.Client{B: backends.API, Key: key}
	a.TestHelpersRefunds = &testhelpersrefund.Client{B: backends.API, Key: key}
	a.TestHelpersSharedPaymentGrantedTokens = &testhelperssharedpaymentgrantedtoken.Client{B: backends.API, Key: key}
	a.TestHelpersTerminalReaders = &testhelpersterminalreader.Client{B: backends.API, Key: key}
	a.TestHelpersTestClocks = &testhelperstestclock.Client{B: backends.API, Key: key}
	a.TestHelpersTreasuryInboundTransfers = &testhelperstreasuryinboundtransfer.Client{B: backends.API, Key: key}
	a.TestHelpersTreasuryOutboundPayments = &testhelperstreasuryoutboundpayment.Client{B: backends.API, Key: key}
	a.TestHelpersTreasuryOutboundTransfers = &testhelperstreasuryoutboundtransfer.Client{B: backends.API, Key: key}
	a.TestHelpersTreasuryReceivedCredits = &testhelperstreasuryreceivedcredit.Client{B: backends.API, Key: key}
	a.TestHelpersTreasuryReceivedDebits = &testhelperstreasuryreceiveddebit.Client{B: backends.API, Key: key}
	a.ThreeDSecureAuthentications = &threedsecureauthentication.Client{B: backends.API, Key: key}
	a.Tokens = &token.Client{B: backends.API, Key: key}
	a.Topups = &topup.Client{B: backends.API, Key: key}
	a.TransferReversals = &transferreversal.Client{B: backends.API, Key: key}
	a.Transfers = &transfer.Client{B: backends.API, Key: key}
	a.TreasuryCreditReversals = &treasurycreditreversal.Client{B: backends.API, Key: key}
	a.TreasuryDebitReversals = &treasurydebitreversal.Client{B: backends.API, Key: key}
	a.TreasuryFinancialAccounts = &treasuryfinancialaccount.Client{B: backends.API, Key: key}
	a.TreasuryInboundTransfers = &treasuryinboundtransfer.Client{B: backends.API, Key: key}
	a.TreasuryOutboundPayments = &treasuryoutboundpayment.Client{B: backends.API, Key: key}
	a.TreasuryOutboundTransfers = &treasuryoutboundtransfer.Client{B: backends.API, Key: key}
	a.TreasuryReceivedCredits = &treasuryreceivedcredit.Client{B: backends.API, Key: key}
	a.TreasuryReceivedDebits = &treasuryreceiveddebit.Client{B: backends.API, Key: key}
	a.TreasuryTransactionEntries = &treasurytransactionentry.Client{B: backends.API, Key: key}
	a.TreasuryTransactions = &treasurytransaction.Client{B: backends.API, Key: key}
	a.V2BillingBillSettings = &v2billingbillsetting.Client{B: backends.API, Key: key}
	a.V2BillingBillSettingsVersions = &v2billingbillsettingsversion.Client{B: backends.API, Key: key}
	a.V2BillingCollectionSettings = &v2billingcollectionsetting.Client{B: backends.API, Key: key}
	a.V2BillingCollectionSettingsVersions = &v2billingcollectionsettingsversion.Client{B: backends.API, Key: key}
	a.V2BillingContracts = &v2billingcontract.Client{B: backends.API, Key: key}
	a.V2BillingContractsTerms = &v2billingcontractsterm.Client{B: backends.API, Key: key}
	a.V2BillingContractsTermsQuantityChanges = &v2billingcontractstermsquantitychange.Client{B: backends.API, Key: key}
	a.V2BillingCustomPricingUnits = &v2billingcustompricingunit.Client{B: backends.API, Key: key}
	a.V2BillingGroups = &v2billinggroup.Client{B: backends.API, Key: key}
	a.V2BillingGroupsInvoices = &v2billinggroupsinvoice.Client{B: backends.API, Key: key}
	a.V2BillingGroupsSpendModifierRules = &v2billinggroupsspendmodifierrule.Client{B: backends.API, Key: key}
	a.V2BillingIntents = &v2billingintent.Client{B: backends.API, Key: key}
	a.V2BillingIntentsActions = &v2billingintentsaction.Client{B: backends.API, Key: key}
	a.V2BillingLicensedItems = &v2billinglicenseditem.Client{B: backends.API, Key: key}
	a.V2BillingLicenseFees = &v2billinglicensefee.Client{B: backends.API, Key: key}
	a.V2BillingLicenseFeesVersions = &v2billinglicensefeesversion.Client{B: backends.API, Key: key}
	a.V2BillingMeteredItems = &v2billingmetereditem.Client{B: backends.API, Key: key}
	a.V2BillingMeterEventAdjustments = &v2billingmetereventadjustment.Client{B: backends.API, Key: key}
	a.V2BillingMeterEvents = &v2billingmeterevent.Client{B: backends.API, Key: key}
	a.V2BillingMeterEventSessions = &v2billingmetereventsession.Client{B: backends.API, Key: key}
	a.V2BillingMeterEventStreams = &v2billingmetereventstream.Client{BMeterEvents: backends.MeterEvents, Key: key}
	a.V2BillingOneTimeItems = &v2billingonetimeitem.Client{B: backends.API, Key: key}
	a.V2BillingPricingPlans = &v2billingpricingplan.Client{B: backends.API, Key: key}
	a.V2BillingPricingPlansComponents = &v2billingpricingplanscomponent.Client{B: backends.API, Key: key}
	a.V2BillingPricingPlanSubscriptions = &v2billingpricingplansubscription.Client{B: backends.API, Key: key}
	a.V2BillingPricingPlansVersions = &v2billingpricingplansversion.Client{B: backends.API, Key: key}
	a.V2BillingProfiles = &v2billingprofile.Client{B: backends.API, Key: key}
	a.V2BillingRateCards = &v2billingratecard.Client{B: backends.API, Key: key}
	a.V2BillingRateCardsCustomPricingUnitOverageRates = &v2billingratecardscustompricingunitoveragerate.Client{B: backends.API, Key: key}
	a.V2BillingRateCardsRates = &v2billingratecardsrate.Client{B: backends.API, Key: key}
	a.V2BillingRateCardSubscriptions = &v2billingratecardsubscription.Client{B: backends.API, Key: key}
	a.V2BillingRateCardsVersions = &v2billingratecardsversion.Client{B: backends.API, Key: key}
	a.V2BillingServiceActions = &v2billingserviceaction.Client{B: backends.API, Key: key}
	a.V2CoreAccountEvaluations = &v2coreaccountevaluation.Client{B: backends.API, Key: key}
	a.V2CoreAccountLinks = &v2coreaccountlink.Client{B: backends.API, Key: key}
	a.V2CoreAccounts = &v2coreaccount.Client{B: backends.API, Key: key}
	a.V2CoreAccountSessions = &v2coreaccountsession.Client{B: backends.API, Key: key}
	a.V2CoreAccountsMerges = &v2coreaccountsmerge.Client{B: backends.API, Key: key}
	a.V2CoreAccountsPersons = &v2coreaccountsperson.Client{B: backends.API, Key: key}
	a.V2CoreAccountsPersonTokens = &v2coreaccountspersontoken.Client{B: backends.API, Key: key}
	a.V2CoreAccountTokens = &v2coreaccounttoken.Client{B: backends.API, Key: key}
	a.V2CoreApprovalRequests = &v2coreapprovalrequest.Client{B: backends.API, Key: key}
	a.V2CoreBatchJobs = &v2corebatchjob.Client{B: backends.API, Key: key}
	a.V2CoreClaimableSandboxes = &v2coreclaimablesandbox.Client{B: backends.API, Key: key}
	a.V2CoreConnectionSessions = &v2coreconnectionsession.Client{B: backends.API, Key: key}
	a.V2CoreEventDestinations = &v2coreeventdestination.Client{B: backends.API, Key: key}
	a.V2CoreEvents = &v2coreevent.Client{B: backends.API, Key: key}
	a.V2CoreFeeBatches = &v2corefeebatch.Client{B: backends.API, Key: key}
	a.V2CoreFeeEntries = &v2corefeeentry.Client{B: backends.API, Key: key}
	a.V2CoreHealthAlerts = &v2corehealthalert.Client{B: backends.API, Key: key}
	a.V2CoreHealthAlertsHistories = &v2corehealthalertshistory.Client{B: backends.API, Key: key}
	a.V2CoreVaultGBBankAccounts = &v2corevaultgbbankaccount.Client{B: backends.API, Key: key}
	a.V2CoreVaultNetworkTokens = &v2corevaultnetworktoken.Client{B: backends.API, Key: key}
	a.V2CoreVaultOutboundRoutes = &v2corevaultoutboundroute.Client{B: backends.API, Key: key}
	a.V2CoreVaultUSBankAccounts = &v2corevaultusbankaccount.Client{B: backends.API, Key: key}
	a.V2DataAnalyticsMetricQueries = &v2dataanalyticsmetricquery.Client{B: backends.API, Key: key}
	a.V2DataOperations = &v2dataoperation.Client{B: backends.API, Key: key}
	a.V2DataQueryRuns = &v2dataqueryrun.Client{B: backends.API, Key: key}
	a.V2DataReportingQueryRuns = &v2datareportingqueryrun.Client{B: backends.API, Key: key}
	a.V2DataReportRuns = &v2datareportrun.Client{B: backends.API, Key: key}
	a.V2DataReports = &v2datareport.Client{B: backends.API, Key: key}
	a.V2DataSchemas = &v2dataschema.Client{B: backends.API, Key: key}
	a.V2ExtendExtensions = &v2extendextension.Client{B: backends.API, Key: key}
	a.V2ExtendExtensionsVersions = &v2extendextensionsversion.Client{B: backends.API, Key: key}
	a.V2ExtendObjectDefinitions = &v2extendobjectdefinition.Client{B: backends.API, Key: key}
	a.V2ExtendObjectDefinitionsVersions = &v2extendobjectdefinitionsversion.Client{B: backends.API, Key: key}
	a.V2ExtendWorkflowRuns = &v2extendworkflowrun.Client{B: backends.API, Key: key}
	a.V2ExtendWorkflows = &v2extendworkflow.Client{B: backends.API, Key: key}
	a.V2IamActivityLogs = &v2iamactivitylog.Client{B: backends.API, Key: key}
	a.V2IamAPIKeys = &v2iamapikey.Client{B: backends.API, Key: key}
	a.V2MoneyManagementAdjustments = &v2moneymanagementadjustment.Client{B: backends.API, Key: key}
	a.V2MoneyManagementCurrencyConversions = &v2moneymanagementcurrencyconversion.Client{B: backends.API, Key: key}
	a.V2MoneyManagementDebitDisputes = &v2moneymanagementdebitdispute.Client{B: backends.API, Key: key}
	a.V2MoneyManagementDisputeAdjustments = &v2moneymanagementdisputeadjustment.Client{B: backends.API, Key: key}
	a.V2MoneyManagementDisputes = &v2moneymanagementdispute.Client{B: backends.API, Key: key}
	a.V2MoneyManagementEarnedCredits = &v2moneymanagementearnedcredit.Client{B: backends.API, Key: key}
	a.V2MoneyManagementFinancialAccounts = &v2moneymanagementfinancialaccount.Client{B: backends.API, Key: key}
	a.V2MoneyManagementFinancialAccountsStatements = &v2moneymanagementfinancialaccountsstatement.Client{B: backends.API, Key: key}
	a.V2MoneyManagementFinancialAccountsWalletExports = &v2moneymanagementfinancialaccountswalletexport.Client{B: backends.API, Key: key}
	a.V2MoneyManagementFinancialAddresses = &v2moneymanagementfinancialaddress.Client{B: backends.API, Key: key}
	a.V2MoneyManagementFundingIntents = &v2moneymanagementfundingintent.Client{B: backends.API, Key: key}
	a.V2MoneyManagementFundingSessions = &v2moneymanagementfundingsession.Client{B: backends.API, Key: key}
	a.V2MoneyManagementInboundFundings = &v2moneymanagementinboundfunding.Client{B: backends.API, Key: key}
	a.V2MoneyManagementInboundTransferMandates = &v2moneymanagementinboundtransfermandate.Client{B: backends.API, Key: key}
	a.V2MoneyManagementInboundTransfers = &v2moneymanagementinboundtransfer.Client{B: backends.API, Key: key}
	a.V2MoneyManagementOutboundPaymentQuotes = &v2moneymanagementoutboundpaymentquote.Client{B: backends.API, Key: key}
	a.V2MoneyManagementOutboundPayments = &v2moneymanagementoutboundpayment.Client{B: backends.API, Key: key}
	a.V2MoneyManagementOutboundSetupIntents = &v2moneymanagementoutboundsetupintent.Client{B: backends.API, Key: key}
	a.V2MoneyManagementOutboundTransfers = &v2moneymanagementoutboundtransfer.Client{B: backends.API, Key: key}
	a.V2MoneyManagementPayoutIntents = &v2moneymanagementpayoutintent.Client{B: backends.API, Key: key}
	a.V2MoneyManagementPayoutMethods = &v2moneymanagementpayoutmethod.Client{B: backends.API, Key: key}
	a.V2MoneyManagementPayoutMethodsBankAccountSpecs = &v2moneymanagementpayoutmethodsbankaccountspec.Client{B: backends.API, Key: key}
	a.V2MoneyManagementReceivedCredits = &v2moneymanagementreceivedcredit.Client{B: backends.API, Key: key}
	a.V2MoneyManagementReceivedDebitMandates = &v2moneymanagementreceiveddebitmandate.Client{B: backends.API, Key: key}
	a.V2MoneyManagementReceivedDebits = &v2moneymanagementreceiveddebit.Client{B: backends.API, Key: key}
	a.V2MoneyManagementRecipientVerifications = &v2moneymanagementrecipientverification.Client{B: backends.API, Key: key}
	a.V2MoneyManagementRewardProgramEnrollments = &v2moneymanagementrewardprogramenrollment.Client{B: backends.API, Key: key}
	a.V2MoneyManagementRewardPrograms = &v2moneymanagementrewardprogram.Client{B: backends.API, Key: key}
	a.V2MoneyManagementRewardProgramsRules = &v2moneymanagementrewardprogramsrule.Client{B: backends.API, Key: key}
	a.V2MoneyManagementSpendingMandates = &v2moneymanagementspendingmandate.Client{B: backends.API, Key: key}
	a.V2MoneyManagementTestHelpers = &v2moneymanagementtesthelper.Client{B: backends.API, Key: key}
	a.V2MoneyManagementTestHelpersFinancialAddresses = &v2moneymanagementtesthelpersfinancialaddress.Client{B: backends.API, Key: key}
	a.V2MoneyManagementTransactionEntries = &v2moneymanagementtransactionentry.Client{B: backends.API, Key: key}
	a.V2MoneyManagementTransactions = &v2moneymanagementtransaction.Client{B: backends.API, Key: key}
	a.V2NetworkBusinessProfiles = &v2networkbusinessprofile.Client{B: backends.API, Key: key}
	a.V2OrchestratedCommerceAgreements = &v2orchestratedcommerceagreement.Client{B: backends.API, Key: key}
	a.V2PaymentsOffSessionPayments = &v2paymentsoffsessionpayment.Client{B: backends.API, Key: key}
	a.V2PaymentsSettlementAllocationIntents = &v2paymentssettlementallocationintent.Client{B: backends.API, Key: key}
	a.V2PaymentsSettlementAllocationIntentsSplits = &v2paymentssettlementallocationintentssplit.Client{B: backends.API, Key: key}
	a.V2ProvisioningCatalogProviders = &v2provisioningcatalogprovider.Client{B: backends.API, Key: key}
	a.V2ProvisioningCatalogServices = &v2provisioningcatalogservice.Client{B: backends.API, Key: key}
	a.V2ProvisioningEligibilities = &v2provisioningeligibility.Client{B: backends.API, Key: key}
	a.V2ProvisioningPaymentMethodRequests = &v2provisioningpaymentmethodrequest.Client{B: backends.API, Key: key}
	a.V2ProvisioningPaymentProfiles = &v2provisioningpaymentprofile.Client{B: backends.API, Key: key}
	a.V2ProvisioningProjects = &v2provisioningproject.Client{B: backends.API, Key: key}
	a.V2ProvisioningProviderConnectionRequests = &v2provisioningproviderconnectionrequest.Client{B: backends.API, Key: key}
	a.V2ProvisioningProviderConnections = &v2provisioningproviderconnection.Client{B: backends.API, Key: key}
	a.V2ProvisioningResources = &v2provisioningresource.Client{B: backends.API, Key: key}
	a.V2ReportingReportRuns = &v2reportingreportrun.Client{B: backends.API, Key: key}
	a.V2ReportingReports = &v2reportingreport.Client{B: backends.API, Key: key}
	a.V2RiskEvaluationOutcomes = &v2riskevaluationoutcome.Client{B: backends.API, Key: key}
	a.V2RiskForms = &v2riskform.Client{B: backends.API, Key: key}
	a.V2SignalsAccountActivities = &v2signalsaccountactivity.Client{B: backends.API, Key: key}
	a.V2SignalsAccountEvaluations = &v2signalsaccountevaluation.Client{B: backends.API, Key: key}
	a.V2SignalsAccountSignals = &v2signalsaccountsignal.Client{B: backends.API, Key: key}
	a.V2SignalsPaymentRetryEvaluations = &v2signalspaymentretryevaluation.Client{B: backends.API, Key: key}
	a.V2SignalsPaymentRetrySignals = &v2signalspaymentretrysignal.Client{B: backends.API, Key: key}
	a.V2TaxIntegrationConfigurations = &v2taxintegrationconfiguration.Client{B: backends.API, Key: key}
	a.V2TaxManualRules = &v2taxmanualrule.Client{B: backends.API, Key: key}
	a.V2TaxOperations = &v2taxoperation.Client{B: backends.API, Key: key}
	a.V2TestHelpersMoneyManagementInboundTransfers = &v2testhelpersmoneymanagementinboundtransfer.Client{B: backends.API, Key: key}
	a.V2TestHelpersMoneyManagements = &v2testhelpersmoneymanagement.Client{B: backends.API, Key: key}
	a.WebhookEndpoints = &webhookendpoint.Client{B: backends.API, Key: key}
}

// New creates a new Stripe client with the appropriate secret key
// as well as providing the ability to override the backends as needed.
//
// Deprecated: Use [stripe.NewClient] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func New(key string, backends *stripe.Backends) *API {
	api := API{}
	api.Init(key, backends)
	return &api
}
