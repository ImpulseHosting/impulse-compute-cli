package app

import (
	"context"
	"fmt"
	"time"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

// domainPoll is how often --wait reads a domain: its records are checked by
// the platform, every minute while new, so a read sees each check soon.
var domainPoll = 5 * time.Second

func (a *app) domains(args []string) error {
	return a.sub("domains", args, map[string]func([]string) error{
		"list": func(args []string) error {
			fs := a.flags("domains list")
			service := fs.String("service", "", "only the domains a service serves")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			var all []compute.Domain
			var cursor *string
			for {
				p := &compute.ListDomainsParams{Cursor: cursor}
				if *service != "" {
					p.Service = service
				}
				page, err := c.ListDomains(a.ctx, p)
				if err != nil {
					return err
				}
				all = append(all, page.Items...)
				if page.NextCursor == nil || *page.NextCursor == "" {
					break
				}
				cursor = page.NextCursor
			}
			if a.json {
				return a.printJSON(map[string]any{"items": orEmpty(all)})
			}
			var rows [][]string
			for _, d := range all {
				rows = append(rows, []string{d.Hostname, domainServiceName(d, "-"), d.State, domainReasonCode(d)})
			}
			a.table([]string{"HOSTNAME", "SERVICE", "STATE", "REASON"}, rows)
			return nil
		},
		"add": func(args []string) error {
			fs := a.flags("domains add")
			service := fs.String("service", "", "the service it serves (none if absent: name one later with domains move)")
			wait := fs.Bool("wait", false, "wait until it is active, saying what it waits for")
			timeout := fs.Duration("timeout", time.Hour, "how long to wait")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("domains add takes a hostname")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			body := compute.DomainCreate{Hostname: pos[0]}
			if *service != "" {
				body.Service = service
			}
			d, err := c.AddDomain(a.ctx, body)
			if err != nil {
				return err
			}
			switch {
			case a.json && *wait:
				a.event("added", map[string]any{"domain": d})
			case a.json:
				return a.printJSON(d)
			default:
				fmt.Fprintf(a.out(), "Added %s (%s). Add these records at its DNS, and keep both:\n\n", d.Hostname, d.ID)
				a.domainRecords(*d)
				fmt.Fprintln(a.out())
				if !*wait {
					fmt.Fprintf(a.out(), "It's checked every minute at first. Follow it with impulse-compute domains get %s\n", d.Hostname)
				}
			}
			if *wait {
				return a.waitDomain(c, d, *timeout)
			}
			return nil
		},
		"get": func(args []string) error {
			fs := a.flags("domains get")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("domains get takes a domain")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			d, err := c.GetDomain(a.ctx, pos[0])
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(d)
			}
			a.domainDetail(*d)
			return nil
		},
		"check": func(args []string) error {
			fs := a.flags("domains check")
			wait := fs.Bool("wait", false, "then wait until it is active, saying what it waits for")
			timeout := fs.Duration("timeout", time.Hour, "how long to wait")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("domains check takes a domain")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			d, err := c.CheckDomain(a.ctx, pos[0])
			if err != nil {
				return err
			}
			switch {
			case a.json && *wait:
				a.event("checked", map[string]any{"domain": d})
				return a.waitDomain(c, d, *timeout)
			case a.json:
				return a.printJSON(d)
			case *wait:
				return a.waitDomain(c, d, *timeout)
			}
			a.domainDetail(*d)
			return nil
		},
		"move": func(args []string) error {
			fs := a.flags("domains move")
			service := fs.String("service", "", "the service it serves from now on")
			none := fs.Bool("none", false, "no service: it serves nothing until one is named")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			switch {
			case len(pos) != 1:
				return usagef("domains move takes a domain")
			case (*service == "") == !*none:
				return usagef("domains move takes --service SERVICE or --none")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			var to *string
			if *service != "" {
				to = service
			}
			d, err := c.UpdateDomain(a.ctx, pos[0], nil, compute.DomainUpdate{Service: to})
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(d)
			}
			if d.Service == nil {
				fmt.Fprintf(a.out(), "%s serves no service now.\n", d.Hostname)
			} else {
				fmt.Fprintf(a.out(), "%s serves %s now.\n", d.Hostname, d.Service.Name)
			}
			return nil
		},
		"remove": func(args []string) error {
			fs := a.flags("domains remove")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("domains remove takes a domain")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			if err := c.RemoveDomain(a.ctx, pos[0]); err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{"removed": pos[0]})
			}
			fmt.Fprintf(a.out(), "Removed %s. Its records can go now; adding it again later needs the same two.\n", pos[0])
			return nil
		},
	})
}

