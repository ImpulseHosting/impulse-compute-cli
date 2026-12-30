package app

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

func (a *app) slotsCmd(args []string) error {
	return a.sub("slots", args, map[string]func([]string) error{
		"list": func(args []string) error {
			fs := a.flags("slots list")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("slots list takes a service name or ID")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			res, err := c.GetServiceSlots(a.ctx, pos[0])
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(res)
			}
			var rows [][]string
			for _, key := range []string{"production", "staging"} {
				st, ok := res.Slots[key]
				if !ok {
					continue
				}
				depID, depState := "none", "empty"
				if st.Deployment != nil {
					depID, depState = st.Deployment.ID, st.Deployment.State
				}
				prot := "public"
				if st.ProtectedByImpulseID {
					prot = "impulse-id"
				}
				rows = append(rows, []string{st.Name, depID, depState, fmt.Sprintf("%d/%d", st.RunningInstances, st.TotalInstances), prot, str(st.URL)})
			}
			a.table([]string{"SLOT", "DEPLOYMENT", "STATE", "INSTANCES", "ACCESS", "URL"}, rows)
			if prod, ok := res.Slots["production"]; ok && prod.Canary != nil {
				w := 0
				if prod.Canary.CanaryWeight != nil {
					w = int(*prod.Canary.CanaryWeight)
				}
				fmt.Fprintf(a.out(), "Active canary: %s (%d%% traffic)\n", prod.Canary.ID, w)
			}
			return nil
		},
		"promote": func(args []string) error {
			fs := a.flags("slots promote")
			strategy := fs.String("strategy", "", "all_at_once or canary")
			canaryWeight := fs.Int("canary-weight", 0, "manual canary traffic split percentage (1..99)")
			swap := fs.Bool("swap", false, "swap previous production build into staging for instant rollback")
			message := fs.String("message", "", "note recorded on the promoted deployment")
			noWait := fs.Bool("no-wait", false, "return once accepted")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("slots promote takes a service name or ID")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			req := compute.PromoteSlotRequest{Strategy: *strategy, Swap: *swap}
			if *canaryWeight > 0 {
				req.CanaryWeight = canaryWeight
			}
			if *message != "" {
				req.Message = message
			}
			op, err := c.PromoteStagingSlot(a.ctx, pos[0], req)
			if err != nil {
				return err
			}
			return a.finishOperation(c, op, *noWait, 10*time.Minute, "Promoted staging to production for "+pos[0]+".")
		},
		"protect": func(args []string) error {
			fs := a.flags("slots protect")
			staging := fs.String("staging", "", "true or false to protect staging URL with ImpulseID")
			previews := fs.String("previews", "", "true or false to protect PR preview URLs with ImpulseID")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("slots protect takes a service name or ID")
			}
			var upd compute.SlotSettingsUpdate
			if *staging != "" {
				b, err := strconv.ParseBool(*staging)
				if err != nil {
					return usagef("--staging must be true or false")
				}
				upd.ProtectedByImpulseID = &b
			}
			if *previews != "" {
				b, err := strconv.ParseBool(*previews)
				if err != nil {
					return usagef("--previews must be true or false")
				}
				upd.PreviewProtected = &b
			}
			if upd.ProtectedByImpulseID == nil && upd.PreviewProtected == nil {
				return usagef("pass --staging=true|false and/or --previews=true|false")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			res, err := c.UpdateStagingSlot(a.ctx, pos[0], upd)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(res)
			}
			stg := res.Slots["staging"]
			fmt.Fprintf(a.out(), "Updated ImpulseID protection for %s: staging=%v, previews=%v\n", res.Name, stg.ProtectedByImpulseID, res.PreviewProtected)
			return nil
		},
		"clear": func(args []string) error {
			fs := a.flags("slots clear")
			noWait := fs.Bool("no-wait", false, "return once accepted")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("slots clear takes a service name or ID")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			op, err := c.ClearStagingSlot(a.ctx, pos[0])
			if err != nil {
				return err
			}
			return a.finishOperation(c, op, *noWait, 5*time.Minute, "Cleared staging slot for "+pos[0]+".")
		},
		"canary": func(args []string) error {
			fs := a.flags("slots canary")
			weight := fs.Int("weight", -1, "traffic split percentage 0..100 (0 aborts, 1..99 splits, 100 promotes)")
			depID := fs.String("deployment", "", "deployment ID to split traffic to (defaults to active canary or staging)")
			noWait := fs.Bool("no-wait", false, "return once accepted")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("slots canary takes a service name or ID")
			}
			if *weight < 0 || *weight > 100 {
				return usagef("--weight must be between 0 and 100")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			op, err := c.SetServiceCanary(a.ctx, pos[0], compute.CanarySplitRequest{DeploymentID: *depID, Weight: *weight})
			if err != nil {
				return err
			}
			return a.finishOperation(c, op, *noWait, 10*time.Minute, fmt.Sprintf("Set canary weight for %s to %d%%.", pos[0], *weight))
		},
	})
}

