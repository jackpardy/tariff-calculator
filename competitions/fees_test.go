package competitions

import "testing"

func TestFees(t *testing.T) {
	f := Fees{PerEntry: map[string]int{Trampoline: 1200, Synchro: 1550}, PerClub: 2500}
	if got := f.Money(1200); got != "€12" || f.Money(873400) != "€8,734" {
		t.Errorf("whole euros: %s", got)
	}
	if got := (Fees{Currency: CurrencyGBP}).Money(1550); got != "£15.50" {
		t.Errorf("pence: %s", got)
	}
	for in, want := range map[string]int{"12": 1200, "12.5": 1250, "€12.50": 1250, "12,50": 1250, "12.": 1200, ".5": 50, "": 0} {
		if got, err := ParseMoney(in); err != nil || got != want {
			t.Errorf("%q: %d %v", in, got, err)
		}
	}
	if got, err := ParsePayment("1500"); err != nil || got != 150000 {
		t.Errorf("a payment over one fee's most: %d %v", got, err)
	}
	for _, bad := range []string{"-1", "abc", "5000", "1,000", "1.000", "1,234.50", "1.234,50", "1e3", "0x10", "1_0", "+5", ".", "inf", "nan", "1.2.3"} {
		if _, err := ParseMoney(bad); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
	if got, err := ParsePayment("1e3"); err == nil {
		t.Errorf("a payment is written out: %d", got)
	}
	entries := []Entry{
		{Gymnast: "Ann", Level: "BUCS L3"},
		{Gymnast: "Bea", Discipline: Synchro, Level: "BUCS L3", Partner: &Partner{Name: "Cat"}},
		{Gymnast: "Dee", Discipline: Tumbling, Level: "Novice"}, // no tumbling fee
	}
	lines, total := f.Invoice(entries, true)
	if total != 2500+1200+1550 || len(lines) != 3 || lines[0].What != "Club fee" || lines[1].What != "Ann · BUCS L3" {
		t.Errorf("the club's invoice: %v %d", lines, total)
	}
	if _, total := f.Invoice(entries[:1], false); total != 1200 {
		t.Errorf("an individual pays no club fee: %d", total)
	}
	if (Fees{}).On() || !f.On() {
		t.Error("whether anything's charged")
	}
}
