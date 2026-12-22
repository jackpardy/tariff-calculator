package web

import (
	"context"
	"fmt"
	"log"
	"slices"
	"strings"

	"tariffCalculator/store"
)

// Messages from the organisers' desk (roadmap 2026-10-09): told at once,
// without the wait changes have, to whoever has asked to hear and covers
// someone the message is for. Everyone else sees it on their own page.

// tellDesk tells a message to every address whose subscription covers
// someone it was sent to, once per address, on any topic: it's urgent. It
// keeps them to send, as the message's round, whose counts the desk shows,
// and returns how many are to be pushed and emailed, or an error if who to
// tell couldn't be worked out or kept.
func (n *notifier) tellDesk(ctx context.Context, c store.Competition, m store.DeskMessage) (pushes, emails int, err error) {
	if n == nil {
		return 0, 0, nil
	}
	subs, err := n.st.CompetitionSubscriptions(ctx, c.ID)
	if err != nil {
		log.Printf("Desk: %s: %v", c.ID, err)
		return 0, 0, err
	}
	if len(subs) == 0 {
		return 0, 0, nil
	}
	entries, err := n.st.Entries(ctx, c.ID)
	if err != nil {
		log.Printf("Desk: %s: %v", c.ID, err)
		return 0, 0, err
	}
	// Who it reaches: its people, every member of its clubs, and the comp sec
	// and coaches of its clubs and staff clubs.
	members := map[string][]store.Member{}
	reached := map[string]bool{}
	for _, k := range m.People {
		reached[k] = true
	}
	for _, club := range m.Clubs {
		for _, mem := range n.members(ctx, club, members) {
			reached[store.MemberKey(mem.ID)] = true
		}
	}
	for _, e := range entries {
		if e.ClubID != "" {
			n.members(ctx, e.ClubID, members)
		}
	}
	// A club's coaches hear what is sent to the club, even with no members,
	// and what is sent to its staff.
	clubCoach := map[string]bool{}
	for _, club := range slices.Concat(m.Clubs, m.Staff) {
		coaches, err := n.st.Coaches(ctx, club)
		if err != nil {
			log.Printf("Desk: coaches of %s: %v", club, err)
		}
		for _, co := range coaches {
			clubCoach[co.ID] = true
		}
	}

	covers := func(sub store.Subscription) bool {
		switch sub.Kind {
		case store.NotifyMember:
			return reached[store.MemberKey(sub.OwnerID)]
		case store.NotifyIndividual:
			return slices.ContainsFunc(n.individualKeys(ctx, sub), func(k string) bool { return reached[k] })
		case store.NotifyClub:
			return slices.Contains(m.Clubs, sub.OwnerID) || slices.Contains(m.Staff, sub.OwnerID) || slices.ContainsFunc(n.members(ctx, sub.OwnerID, members), func(mem store.Member) bool { return reached[store.MemberKey(mem.ID)] })
		case store.NotifyCoach:
			if clubCoach[sub.OwnerID] {
				return true
			}
			for _, clubMembers := range members {
				if slices.ContainsFunc(clubMembers, func(mem store.Member) bool { return mem.CoachID == sub.OwnerID && reached[store.MemberKey(mem.ID)] }) {
					return true
				}
			}
		}
		return false
	}

	// whose are the people a comp sec or coach hears the message for, when it
	// isn't for their whole club or its staff; own says it's for the
	// subscriber or everyone they cover, and needs no names.
	whose := func(sub store.Subscription) (names []string, own bool) {
		var theirs []store.Member
		switch {
		case sub.Kind == store.NotifyClub && !slices.Contains(m.Clubs, sub.OwnerID) && !slices.Contains(m.Staff, sub.OwnerID):
			theirs = n.members(ctx, sub.OwnerID, members)
		case sub.Kind == store.NotifyCoach && !clubCoach[sub.OwnerID]:
			for _, clubMembers := range members {
				for _, mem := range clubMembers {
					if mem.CoachID == sub.OwnerID {
						theirs = append(theirs, mem)
					}
				}
			}
		default:
			return nil, true
		}
		for _, mem := range theirs {
			if reached[store.MemberKey(mem.ID)] {
				names = append(names, mem.Name)
			}
		}
		return names, false
	}
	// said is the message as one address gets it: with who it's for first,
	// where that isn't them.
	said := func(subs []store.Subscription) string {
		var names []string
		for _, sub := range subs {
			theirs, own := whose(sub)
			if own {
				return m.Full()
			}
			for _, name := range theirs {
				if !slices.Contains(names, name) {
					names = append(names, name)
				}
			}
		}
		if len(names) == 0 {
			return m.Full()
		}
		return "For " + someOf(names) + ": " + m.Full()
	}

	// One delivery per address.
	byAddress := map[string][]store.Subscription{}
	var addresses []string
	for _, sub := range subs {
		if !covers(sub) {
			continue
		}
		key := sub.Channel + " " + strings.ToLower(sub.Address)
		if _, ok := byAddress[key]; !ok {
			addresses = append(addresses, key)
		}
		byAddress[key] = append(byAddress[key], sub)
	}
	var ds []delivery
	for _, key := range addresses {
		told := byAddress[key]
		switch told[0].Channel {
		case store.ByEmail:
			if n.mail == nil {
				continue
			}
			subject, body, headers := n.deskEmail(c, m, said(told), told)
			ds = append(ds, delivery{competition: c.ID, about: "Desk: emailing about " + c.ID, who: n.who(ctx, told[0]), email: &email{told[0].Address, subject, body, headers}})
			emails++
		case store.ByPush:
			ds = append(ds, delivery{competition: c.ID, about: "Desk: pushing about " + c.ID, who: n.who(ctx, told[0]), sub: told[0], drop: told,
				push: pushMessage{Title: c.Name, Body: said(told), URL: n.savedLinks()}})
			pushes++
		}
	}
	if err := n.send.add(ctx, store.Round{ID: m.ID, CompetitionID: c.ID, Kind: store.RoundDesk}, ds); err != nil {
		log.Printf("Desk: %s: %v", c.ID, err)
		return 0, 0, err
	}
	return pushes, emails, nil
}

// deskEmail is the email telling one address a message from the desk, as
// it's said to them.
func (n *notifier) deskEmail(c store.Competition, m store.DeskMessage, said string, subs []store.Subscription) (subject, body string, headers map[string]string) {
	subject = "Message from the organisers of " + c.Name
	if m.Come {
		subject = "Please come to the organisers' desk · " + c.Name
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n%s", said, n.seeYourPage("To see it"))
	// Any one off link stops every email to the address for the competition.
	fmt.Fprintf(&b, "\nTo stop these emails:\n%s\n", n.offLink(subs[0].Token))
	return subject, b.String(), map[string]string{
		"List-Unsubscribe":      "<" + n.offLink(subs[0].Token) + ">",
		"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
	}
}

// sendingNotice says how many a message is going to, by push and email,
// e.g. "Sending to 214 people: 180 by email, 34 by push.", or that telling
// them failed.
func sendingNotice(pushes, emails int, err error) string {
	if err != nil {
		return "Telling people by push or email failed, so nobody was pushed or emailed."
	}
	switch total := pushes + emails; total {
	case 0:
		return "No one it reaches has asked to hear by push or email."
	case 1:
		return fmt.Sprintf("Sending to 1 person: %d by email, %d by push.", emails, pushes)
	default:
		return fmt.Sprintf("Sending to %d people: %d by email, %d by push.", total, emails, pushes)
	}
}