func (a *app) metricsCmd(args []string) error {
	fs := a.flags("metrics")
	rng := fs.String("range", "24h", "time window: 30m, 1h, 6h, 24h, 7d, 30d")
	slot := fs.String("slot", "all", "slot filter: all, production, or staging")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usagef("metrics takes a service name or ID")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	res, err := c.GetServiceMetrics(a.ctx, pos[0], *rng, *slot)
	if err != nil {
		return err
	}
	if a.json {
		return a.printJSON(res)
	}
	s := res.Summary
	fmt.Fprintf(a.out(), "Service %s (%s, slot=%s)\n", res.ServiceID, res.Range, res.Slot)
	fmt.Fprintf(a.out(), "Invocations: %d | Errors: %d (%.2f%%) | Cold starts: %d\n", s.Invocations, s.Errors, s.ErrorRate*100, s.ColdStarts)
	fmt.Fprintf(a.out(), "Latency (ms): p50=%.1f  p95=%.1f  p99=%.1f  avg=%.1f  max=%.1f\n", s.P50Ms, s.P95Ms, s.P99Ms, s.AvgMs, s.MaxMs)
	fmt.Fprintf(a.out(), "Status codes: 2xx=%d  3xx=%d  4xx=%d  5xx=%d\n", s.Status2xx, s.Status3xx, s.Status4xx, s.Status5xx)
	return nil
}

func (a *app) issuesCmd(args []string) error {
	return a.sub("issues", args, map[string]func([]string) error{
		"list": func(args []string) error {
			fs := a.flags("issues list")
			state := fs.String("state", "active", "active, resolved, ignored, or all")
			limit := fs.Int("limit", 50, "maximum issues to list")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("issues list takes a service name or ID")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			res, err := c.ListServiceIssues(a.ctx, pos[0], *state, *limit)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(res)
			}
			var rows [][]string
			for _, it := range res.Items {
				rows = append(rows, []string{it.ID, it.Slot, it.State, it.Kind, strconv.FormatInt(it.Occurrences, 10), it.LastSeenAt, it.Title})
			}
			a.table([]string{"ID", "SLOT", "STATE", "KIND", "COUNT", "LAST SEEN", "TITLE"}, rows)
			return nil
		},
		"resolve": func(args []string) error { return a.setIssueState("resolve", "resolved", args) },
		"reopen":  func(args []string) error { return a.setIssueState("reopen", "active", args) },
		"ignore":  func(args []string) error { return a.setIssueState("ignore", "ignored", args) },
	})
}

func (a *app) setIssueState(cmd, state string, args []string) error {
	fs := a.flags("issues " + cmd)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 2 {
		return usagef("issues %s takes <service> <issue_id>", cmd)
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	it, err := c.UpdateServiceIssue(a.ctx, pos[0], pos[1], state)
	if err != nil {
		return err
	}
	if a.json {
		return a.printJSON(it)
	}
	fmt.Fprintf(a.out(), "Issue %s marked %s.\n", it.ID, it.State)
	return nil
}

func (a *app) schedulesCmd(args []string) error {
	return a.sub("schedules", args, map[string]func([]string) error{
		"list": func(args []string) error {
			fs := a.flags("schedules list")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("schedules list takes a function service name or ID")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			res, err := c.ListServiceSchedules(a.ctx, pos[0])
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(res)
			}
			var rows [][]string
			for _, sc := range res.Items {
				rows = append(rows, []string{sc.ID, sc.Function, sc.Cron, strconv.FormatBool(sc.Enabled), sc.NextRunAt})
			}
			a.table([]string{"ID", "FUNCTION", "CRON", "ENABLED", "NEXT RUN"}, rows)
			return nil
		},
		"trigger": func(args []string) error {
			fs := a.flags("schedules trigger")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 2 {
				return usagef("schedules trigger takes <service> <schedule_id>")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			run, err := c.TriggerServiceSchedule(a.ctx, pos[0], pos[1])
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(run)
			}
			fmt.Fprintf(a.out(), "Triggered schedule %s on %s -> run %s (%s)\n", run.Schedule, run.Function, run.ID, run.State)
			return nil
		},
	})
}
