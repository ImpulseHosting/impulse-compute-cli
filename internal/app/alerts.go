package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

// alertPoll is how often alerts events --follow reads the feed.
var alertPoll = 5 * time.Second

// alerts lists the environment's alerts and reads their feed; its webhooks
// receive them, each verified by a challenge its receiver echoes.
func (a *app) alerts(args []string) error {
	return a.sub("alerts", args, map[string]func([]string) error{
		"list":    a.alertsList,
		"events":  a.alertsEvents,
		"webhook": a.alertWebhooks,
	})
}

func (a *app) alertsList(args []string) error {
	fs := a.flags("alerts list")
	all := fs.Bool("all", false, "resolved alerts too")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 0 {
		return usagef("alerts list takes no arguments")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	p := &compute.ListAlertsParams{}
	if !*all {
		open := "open"
		p.State = &open
	}
	var items []compute.Alert
	feed := ""
	for {
		page, err := c.ListAlerts(a.ctx, p)
		if err != nil {
			return err
		}
		if feed == "" {
			feed = page.FeedCursor
		}
		items = append(items, page.Items...)
		if page.NextCursor == nil || *page.NextCursor == "" {
			break
		}
		p.Cursor = page.NextCursor
	}
	if a.json {
		return a.printJSON(map[string]any{"items": orEmpty(items), "feed_cursor": feed})
	}
	if len(items) == 0 {
		if *all {
			fmt.Fprintln(a.out(), "No alerts.")
		} else {
			fmt.Fprintln(a.out(), "No open alerts.")
		}
		return nil
	}
	var rows [][]string
	for _, al := range items {
		row := []string{al.Kind, al.Subject, al.Level, al.Threshold, when(al.OpenedAt)}
		if *all {
			row = append(row, al.State)
		}
		rows = append(rows, row)
	}
	header := []string{"KIND", "SUBJECT", "LEVEL", "THRESHOLD", "OPENED"}
	if *all {
		header = append(header, "STATE")
	}
	a.table(header, rows)
	a.say("\nNew events: impulse-compute alerts events --follow --after %s", feed)
	return nil
}

func (a *app) alertsEvents(args []string) error {
	fs := a.flags("alerts events")
	after := fs.String("after", "", "a cursor the feed gave (alerts list prints one; by default, the feed's head: what comes next)")
	follow := fs.Bool("follow", false, "keep reading as events arrive")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 0 {
		return usagef("alerts events takes no arguments")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	limit := int64(200)
	p := &compute.ListAlertEventsParams{Limit: &limit}
	if *after != "" {
		p.After = after
	}
	var read []compute.AlertEvent
	for {
		page, err := c.ListAlertEvents(a.ctx, p)
		if err != nil {
			return err
		}
		next := page.NextCursor
		p.After = &next
		for _, ev := range page.Items {
			switch {
			case a.json && *follow:
				a.event("alert_event", map[string]any{"alert_event": ev})
			case a.json:
				read = append(read, ev)
			default:
				fmt.Fprintf(a.out(), "%s  %-14s  %s\n", ev.At, ev.Type, ev.Summary)
			}
		}
		if int64(len(page.Items)) == limit {
			continue
		}
		if !*follow {
			break
		}
		select {
		case <-a.ctx.Done():
			return exitWith(exitInterrupted, "stopped following")
		case <-time.After(alertPoll):
		}
	}
	if a.json {
		return a.printJSON(map[string]any{"items": orEmpty(read), "next_cursor": *p.After})
	}
	if len(read) == 0 && *after == "" {
		fmt.Fprintln(a.out(), "Nothing after the feed's head: --follow waits for new events.")
	}
	a.say("Next: impulse-compute alerts events --after %s", *p.After)
	return nil
}

// when is an RFC 3339 time as a short local one ("" as -).
func when(s string) string {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return or(s, "-")
	}
	return t.Local().Format("2006-01-02 15:04")
}

func (a *app) alertWebhooks(args []string) error {
	return a.sub("alerts webhook", args, map[string]func([]string) error{
		"list": a.webhookList,
		"add":  a.webhookAdd,
		"remove": a.webhookOne("remove", "Removed the webhook %s.", func(c *compute.Client, id string) (*compute.AlertWebhook, error) {
			return nil, c.RemoveAlertWebhook(a.ctx, id)
		}),
		"set-url": a.webhookSetURL,
		"pause":   a.webhookPaused(true),
		"resume":  a.webhookPaused(false),
		"verify": a.webhookOne("verify", "Verified: %s is active.", func(c *compute.Client, id string) (*compute.AlertWebhook, error) {
			return c.VerifyAlertWebhook(a.ctx, id)
		}),
		"rotate": a.webhookRotate,
		"activate": a.webhookOne("activate", "The new secret is %s's own: the old one signs nothing more.",
			func(c *compute.Client, id string) (*compute.AlertWebhook, error) {
				return c.ActivateAlertWebhookSecret(a.ctx, id)
			}),
		"test": a.webhookTest,
	})
}

func (a *app) webhookList(args []string) error {
	fs := a.flags("alerts webhook list")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 0 {
		return usagef("alerts webhook list takes no arguments")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	list, err := c.ListAlertWebhooks(a.ctx)
	if err != nil {
		return err
	}
	if a.json {
		return a.printJSON(list)
	}
	if len(list.Items) == 0 {
		fmt.Fprintln(a.out(), "No webhooks: impulse-compute alerts webhook add URL sends the environment's alerts to one.")
		return nil
	}
	var rows [][]string
	for _, w := range list.Items {
		state := w.State
		if w.PausedReason != nil {
			state += " (" + *w.PausedReason + ")"
		}
		kinds := "all"
		if len(w.Kinds) > 0 {
			kinds = strings.Join(w.Kinds, ",")
		}
		rows = append(rows, []string{w.ID, or(str(w.URL), w.URLHost), state, kinds + " ≥ " + w.MinLevel, when(str(w.LastSuccessAt)),
			fmt.Sprint(w.DeliveriesWaiting)})
	}
	a.table([]string{"ID", "URL", "STATE", "RECEIVES", "LAST DELIVERED", "WAITING"}, rows)
	return nil
}

// printSecret prints a secret shown once, and what to do with it.
func (a *app) printSecret(w *compute.AlertWebhook, lead, then string) {
	fmt.Fprintf(a.out(), "%s\nIts signing secret, shown this once:\n\n  %s\n\n%s\n", lead, str(w.Secret), then)
}

func (a *app) webhookAdd(args []string) error {
	fs := a.flags("alerts webhook add")
	kinds := fs.String("kinds", "", "the alert kinds it receives, comma-separated (usage, tracing_paused, disk, held, refused, domain, vulnerability); all when absent")
	level := fs.String("min-level", "", "the lowest level it receives: warning (the default) or critical")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usagef("alerts webhook add takes a URL: https, on port 443, at a public host name")
	}
	body := compute.AlertWebhookCreate{URL: pos[0]}
	if *kinds != "" {
		body.Kinds = strings.Split(*kinds, ",")
	}
	if *level != "" {
		body.MinLevel = level
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	w, err := c.AddAlertWebhook(a.ctx, body)
	if err != nil {
		return err
	}
	if a.json {
		return a.printJSON(w)
	}
	a.printSecret(w, fmt.Sprintf("Added the webhook %s for %s, waiting for its verification.", w.ID, w.URLHost),
		"Give it to your receiver, which checks each delivery's signature with it. Then verify the webhook (its receiver\n"+
			"echoes a challenge):\n\n  impulse-compute alerts webhook verify "+w.ID)
	return nil
}

// webhookOne is a webhook subcommand taking its ID alone.
func (a *app) webhookOne(name, done string, do func(*compute.Client, string) (*compute.AlertWebhook, error)) func([]string) error {
	return func(args []string) error {
		fs := a.flags("alerts webhook " + name)
		pos, err := parse(fs, args)
		if err != nil {
			return err
		}
		if len(pos) != 1 {
			return usagef("alerts webhook %s takes a webhook's ID", name)
		}
		c, _, err := a.client()
		if err != nil {
			return err
		}
		w, err := do(c, pos[0])
		if err != nil {
			return err
		}
		switch {
		case a.json && w != nil:
			return a.printJSON(w)
		case a.json:
			return a.printJSON(map[string]any{"removed": pos[0]})
		case w != nil && name == "verify" && w.State == "paused":
			fmt.Fprintf(a.out(), "Verified: %s stays paused, as its owner paused it (alerts webhook resume %s sends what waits).\n", pos[0], pos[0])
			return nil
		}
		fmt.Fprintf(a.out(), done+"\n", pos[0])
		return nil
	}
}

func (a *app) webhookSetURL(args []string) error {
	fs := a.flags("alerts webhook set-url")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 2 {
		return usagef("alerts webhook set-url takes a webhook's ID and its new URL")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	w, err := c.UpdateAlertWebhook(a.ctx, pos[0], nil, compute.AlertWebhookUpdate{URL: &pos[1]})
	if err != nil {
		return err
	}
	if a.json {
		return a.printJSON(w)
	}
	switch {
	case w.URLChangingTo != nil:
		fmt.Fprintf(a.out(), "%s keeps its URL until the new one echoes its challenge:\n\n  impulse-compute alerts webhook verify %s\n", w.ID, w.ID)
	case w.VerifiedAt != nil:
		fmt.Fprintf(a.out(), "%s keeps the URL it has: no change waits.\n", w.ID)
	default:
		fmt.Fprintf(a.out(), "%s's URL is set: verify it.\n\n  impulse-compute alerts webhook verify %s\n", w.ID, w.ID)
	}
	return nil
}

func (a *app) webhookPaused(paused bool) func([]string) error {
	name, done := "resume", "%s resumed: what waits for it is sent, from its oldest delivery still within the day."
	if paused {
		name, done = "pause", "%s paused: its deliveries wait, a day at most."
	}
	return a.webhookOne(name, done, func(c *compute.Client, id string) (*compute.AlertWebhook, error) {
		return c.UpdateAlertWebhook(a.ctx, id, nil, compute.AlertWebhookUpdate{Paused: &paused})
	})
}

func (a *app) webhookRotate(args []string) error {
	fs := a.flags("alerts webhook rotate")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usagef("alerts webhook rotate takes a webhook's ID")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	w, err := c.RotateAlertWebhook(a.ctx, pos[0])
	if err != nil {
		return err
	}
	if a.json {
		return a.printJSON(w)
	}
	a.printSecret(w, "A new secret is staged for "+w.ID+": both sign each delivery until you activate it.",
		"Give it to your receiver, then activate it:\n\n  impulse-compute alerts webhook activate "+w.ID)
	return nil
}

func (a *app) webhookTest(args []string) error {
	fs := a.flags("alerts webhook test")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usagef("alerts webhook test takes a webhook's ID")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	r, err := c.TestAlertWebhook(a.ctx, pos[0])
	if err != nil {
		return err
	}
	if a.json {
		if err := a.printJSON(r); err != nil || r.Outcome == "delivered" {
			return err
		}
		return exitWith(exitError, "the test was not delivered (%s)", r.Outcome)
	}
	if r.Outcome == "delivered" {
		fmt.Fprintf(a.out(), "Delivered (%s).\n", str(r.Detail))
		return nil
	}
	return fmt.Errorf("the test was not delivered (%s): %s", r.Outcome, str(r.Detail))
}
