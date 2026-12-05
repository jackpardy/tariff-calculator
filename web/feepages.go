package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"tariffCalculator/competitions"
	"tariffCalculator/store"
	"tariffCalculator/views"
)

// Entry fees (roadmap 2026-10-08): the organiser sets what's charged and
// records payments; each club and individual sees what they owe, with an
// invoice to print.

func (p *competitionPages) registerFees(handle func(string, http.HandlerFunc)) {
	handle("GET /competitions/admin/{token}/fees", p.fees)
	handle("POST /competitions/admin/{token}/fees/settings", p.setFees)
	handle("POST /competitions/admin/{token}/fees/payments", p.addPayment)
	handle("POST /competitions/admin/{token}/fees/payments/{id}/remove", p.removePayment)
	handle("GET /competitions/admin/{token}/fees/invoice", p.adminInvoice)
	handle("GET /clubs/admin/{token}/competitions/{id}/invoice", p.clubInvoice)
	handle("GET /competitions/entry/{token}/invoice", p.individualInvoice)
}

// account is what one payer (a club, or an individual's entry) owes.
type account struct {
	key, name string
	// aliases are its other keys: someone entering on their own pays once
	// for all their entries, each entry's key (where payments were recorded
	// before) finding the one account.
	aliases   []string
	club      bool
	entries   []store.Entry
	lines     []competitions.InvoiceLine
	due, paid int
	payments  []store.Payment
}

// clubPayer and entryPayer are payers' keys.
func clubPayer(clubID string) string   { return "club:" + clubID }
func entryPayer(entryID string) string { return "entry:" + entryID }

