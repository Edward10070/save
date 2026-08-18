package domain

import "testing"

func TestPersonalAlertDoesNotUseIncidentLifecycle(t *testing.T) {
	alert := PersonalAlert{AlertID: "alert-1", UserID: "usr-1", ScopeType: ScopeInstrument, ScopeID: "BTC-USDT", TitleKey: "price.high", Severity: AlertNotice, Status: AlertActive, Version: 1}
	if err := alert.Validate(); err != nil {
		t.Fatal(err)
	}
	read, changed := alert.MarkRead()
	if !changed || read.Status != AlertRead || read.Version != 2 {
		t.Fatalf("read=%+v changed=%v", read, changed)
	}
	dismissed, changed := read.Dismiss()
	if !changed || dismissed.Status != AlertDismissed || dismissed.Version != 3 {
		t.Fatalf("dismissed=%+v changed=%v", dismissed, changed)
	}
}
