package multicastsetup

import "testing"

func TestClassBTimeOutPeriodicity(t *testing.T) {
	for periodicity := range uint8(8) {
		for timeOut := range uint8(16) {
			want := McClassBSessionReqPayloadTimeOutPeriodicity{Periodicity: periodicity, TimeOut: timeOut}
			b, err := McClassBSessionReqPayload{TimeOutPeriodicity: want}.MarshalBinary()
			if err != nil || b[5] != periodicity<<4|timeOut {
				t.Fatalf("%+v is written as %#x, %v", want, b[5], err)
			}
			var got McClassBSessionReqPayload
			b[5] |= 0x80 // RFU
			if err := got.UnmarshalBinary(b); err != nil || got.TimeOutPeriodicity != want {
				t.Fatalf("%+v is read as %+v, %v", want, got.TimeOutPeriodicity, err)
			}
		}
	}
}

func TestGroupStatusAnsOverwritesOldState(t *testing.T) {
	p := McGroupStatusAnsPayload{Items: make([]McGroupStatusAnsPayloadItem, 1)}
	p.Status.AnsGroupMask[0] = true
	if err := p.UnmarshalBinary([]byte{0}); err != nil || p.Items != nil || p.Status.AnsGroupMask[0] {
		t.Fatalf("%+v, %v", p, err)
	}
}