// accounts are every payer with entries (or payments): clubs as their
// entries came, then individuals, each person one account however many
// disciplines they enter (keyed by their first entry).
func (p *competitionPages) accounts(ctx context.Context, c store.Competition) ([]account, error) {
	all, err := p.entriesOf(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	payments, err := p.st.Payments(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	var out []account
	index := map[string]int{}
	person := map[string]int{} // an individual's account, by their person key
	for _, e := range live(all) {
		key, name, club := entryPayer(e.ID), e.Entry.Gymnast+" (on their own)", false
		if !e.Individual {
			key, name, club = clubPayer(e.ClubID), e.ClubName, true
		}
		i, ok := index[key]
		if j, same := person[e.Key()]; !ok && e.Individual && same {
			// Another of their entries: the same account, under this key too.
			i, ok, index[key] = j, true, j
			out[j].aliases = append(out[j].aliases, key)
		}
		if !ok {
			i, index[key] = len(out), len(out)
			out = append(out, account{key: key, name: name, club: club})
			if e.Individual {
				person[e.Key()] = i
			}
		}
		out[i].entries = append(out[i].entries, e)
	}
	// An entry its club removed after entries closed is charged as the fees
	// say: on the club's account, which it opens if it has nothing else.
	removed := map[int][]competitions.Entry{}
	for _, e := range all {
		if !e.ClubRemoved() || !e.ClubRemovedLate || e.Individual || c.Fees.RemovedCost(e.Entry.Discipline) == 0 {
			continue
		}
		key := clubPayer(e.ClubID)
		i, ok := index[key]
		if !ok {
			i, index[key] = len(out), len(out)
			out = append(out, account{key: key, name: e.ClubName, club: true})
		}
		removed[i] = append(removed[i], e.Entry)
	}
	for _, pay := range payments {
		i, ok := index[pay.Payer]
		if !ok {
			continue // their entries have gone; the payment stays recorded
		}
		out[i].payments = append(out[i].payments, pay)
		out[i].paid += pay.Amount
	}
	for i := range out {
		var entries []competitions.Entry
		for _, e := range out[i].entries {
			entries = append(entries, e.Entry)
		}
		out[i].lines, out[i].due = c.Fees.Invoice(entries, out[i].club)
		lines, due := c.Fees.RemovedLines(removed[i])
		out[i].lines, out[i].due = append(out[i].lines, lines...), out[i].due+due
	}
	// Late changes accepted with a fee go on the payer's invoice.
	late, err := p.st.LateRequests(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	payerOf := map[string]string{}
	for _, e := range all {
		payerOf[e.ID] = entryPayer(e.ID)
		if !e.Individual {
			payerOf[e.ID] = clubPayer(e.ClubID)
		}
	}
	byEntry := map[string]store.Entry{}
	for _, e := range all {
		byEntry[e.ID] = e
	}
	for _, r := range late {
		if r.Status != store.LateAccepted || r.Fee == 0 {
			continue
		}
		what := competitions.LateKindName(r.Kind) + ": " + r.Entry.Gymnasts() + " · " + r.Entry.Event()
		// Accepted, so the fee stays if the club later removed the entry.
		if e := byEntry[r.EntryID]; e.ClubRemoved() && !e.Individual {
			what += " (accepted; the club removed the entry afterwards)"
			if _, ok := index[payerOf[r.EntryID]]; !ok {
				index[payerOf[r.EntryID]] = len(out)
				out = append(out, account{key: payerOf[r.EntryID], name: e.ClubName, club: true})
			}
		}
		if i, ok := index[payerOf[r.EntryID]]; ok {
			out[i].lines = append(out[i].lines, competitions.InvoiceLine{What: what, Amount: r.Fee})
			out[i].due += r.Fee
		}
	}
	return out, nil
}

// accountOf is one payer's account, if they have entries.
func (p *competitionPages) accountOf(ctx context.Context, c store.Competition, key string) (account, bool, error) {
	all, err := p.accounts(ctx, c)
	if err != nil {
		return account{}, false, err
	}
	for _, a := range all {
		if a.key == key || slices.Contains(a.aliases, key) {
			return a, true, nil
		}
	}
	return account{}, false, nil
}

// feesSummary is what a payer sees of their account, nil if the competition
// charges nothing or they've nothing entered.
func (p *competitionPages) feesSummary(ctx context.Context, c store.Competition, key, invoice string) *views.FeesSummary {
	if !c.Fees.On() {
		return nil
	}
	a, ok, err := p.accountOf(ctx, c, key)
	if err != nil || !ok {
		return nil
	}
	return &views.FeesSummary{Due: c.Fees.Money(a.due), Paid: c.Fees.Money(a.paid), Balance: c.Fees.Money(a.due - a.paid),
		Settled: a.paid >= a.due, Over: over(c.Fees, a), Invoice: invoice}
}

// fees is the organiser's page: the fees, and each payer's account.
func (p *competitionPages) fees(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	p.renderFees(w, r, c, nil)
}

// renderFees shows the Fees page, asking before a change (ask).
func (p *competitionPages) renderFees(w http.ResponseWriter, r *http.Request, c store.Competition, ask *views.Ask) {
	accounts, err := p.accounts(r.Context(), c)
	if err != nil {
		failed(w, r, err)
		return
	}
	base := adminPath(r.PathValue("token"))
	f := c.Fees
	page := views.FeesPage{Base: base, Competition: summary(c, p.now()), Menu: p.menuFor(r, c, menuFees), Notice: r.URL.Query().Get("notice"), Ask: ask, On: f.On(),
		GBP: f.Currency == competitions.CurrencyGBP, PerClub: amountField(f.PerClub), Instructions: f.Instructions,
		ChargeRemoved: f.ChargeRemoved, RemovedFee: amountField(f.RemovedFee)}
	var charged []string // what's charged, for the line saying so
	for _, d := range c.Disciplines() {
		page.PerEntry = append(page.PerEntry, views.FeeField{Key: d, Name: competitions.DisciplineName(d), Amount: amountField(f.PerEntry[d])})
		if f.PerEntry[d] > 0 {
			each := "an entry"
			if d == competitions.Synchro {
				each = "a pair"
			}
			charged = append(charged, fmt.Sprintf("%s %s %s", competitions.DisciplineName(d), f.Money(f.PerEntry[d]), each))
		}
	}
	if f.PerClub > 0 {
		charged = append(charged, "club fee "+f.Money(f.PerClub))
	}
	if f.ChargeRemoved {
		charged = append(charged, "entries removed after the close still charged")
	}
	if f.RemovedFee > 0 {
		charged = append(charged, f.Money(f.RemovedFee)+" for removing an entry after the close")
	}
	page.Now = "nothing charged yet"
	if len(charged) > 0 {
		page.Now = strings.Join(charged, ", ")
	}
	due, paid, owed := 0, 0, 0
	for _, a := range accounts {
		v := views.AccountView{Payer: a.key, Name: a.name, Entries: len(a.entries), Due: f.Money(a.due), Paid: f.Money(a.paid),
			Balance: f.Money(a.due - a.paid), Settled: a.paid >= a.due, Over: over(f, a), Invoice: base + "/fees/invoice?payer=" + url.QueryEscape(a.key),
			Anchor: payerAnchor(a.key)}
		// A payment refused comes back to its row, open, as it was typed.
		if q := r.URL.Query(); q.Get("payer") == a.key {
			v.Open, v.Amount, v.Note, v.Refund = true, q.Get("amount"), q.Get("note"), q.Get("refund") == "1"
		}
		for _, pay := range a.payments {
			amount := f.Money(pay.Amount)
			if pay.Amount < 0 {
				amount = f.Money(-pay.Amount) + " refunded"
			}
			v.Payments = append(v.Payments, views.PaymentView{ID: pay.ID, Amount: amount, Note: pay.Note, Who: pay.Who,
				At: pay.At.In(local).Format("2 Jan")})
		}
		page.Accounts = append(page.Accounts, v)
		due, paid = due+a.due, paid+a.paid
		owed += max(a.due-a.paid, 0) // what's to come: one payer's credit isn't another's payment
	}
	page.Due, page.Paid, page.Balance = f.Money(due), f.Money(paid), f.Money(owed)
	render(w, r, views.FeesAdmin(page))
}

// over is how much more than due a payer has paid, "" for none.
func over(f competitions.Fees, a account) string {
	if a.paid <= a.due {
		return ""
	}
	return f.Money(a.paid - a.due)
}

// amountField is an amount for a form: "" for nothing.
func amountField(cents int) string {
	if cents == 0 {
		return ""
	}
	return strings.ReplaceAll(strings.TrimPrefix(competitions.Fees{}.Money(cents), "€"), ",", "")
}

// setFees saves the fees: currency (GBP or not), fee-<discipline>, club,
// charge_removed (1 to still charge an entry its club removes after
// entries close), removed_fee, instructions.
func (p *competitionPages) setFees(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	f := competitions.Fees{PerEntry: map[string]int{}, Instructions: limitNote(strings.TrimSpace(r.FormValue("instructions")))}
	if r.FormValue("currency") == competitions.CurrencyGBP {
		f.Currency = competitions.CurrencyGBP
	}
	var problems []string
	for _, d := range c.Disciplines() {
		cents, err := competitions.ParseMoney(r.FormValue("fee-" + d))
		if err != nil {
			problems = append(problems, competitions.DisciplineName(d)+": "+err.Error()+".")
		}
		if cents > 0 {
			f.PerEntry[d] = cents
		}
	}
	cents, err := competitions.ParseMoney(r.FormValue("club"))
	if err != nil {
		problems = append(problems, "Club fee: "+err.Error()+".")
	}
	f.PerClub = cents
	f.ChargeRemoved = r.FormValue("charge_removed") == "1"
	cents, err = competitions.ParseMoney(r.FormValue("removed_fee"))
	if err != nil {
		problems = append(problems, "Fee for removing an entry: "+err.Error()+".")
	}
	f.RemovedFee = cents
	back := adminPath(r.PathValue("token")) + "/fees"
	if len(problems) > 0 {
		noteRefused(w)
		seeOther(w, r, back, strings.Join(problems, " ")+" Nothing was changed.")
		return
	}
	if err := p.st.SetFees(r.Context(), c.ID, f); err != nil {
		failed(w, r, err)
		return
	}
	seeOther(w, r, back, "Fees saved.")
}

// addPayment records a payment (payer, amount, note).
func (p *competitionPages) addPayment(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	payer := r.FormValue("payer")
	back := adminPath(r.PathValue("token")) + "/fees"
	a, ok, err := p.accountOf(r.Context(), c, payer)
	if err != nil || !ok {
		failed(w, r, errors.Join(err, store.ErrNotFound))
		return
	}
	cents, err := competitions.ParsePayment(r.FormValue("amount"))
	if err != nil || cents == 0 {
		// Back at their row, the form open with what was typed.
		again := url.Values{"payer": {payer}, "amount": {r.FormValue("amount")}, "note": {r.FormValue("note")}}
		if r.FormValue("refund") == "1" {
			again.Set("refund", "1")
		}
		noteRefused(w)
		seeOther(w, r, back+"?"+again.Encode()+"#"+payerAnchor(payer), "Say how much was paid, like 12 or 12.50. Nothing was changed.")
		return
	}
	// A refund is money back to them: it takes off what they've paid.
	notice := c.Fees.Money(cents) + " recorded from " + a.name + "."
	if r.FormValue("refund") == "1" {
		cents, notice = -cents, c.Fees.Money(cents)+" refunded to "+a.name+"."
	}
	if err := p.st.AddPayment(r.Context(), c.ID, payer, cents, limitNote(strings.TrimSpace(r.FormValue("note"))), linkOf(r).Name); err != nil {
		failed(w, r, err)
		return
	}
	seeOther(w, r, back+"#"+payerAnchor(payer), notice)
}

// payerAnchor is a payer's row on the Fees page.
func payerAnchor(payer string) string { return "payer-" + idPart(payer) }

// removePayment takes back a payment recorded by mistake.
func (p *competitionPages) removePayment(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	accounts, err := p.accounts(r.Context(), c)
	if err != nil {
		failed(w, r, err)
		return
	}
	back := adminPath(r.PathValue("token")) + "/fees"
	for _, a := range accounts {
		for _, pay := range a.payments {
			if pay.ID != r.PathValue("id") {
				continue
			}
			// Asked first: a payment removed is typed again to put it back.
			if !asked(r) {
				what := c.Fees.Money(pay.Amount) + " from " + a.name
				if pay.Amount < 0 {
					what = c.Fees.Money(-pay.Amount) + " refunded to " + a.name
				}
				recorded := "Recorded " + pay.At.In(local).Format("2 January")
				if pay.Who != "" {
					recorded += " by " + pay.Who
				}
				noteAsked(w)
				p.renderFees(w, r, c, inPlace(r, views.Ask{
					Remove: true, // takes something away: red
					Title:  "Remove the payment of " + what + "?",
					Text:   recorded + ". It comes off what they've paid; to put it back, record it again.",
					Button: "Remove the payment", Back: back + "#" + payerAnchor(a.key),
				}))
				return
			}
			switch err := p.st.RemovePayment(r.Context(), c.ID, pay.ID); {
			case errors.Is(err, store.ErrNotFound):
				// Removed in the meantime, by someone else.
				noteRefused(w)
			case err != nil:
				failed(w, r, err)
				return
			}
			seeOther(w, r, back+"#"+payerAnchor(a.key), "Payment removed.")
			return
		}
	}
	noteRefused(w)
	seeOther(w, r, back, "That payment was removed already.")
}

// adminInvoice is a payer's invoice, for the organiser.
func (p *competitionPages) adminInvoice(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	p.invoice(w, r, c, r.URL.Query().Get("payer"), adminPath(r.PathValue("token"))+"/fees", "Fees")
}

// clubInvoice is the club's invoice, for its comp sec.
func (p *competitionPages) clubInvoice(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	c, ok := p.enteredCompetition(w, r, club.ID)
	if !ok {
		return
	}
	p.invoice(w, r, c, clubPayer(club.ID), clubCompetitionPath(r.PathValue("token"), c.ID)+"/fees", "Fees")
}

// individualInvoice is an individual's invoice for their entry.
func (p *competitionPages) individualInvoice(w http.ResponseWriter, r *http.Request) {
	e, c, ok := p.own(w, r)
	if !ok {
		return
	}
	p.invoice(w, r, c, entryPayer(e.ID), "/competitions/entry/"+r.PathValue("token"), c.Name)
}

// invoice shows a payer's invoice, to print, with the way back to back
// (backTo names it).
func (p *competitionPages) invoice(w http.ResponseWriter, r *http.Request, c store.Competition, key, back, backTo string) {
	page, ok, err := p.invoicePage(r.Context(), c, key, back)
	if err != nil {
		failed(w, r, err)
		return
	}
	if !ok {
		message(w, r, http.StatusNotFound, "No invoice", "There's nothing to pay for this competition yet.")
		return
	}
	page.BackTo = backTo
	render(w, r, views.Invoice(*page))
}

// invoicePage is a payer's invoice for a competition (key: the club's or
// the individual's), with back where its page's Back goes; not ok while
// there's nothing to pay for.
func (p *competitionPages) invoicePage(ctx context.Context, c store.Competition, key, back string) (*views.InvoicePage, bool, error) {
	a, ok, err := p.accountOf(ctx, c, key)
	if err != nil || !ok || !c.Fees.On() {
		return nil, false, err
	}
	f := c.Fees
	page := views.InvoicePage{Competition: summary(c, p.now()), Back: back, To: a.name, Instructions: f.Instructions,
		Total: f.Money(a.due), Paid: f.Money(a.paid), Balance: f.Money(a.due - a.paid), Settled: a.paid >= a.due, Over: over(f, a), Date: p.now().In(local).Format("2 January 2006")}
	for _, l := range a.lines {
		page.Lines = append(page.Lines, views.InvoiceLineView{What: l.What, Amount: f.Money(l.Amount)})
	}
	for _, pay := range a.payments {
		pv := views.PaymentView{Amount: f.Money(pay.Amount), Note: pay.Note, At: pay.At.In(local).Format("2 January")}
		if pay.Amount < 0 { // a refund: said as one, not "Paid −−€400"
			pv.Amount, pv.Refund = f.Money(-pay.Amount), true
		}
		page.Payments = append(page.Payments, pv)
	}
	return &page, true, nil
}
