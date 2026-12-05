package compare

import (
	"testing"

	"github.com/ZhijieGears/identifier/v3/ops"
)

// TestWaybillAgainstTrackingNumberData checks the S10 test numbers of tracking_number_data, the reference
// (couriers/s10.json at commit 03af203, MIT, https://github.com/jkeen/tracking_number_data): its S10 check is
// modulo 11 with weights 8 6 4 2 3 5 9 7 and an existing country, as UPU S10-12.
func TestWaybillAgainstTrackingNumberData(t *testing.T) {
	for v, want := range map[string]bool{
		"RB123456785GB": true, "RB123456785US": true, "RB123456785CV": true, "RB123456785CF": true,
		"RB123456786US": false, "RB123456785XX": false,
	} {
		if got := ops.Waybill(v).Valid; got != want {
			t.Errorf("%s: own %v, tracking_number_data %v", v, got, want)
		}
	}
}