// domainServiceName is the service a domain serves, or none.
func domainServiceName(d compute.Domain, none string) string {
	if d.Service == nil {
		return none
	}
	return d.Service.Name
}

func domainReasonCode(d compute.Domain) string {
	if d.Reason == nil {
		return "-"
	}
	return d.Reason.Code
}

// domainRecords prints a domain's records exactly as the API gives them.
func (a *app) domainRecords(d compute.Domain) {
	var rows [][]string
	for _, r := range d.Records {
		rows = append(rows, []string{"  " + r.Type, r.Name, r.Value})
	}
	a.table([]string{"  TYPE", "NAME", "VALUE"}, rows)
}

// domainDetail prints a domain: its state and why, its records as last
// seen, and its certificate.
func (a *app) domainDetail(d compute.Domain) {
	w := a.out()
	fmt.Fprintf(w, "%s (%s): %s\n", d.Hostname, d.ID, d.State)
	if d.Reason != nil {
		fmt.Fprintf(w, "%s\n", d.Reason.Message)
	}
	fmt.Fprintf(w, "service: %s\n", domainServiceName(d, "none"))
	if d.Proxied {
		fmt.Fprintln(w, "proxied: yes (Cloudflare)")
	}
	if d.CheckedAt != nil {
		fmt.Fprintf(w, "checked: %s\n", *d.CheckedAt)
	}
	fmt.Fprintln(w, "\nrecords:")
	var rows [][]string
	for _, r := range d.Records {
		rows = append(rows, []string{"  " + r.Type, r.Name, r.Value, r.Seen})
	}
	a.table([]string{"  TYPE", "NAME", "VALUE", "SEEN"}, rows)
	if c := d.Certificate; c != nil {
		fmt.Fprintf(w, "\ncertificate: from %s, ends %s, renews after %s\n", c.Issuer, c.ExpiresAt, c.RenewsAfter)
	}
	if r := d.Renewal; r != nil && r.State != "ok" {
		why := ""
		if r.Reason != nil {
			why = " " + r.Reason.Message
		}
		fmt.Fprintf(w, "renewal: %s.%s It serves until %s.\n", r.State, why, r.ServesUntil)
	}
}

// waitDomain reads domain d until it is active, saying each time what it
// waits for changes; a domain that fails ends the wait.
func (a *app) waitDomain(c *compute.Client, d *compute.Domain, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(a.ctx, timeout)
	defer cancel()
	last := ""
	for {
		said := d.State
		switch {
		case d.Reason != nil:
			said += ": " + d.Reason.Message
		case d.State == "issuing":
			said += ": verified; its certificate is on its way"
		}
		switch d.State {
		case "active":
			if a.json {
				a.event("done", map[string]any{"domain": d})
			} else {
				fmt.Fprintf(a.out(), "%s is active.\n", d.Hostname)
			}
			return nil
		case "failed":
			if a.json {
				a.event("done", map[string]any{"domain": d, "failed": true})
			}
			why := ""
			if d.Reason != nil {
				why = " " + d.Reason.Message
			}
			return exitWith(exitFailed, "%s failed.%s Once that's fixed: impulse-compute domains check %s --wait", d.Hostname, why, d.Hostname)
		}
		if said != last {
			last = said
			if a.json {
				a.event("waiting", map[string]any{"hostname": d.Hostname, "state": d.State, "reason": d.Reason})
			} else {
				a.say("Waiting: %s", said)
			}
		}
		select {
		case <-ctx.Done():
			code := exitTimedOut
			if a.ctx.Err() != nil {
				code = exitInterrupted
			}
			return exitWith(code, "stopped waiting; its checks go on: impulse-compute domains get %s", d.Hostname)
		case <-time.After(domainPoll):
		}
		got, err := c.GetDomain(ctx, d.ID)
		if err != nil {
			if ctx.Err() != nil {
				continue // the select above says how the wait ended
			}
			return err
		}
		d = got
	}
}
