package app

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/platform"
)

// --- postgres (alias: db) ---------------------------------------------------

func (a *app) postgresCmd(args []string) error {
	return a.sub("postgres", args, map[string]func([]string) error{
		"health": func(args []string) error {
			fs := a.flags("postgres health")
			svc := fs.String("service", "", "postgres service ID or name (auto-selected when project has one)")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("postgres", *svc, "service_health", nil)
		},
		"backups": func(args []string) error {
			fs := a.flags("postgres backups")
			svc := fs.String("service", "", "postgres service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("postgres", *svc, "list_backups", nil)
		},
		"backup": func(args []string) error {
			fs := a.flags("postgres backup")
			svc := fs.String("service", "", "postgres service ID or name")
			label := fs.String("label", "", "optional backup label")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			body := map[string]any{}
			if *label != "" {
				body["label"] = *label
			}
			return a.invokeAndPrintAction("postgres", *svc, "backup_now", body)
		},
		"branches": func(args []string) error {
			fs := a.flags("postgres branches")
			svc := fs.String("service", "", "postgres service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("postgres", *svc, "list_branches", nil)
		},
		"branch-create": func(args []string) error {
			fs := a.flags("postgres branch-create")
			svc := fs.String("service", "", "postgres service ID or name")
			from := fs.String("from", "", "parent database/branch to clone from (parent_db)")
			ttlHours := fs.Int("ttl-hours", 0, "optional branch TTL in hours")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("postgres branch-create takes a branch name")
			}
			if *ttlHours < 0 {
				return usagef("--ttl-hours must be >= 0")
			}
			body := map[string]any{"name": pos[0]}
			if *from != "" {
				body["parent_db"] = *from
			}
			if *ttlHours > 0 {
				body["ttl_hours"] = *ttlHours
			}
			return a.invokeAndPrintAction("postgres", *svc, "create_branch", body)
		},
		"branch-delete": func(args []string) error {
			fs := a.flags("postgres branch-delete")
			svc := fs.String("service", "", "postgres service ID or name")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("postgres branch-delete takes a branch name")
			}
			return a.invokeAndPrintAction("postgres", *svc, "delete_branch", map[string]any{"name": pos[0]})
		},
		"allowlist": func(args []string) error {
			fs := a.flags("postgres allowlist")
			svc := fs.String("service", "", "postgres service ID or name")
			addCIDR := fs.String("add", "", "add a CIDR or IPv4 address to the allowlist")
			removeCIDR := fs.String("remove", "", "remove a CIDR or IPv4 address from the allowlist")
			label := fs.String("label", "", "optional label when using --add")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if *addCIDR != "" && *removeCIDR != "" {
				return usagef("--add and --remove cannot be used together")
			}
			if *addCIDR != "" {
				body := map[string]any{"ip_address": *addCIDR}
				if *label != "" {
					body["ip_label"] = *label
				}
				return a.invokeAndPrintAction("postgres", *svc, "add_ip", body)
			}
			if *removeCIDR != "" {
				return a.invokeAndPrintAction("postgres", *svc, "remove_ip", map[string]any{"ip_address": *removeCIDR})
			}
			return a.invokeAndPrintAction("postgres", *svc, "list_ip_allowlist", nil)
		},
		"extensions": func(args []string) error {
			fs := a.flags("postgres extensions")
			svc := fs.String("service", "", "postgres service ID or name")
			enable := fs.String("enable", "", "enable a Postgres extension by name")
			disable := fs.String("disable", "", "disable a Postgres extension by name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if *enable != "" && *disable != "" {
				return usagef("--enable and --disable cannot be used together")
			}
			if *enable != "" {
				return a.invokeAndPrintAction("postgres", *svc, "enable_extension", map[string]any{"extension_name": *enable})
			}
			if *disable != "" {
				return a.invokeAndPrintAction("postgres", *svc, "disable_extension", map[string]any{"extension_name": *disable})
			}
			return a.invokeAndPrintAction("postgres", *svc, "list_extensions", nil)
		},
		"queries": func(args []string) error {
			fs := a.flags("postgres queries")
			svc := fs.String("service", "", "postgres service ID or name")
			stats := fs.Bool("stats", false, "show query statistics instead of active queries")
			cancelPID := fs.Int("cancel", 0, "cancel a running query by backend PID")
			terminatePID := fs.Int("terminate", 0, "terminate a running query backend PID")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if *cancelPID > 0 && *terminatePID > 0 {
				return usagef("--cancel and --terminate cannot be used together")
			}
			if *cancelPID > 0 {
				return a.invokeAndPrintAction("postgres", *svc, "query_cancel", map[string]any{"pid": *cancelPID})
			}
			if *terminatePID > 0 {
				return a.invokeAndPrintAction("postgres", *svc, "query_terminate", map[string]any{"pid": *terminatePID})
			}
			if *stats {
				return a.invokeAndPrintAction("postgres", *svc, "query_stats", nil)
			}
			return a.invokeAndPrintAction("postgres", *svc, "queries_running", nil)
		},
		"logs": func(args []string) error {
			fs := a.flags("postgres logs")
			svc := fs.String("service", "", "postgres service ID or name")
			lines := fs.Int("lines", 100, "maximum log lines to return")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			body := map[string]any{}
			if *lines > 0 {
				body["lines"] = *lines
			}
			return a.invokeAndPrintAction("postgres", *svc, "postgres_logs", body)
		},
		"shell": func(args []string) error {
			fs := a.flags("postgres shell")
			dsn := fs.String("url", "", "Postgres connection URL (defaults to DATABASE_URL from CloudShell/dbproxy)")
			command := fs.String("command", "", "run a single SQL command non-interactively via psql -c")
			pos, rest, err := parseArgs(fs, args)
			if err != nil {
				return err
			}
			if err := emptyFlag(fs); err != nil {
				return err
			}
			if len(pos) > 0 {
				return usagef("postgres shell takes flags before -- and extra psql arguments after --")
			}
			targetURL := or(*dsn, or(a.env.Getenv("DATABASE_URL"), a.env.Getenv("IMPULSE_DB_PROXY_URL")))
			if targetURL == "" {
				return usagef("no DATABASE_URL in environment: run inside Impulse CloudShell (bound via dbproxy) or pass --url")
			}
			psqlBin, err := exec.LookPath("psql")
			if err != nil {
				return exitWith(exitError, "psql binary not found in PATH: install postgresql-client")
			}
			psqlArgs := []string{targetURL}
			if *command != "" {
				psqlArgs = append(psqlArgs, "-c", *command)
			}
			psqlArgs = append(psqlArgs, rest...)
			return a.runInteractive(psqlBin, psqlArgs)
		},
		"action": func(args []string) error {
			return a.serviceActionSub("postgres", args)
		},
	})
}

// --- objects ----------------------------------------------------------------

func (a *app) objectsCmd(args []string) error {
	return a.sub("objects", args, map[string]func([]string) error{
		"health": func(args []string) error {
			fs := a.flags("objects health")
			svc := fs.String("service", "", "objects service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("objects", *svc, "service_health", nil)
		},
		"buckets": func(args []string) error {
			fs := a.flags("objects buckets")
			svc := fs.String("service", "", "objects service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("objects", *svc, "list_buckets", nil)
		},
		"bucket-create": func(args []string) error {
			fs := a.flags("objects bucket-create")
			svc := fs.String("service", "", "objects service ID or name")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("objects bucket-create takes a bucket name")
			}
			return a.invokeAndPrintAction("objects", *svc, "create_bucket", map[string]any{"name": pos[0]})
		},
		"bucket-delete": func(args []string) error {
			fs := a.flags("objects bucket-delete")
			svc := fs.String("service", "", "objects service ID or name")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("objects bucket-delete takes a bucket name")
			}
			return a.invokeAndPrintAction("objects", *svc, "delete_bucket", map[string]any{"bucket": pos[0]})
		},
		"ls": func(args []string) error {
			fs := a.flags("objects ls")
			svc := fs.String("service", "", "objects service ID or name")
			prefix := fs.String("prefix", "", "filter object keys by prefix")
			limit := fs.Int("limit", 0, "maximum number of objects to return")
			continuationToken := fs.String("continuation-token", "", "pagination token from a previous listing")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("objects ls takes a bucket name")
			}
			if *limit < 0 {
				return usagef("--limit must be >= 0")
			}
			body := map[string]any{"bucket": pos[0]}
			if *prefix != "" {
				body["prefix"] = *prefix
			}
			if *limit > 0 {
				body["limit"] = *limit
			}
			if *continuationToken != "" {
				body["continuation_token"] = *continuationToken
			}
			return a.invokeAndPrintAction("objects", *svc, "list_objects", body)
		},
		"presign-upload": func(args []string) error {
			fs := a.flags("objects presign-upload")
			svc := fs.String("service", "", "objects service ID or name")
			expiresIn := fs.Int("expires-in", 0, "presigned URL expiry in seconds")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 2 {
				return usagef("objects presign-upload takes BUCKET OBJECT_KEY")
			}
			if *expiresIn < 0 {
				return usagef("--expires-in must be >= 0")
			}
			body := map[string]any{"bucket": pos[0], "object_key": pos[1]}
			if *expiresIn > 0 {
				body["expires_in"] = *expiresIn
			}
			return a.invokeAndPrintAction("objects", *svc, "prepare_object_upload", body)
		},
		"presign-download": func(args []string) error {
			fs := a.flags("objects presign-download")
			svc := fs.String("service", "", "objects service ID or name")
			expiresIn := fs.Int("expires-in", 0, "presigned URL expiry in seconds")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 2 {
				return usagef("objects presign-download takes BUCKET OBJECT_KEY")
			}
			if *expiresIn < 0 {
				return usagef("--expires-in must be >= 0")
			}
			body := map[string]any{"bucket": pos[0], "object_key": pos[1]}
			if *expiresIn > 0 {
				body["expires_in"] = *expiresIn
			}
			return a.invokeAndPrintAction("objects", *svc, "prepare_object_download", body)
		},
		"keys": func(args []string) error {
			fs := a.flags("objects keys")
			svc := fs.String("service", "", "objects service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("objects", *svc, "list_access_keys", nil)
		},
		"sts-rules": func(args []string) error {
			fs := a.flags("objects sts-rules")
			svcSel := fs.String("service", "", "objects service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			pid, err := a.resolveProjectID(pc, pt)
			if err != nil {
				return err
			}
			svc, err := a.resolvePlatformService(pc, pid, "objects", *svcSel)
			if err != nil {
				return err
			}
			rules, err := pc.ListObjectsSTSRules(a.ctx, pid, svc.ID)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{"service_id": svc.ID, "rules": orEmpty(rules)})
			}
			var rows [][]string
			for _, r := range rules {
				rows = append(rows, []string{r.ID, r.Name, r.Bucket, r.PrefixTemplate, r.Access, strconv.Itoa(r.MaxTTLSeconds) + "s", strconv.FormatBool(r.Enabled)})
			}
			a.table([]string{"ID", "NAME", "BUCKET", "PREFIX", "ACCESS", "MAX TTL", "ENABLED"}, rows)
			return nil
		},
		"usage": func(args []string) error {
			fs := a.flags("objects usage")
			svc := fs.String("service", "", "objects service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("objects", *svc, "usage_history", nil)
		},
		"action": func(args []string) error {
			return a.serviceActionSub("objects", args)
		},
	})
}

// --- auth -------------------------------------------------------------------

func (a *app) authCmd(args []string) error {
	return a.sub("auth", args, map[string]func([]string) error{
		"health": func(args []string) error {
			fs := a.flags("auth health")
			svc := fs.String("service", "", "auth service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("auth", *svc, "service_health", nil)
		},
		"users": func(args []string) error {
			fs := a.flags("auth users")
			svc := fs.String("service", "", "auth service ID or name")
			search := fs.String("search", "", "filter users by email or name")
			page := fs.Int("page", 1, "page number")
			perPage := fs.Int("per-page", 25, "users per page")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			body := map[string]any{"page": *page, "per_page": *perPage}
			if *search != "" {
				body["search"] = *search
			}
			return a.invokeAndPrintAction("auth", *svc, "list_users", body)
		},
		"user-create": func(args []string) error {
			fs := a.flags("auth user-create")
			svc := fs.String("service", "", "auth service ID or name")
			name := fs.String("name", "", "full display name for the user")
			passwordStdin := fs.Bool("password-stdin", false, "read initial user password from stdin (never as an argument)")
			confirmed := fs.Bool("confirmed", false, "mark email address as confirmed")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("auth user-create takes an email address")
			}
			body := map[string]any{"email": pos[0]}
			if *name != "" {
				body["full_name"] = *name
			}
			if *confirmed {
				body["confirmed"] = true
			}
			if *passwordStdin {
				pw, err := a.readSecret("Password for " + pos[0] + ": ")
				if err != nil {
					return err
				}
				body["password"] = pw
			}
			return a.invokeAndPrintAction("auth", *svc, "create_user", body)
		},
		"user-ban": func(args []string) error {
			fs := a.flags("auth user-ban")
			svc := fs.String("service", "", "auth service ID or name")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("auth user-ban takes a user ID")
			}
			return a.invokeAndPrintAction("auth", *svc, "ban_user", map[string]any{"user_id": pos[0]})
		},
		"user-unban": func(args []string) error {
			fs := a.flags("auth user-unban")
			svc := fs.String("service", "", "auth service ID or name")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("auth user-unban takes a user ID")
			}
			return a.invokeAndPrintAction("auth", *svc, "unban_user", map[string]any{"user_id": pos[0]})
		},
		"sessions": func(args []string) error {
			fs := a.flags("auth sessions")
			svc := fs.String("service", "", "auth service ID or name")
			userID := fs.String("user", "", "filter sessions by user ID")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			body := map[string]any{}
			if *userID != "" {
				body["user_id"] = *userID
			}
			return a.invokeAndPrintAction("auth", *svc, "list_sessions", body)
		},
		"roles": func(args []string) error {
			fs := a.flags("auth roles")
			svc := fs.String("service", "", "auth service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("auth", *svc, "get_role_config", nil)
		},
		"usage": func(args []string) error {
			fs := a.flags("auth usage")
			svc := fs.String("service", "", "auth service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("auth", *svc, "get_usage", nil)
		},
		"action": func(args []string) error {
			return a.serviceActionSub("auth", args)
		},
	})
}

// --- search -----------------------------------------------------------------

func (a *app) searchCmd(args []string) error {
	return a.sub("search", args, map[string]func([]string) error{
		"health": func(args []string) error {
			fs := a.flags("search health")
			svc := fs.String("service", "", "search service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("search", *svc, "service_health", nil)
		},
		"indexes": func(args []string) error {
			fs := a.flags("search indexes")
			svc := fs.String("service", "", "search service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("search", *svc, "list_indexes", nil)
		},
		"index-create": func(args []string) error {
			fs := a.flags("search index-create")
			svc := fs.String("service", "", "search service ID or name")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("search index-create takes an index name")
			}
			return a.invokeAndPrintAction("search", *svc, "create_index", map[string]any{"name": pos[0]})
		},
		"index-delete": func(args []string) error {
			fs := a.flags("search index-delete")
			svc := fs.String("service", "", "search service ID or name")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("search index-delete takes an index name")
			}
			return a.invokeAndPrintAction("search", *svc, "delete_index", map[string]any{"name": pos[0]})
		},
		"query": func(args []string) error {
			fs := a.flags("search query")
			svc := fs.String("service", "", "search service ID or name")
			limit := fs.Int("limit", 20, "maximum hits to return")
			offset := fs.Int("offset", 0, "hit offset for pagination")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 2 {
				return usagef("search query takes an index name and query string")
			}
			if *offset < 0 {
				return usagef("--offset must be >= 0")
			}
			body := map[string]any{"index": pos[0], "query": pos[1], "limit": *limit}
			if *offset > 0 {
				body["offset"] = *offset
			}
			return a.invokeAndPrintAction("search", *svc, "query", body)
		},
		"tasks": func(args []string) error {
			fs := a.flags("search tasks")
			svc := fs.String("service", "", "search service ID or name")
			taskID := fs.String("id", "", "inspect a specific search task ID")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if *taskID != "" {
				return a.invokeAndPrintAction("search", *svc, "get_task", map[string]any{"task_id": *taskID})
			}
			return a.invokeAndPrintAction("search", *svc, "list_tasks", nil)
		},
		"snapshots": func(args []string) error {
			fs := a.flags("search snapshots")
			svc := fs.String("service", "", "search service ID or name")
			create := fs.Bool("create", false, "trigger a new search snapshot")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if *create {
				return a.invokeAndPrintAction("search", *svc, "create_snapshot", nil)
			}
			return a.invokeAndPrintAction("search", *svc, "list_snapshots", nil)
		},
		"action": func(args []string) error {
			return a.serviceActionSub("search", args)
		},
	})
}

// --- vault (Customer Secrets service) ---------------------------------------

func (a *app) vaultCmd(args []string) error {
	return a.sub("vault", args, map[string]func([]string) error{
		"health": func(args []string) error {
			fs := a.flags("vault health")
			svc := fs.String("service", "", "secrets service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("secrets", *svc, "service_health", nil)
		},
		"namespaces": func(args []string) error {
			fs := a.flags("vault namespaces")
			svc := fs.String("service", "", "secrets service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("secrets", *svc, "list_namespaces", nil)
		},
		"ls": func(args []string) error {
			fs := a.flags("vault ls")
			svc := fs.String("service", "", "secrets service ID or name")
			ns := fs.String("namespace", "", "secrets namespace")
			pathFlag := fs.String("path", "", "secret path filter")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			body := map[string]any{}
			if *ns != "" {
				body["namespace"] = *ns
			}
			if *pathFlag != "" {
				body["path"] = *pathFlag
			}
			return a.invokeAndPrintAction("secrets", *svc, "list_secrets", body)
		},
		"set": func(args []string) error {
			fs := a.flags("vault set")
			svc := fs.String("service", "", "secrets service ID or name")
			ns := fs.String("namespace", "", "secrets namespace")
			keyFlag := fs.String("key", "", "secret key name (alternative to positional KEY)")
			comment := fs.String("comment", "", "optional comment describing the secret")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			secretPath, secretKey, err := parseSecretPathKey("vault set", pos, *keyFlag)
			if err != nil {
				return err
			}
			val, err := a.readSecret("Value for " + secretPath + "#" + secretKey + ": ")
			if err != nil {
				return err
			}
			body := map[string]any{
				"path":  secretPath,
				"key":   secretKey,
				"value": val,
			}
			if *ns != "" {
				body["namespace"] = *ns
			}
			if *comment != "" {
				body["comment"] = *comment
			}
			return a.invokeAndPrintAction("secrets", *svc, "put_secret", body)
		},
		"get": func(args []string) error {
			fs := a.flags("vault get")
			svc := fs.String("service", "", "secrets service ID or name")
			ns := fs.String("namespace", "", "secrets namespace")
			keyFlag := fs.String("key", "", "secret key name (alternative to positional KEY)")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			secretPath, secretKey, err := parseSecretPathKey("vault get", pos, *keyFlag)
			if err != nil {
				return err
			}
			body := map[string]any{"path": secretPath, "key": secretKey}
			if *ns != "" {
				body["namespace"] = *ns
			}
			return a.invokeAndPrintAction("secrets", *svc, "reveal_secret", body)
		},
		"rm": func(args []string) error {
			fs := a.flags("vault rm")
			svc := fs.String("service", "", "secrets service ID or name")
			ns := fs.String("namespace", "", "secrets namespace")
			keyFlag := fs.String("key", "", "secret key name (alternative to positional KEY)")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			secretPath, secretKey, err := parseSecretPathKey("vault rm", pos, *keyFlag)
			if err != nil {
				return err
			}
			body := map[string]any{"path": secretPath, "key": secretKey}
			if *ns != "" {
				body["namespace"] = *ns
			}
			return a.invokeAndPrintAction("secrets", *svc, "delete_secret", body)
		},
		"exports": func(args []string) error {
			fs := a.flags("vault exports")
			list := fs.Bool("list", false, "list existing cross-product secret exports instead of sinks")
			create := fs.Bool("create", false, "create a value-free secret export from a project service to a Secrets sink")
			srcSvc := fs.String("source-service", "", "source service ID for --create")
			srcKind := fs.String("source-kind", "", "source credential kind (e.g. database_url) for --create")
			srcRes := fs.String("source-resource", "", "optional source resource ID for --create")
			dstSvc := fs.String("target-service", "", "target secrets service ID (defaults to sole project secrets service)")
			ns := fs.String("namespace", "", "destination namespace for --create")
			dstPath := fs.String("path", "", "destination secret path for --create")
			dstField := fs.String("field", "", "destination field name for --create")
			mode := fs.String("mode", "create", "export mode: create or update")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if *list && *create {
				return usagef("--list and --create cannot be used together")
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			pid, err := a.resolveProjectID(pc, pt)
			if err != nil {
				return err
			}
			if *list {
				exports, err := pc.ListSecretExports(a.ctx, pid)
				if err != nil {
					return err
				}
				if a.json {
					return a.printJSON(map[string]any{"project_id": pid, "exports": orEmpty(exports)})
				}
				var rows [][]string
				for _, e := range exports {
					rows = append(rows, []string{e.ID, e.SourceServiceID + ":" + e.SourceKind, e.TargetServiceID, e.DestinationPath + "#" + e.DestinationField, e.State})
				}
				a.table([]string{"ID", "SOURCE", "TARGET", "DESTINATION", "STATE"}, rows)
				return nil
			}
			if *create {
				if *srcSvc == "" || *srcKind == "" || *dstPath == "" || *dstField == "" {
					return usagef("vault exports --create requires --source-service, --source-kind, --path, and --field")
				}
				targetID := *dstSvc
				if targetID == "" {
					svc, err := a.resolvePlatformService(pc, pid, "secrets", "")
					if err != nil {
						return err
					}
					targetID = svc.ID
				}
				exp, err := pc.CreateSecretExport(a.ctx, pid, platform.CreateSecretExportRequest{
					SourceServiceID:  *srcSvc,
					SourceKind:       *srcKind,
					SourceResourceID: *srcRes,
					TargetServiceID:  targetID,
					Destination: platform.SecretExportDestination{
						Namespace: *ns,
						Path:      *dstPath,
						Field:     *dstField,
					},
					Mode: *mode,
				})
				if err != nil {
					return err
				}
				if a.json {
					return a.printJSON(exp)
				}
				fmt.Fprintf(a.out(), "Secret export %s (%s): %s:%s -> %s/%s#%s\n",
					exp.ID, exp.State, exp.SourceServiceID, exp.SourceKind, exp.TargetServiceID, exp.DestinationPath, exp.DestinationField)
				return nil
			}
			sinks, err := pc.ListSecretSinks(a.ctx, pid)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{"project_id": pid, "sinks": orEmpty(sinks)})
			}
			var rows [][]string
			for _, s := range sinks {
				rows = append(rows, []string{s.TargetServiceID, s.Name, s.Status, strconv.FormatBool(s.Eligible), or(s.UnavailableReason, "-")})
			}
			a.table([]string{"TARGET SERVICE", "NAME", "STATUS", "ELIGIBLE", "REASON"}, rows)
			return nil
		},
		"action": func(args []string) error {
			return a.serviceActionSub("secrets", args)
		},
	})
}

// --- cache (Valkey) ---------------------------------------------------------

func (a *app) cacheCmd(args []string) error {
	return a.sub("cache", args, map[string]func([]string) error{
		"health": func(args []string) error {
			fs := a.flags("cache health")
			svc := fs.String("service", "", "cache service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("cache", *svc, "service_health", nil)
		},
		"config": func(args []string) error {
			fs := a.flags("cache config")
			svc := fs.String("service", "", "cache service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("cache", *svc, "get_config", nil)
		},
		"metrics": func(args []string) error {
			fs := a.flags("cache metrics")
			svc := fs.String("service", "", "cache service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("cache", *svc, "get_metrics", nil)
		},
		"allowlist": func(args []string) error {
			fs := a.flags("cache allowlist")
			svc := fs.String("service", "", "cache service ID or name")
			addCIDR := fs.String("add", "", "add a CIDR or IPv4 address")
			removeCIDR := fs.String("remove", "", "remove a CIDR or IPv4 address")
			label := fs.String("label", "", "optional label when using --add")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if *addCIDR != "" && *removeCIDR != "" {
				return usagef("--add and --remove cannot be used together")
			}
			if *addCIDR != "" {
				body := map[string]any{"ip_address": *addCIDR}
				if *label != "" {
					body["ip_label"] = *label
				}
				return a.invokeAndPrintAction("cache", *svc, "add_ip", body)
			}
			if *removeCIDR != "" {
				return a.invokeAndPrintAction("cache", *svc, "remove_ip", map[string]any{"ip_address": *removeCIDR})
			}
			return a.invokeAndPrintAction("cache", *svc, "list_ip_allowlist", nil)
		},
		"flush": func(args []string) error {
			fs := a.flags("cache flush")
			svc := fs.String("service", "", "cache service ID or name")
			yes := fs.Bool("yes", false, "confirm flushing all keys in the cache")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if !*yes {
				return usagef("pass --yes to confirm flushing all keys from the cache")
			}
			return a.invokeAndPrintAction("cache", *svc, "flush_cache", map[string]any{"confirm": true})
		},
		"snapshots": func(args []string) error {
			fs := a.flags("cache snapshots")
			svc := fs.String("service", "", "cache service ID or name")
			create := fs.Bool("create", false, "create a new snapshot")
			restore := fs.String("restore", "", "restore snapshot ID (dedicated plans only)")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if *create && *restore != "" {
				return usagef("--create and --restore cannot be used together")
			}
			if *create {
				return a.invokeAndPrintAction("cache", *svc, "create_snapshot", nil)
			}
			if *restore != "" {
				return a.invokeAndPrintAction("cache", *svc, "restore_snapshot", map[string]any{"snapshot_id": *restore, "confirm": true})
			}
			return a.invokeAndPrintAction("cache", *svc, "list_snapshots", nil)
		},
		"cli": func(args []string) error {
			fs := a.flags("cache cli")
			urlFlag := fs.String("url", "", "Valkey/Redis URL (defaults to VALKEY_URL or REDIS_URL)")
			pos, rest, err := parseArgs(fs, args)
			if err != nil {
				return err
			}
			if err := emptyFlag(fs); err != nil {
				return err
			}
			if len(pos) > 0 {
				return usagef("cache cli takes flags before -- and extra CLI arguments after --")
			}
			targetURL := or(*urlFlag, or(a.env.Getenv("VALKEY_URL"), a.env.Getenv("REDIS_URL")))
			if targetURL == "" {
				return usagef("no VALKEY_URL or REDIS_URL in environment: run inside CloudShell or pass --url")
			}
			bin, err := exec.LookPath("valkey-cli")
			if err != nil {
				bin, err = exec.LookPath("redis-cli")
				if err != nil {
					return exitWith(exitError, "valkey-cli/redis-cli not found in PATH: install redis-tools")
				}
			}
			cliArgs := []string{}
			if strings.HasPrefix(targetURL, "rediss://") || strings.HasPrefix(targetURL, "valkeys://") {
				cliArgs = append(cliArgs, "--tls")
			}
			cliArgs = append(cliArgs, "-u", targetURL)
			cliArgs = append(cliArgs, rest...)
			return a.runInteractive(bin, cliArgs)
		},
		"action": func(args []string) error {
			return a.serviceActionSub("cache", args)
		},
	})
}

// --- realtime ---------------------------------------------------------------

func (a *app) realtimeCmd(args []string) error {
	return a.sub("realtime", args, map[string]func([]string) error{
		"health": func(args []string) error {
			fs := a.flags("realtime health")
			svc := fs.String("service", "", "realtime service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("realtime", *svc, "service_health", nil)
		},
		"usage": func(args []string) error {
			fs := a.flags("realtime usage")
			svc := fs.String("service", "", "realtime service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("realtime", *svc, "get_usage", nil)
		},
		"namespaces": func(args []string) error {
			fs := a.flags("realtime namespaces")
			svc := fs.String("service", "", "realtime service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("realtime", *svc, "list_namespaces", nil)
		},
		"namespace-create": func(args []string) error {
			fs := a.flags("realtime namespace-create")
			svc := fs.String("service", "", "realtime service ID or name")
			presence := fs.Bool("presence", false, "enable presence tracking on the namespace")
			historySize := fs.Int("history-size", 0, "number of messages retained in history")
			historyTTL := fs.String("history-ttl", "", "history retention TTL as seconds or duration (e.g. 300 or 5m)")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("realtime namespace-create takes a namespace name")
			}
			body := map[string]any{"name": pos[0]}
			if *presence {
				body["presence"] = true
			}
			if *historySize > 0 {
				body["history_size"] = *historySize
			}
			if *historyTTL != "" {
				secs, err := parseSecondsDuration(*historyTTL)
				if err != nil {
					return usagef("--history-ttl: %v", err)
				}
				body["history_ttl_seconds"] = secs
			}
			return a.invokeAndPrintAction("realtime", *svc, "create_namespace", body)
		},
		"channels": func(args []string) error {
			fs := a.flags("realtime channels")
			svc := fs.String("service", "", "realtime service ID or name")
			pattern := fs.String("pattern", "", "optional channel filter pattern")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			body := map[string]any{}
			if *pattern != "" {
				body["pattern"] = *pattern
			}
			return a.invokeAndPrintAction("realtime", *svc, "list_channels", body)
		},
		"presence": func(args []string) error {
			fs := a.flags("realtime presence")
			svc := fs.String("service", "", "realtime service ID or name")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("realtime presence takes a channel name")
			}
			return a.invokeAndPrintAction("realtime", *svc, "get_presence", map[string]any{"channel": pos[0]})
		},
		"publish": func(args []string) error {
			fs := a.flags("realtime publish")
			svc := fs.String("service", "", "realtime service ID or name")
			data := fs.String("data", "", "JSON object payload to publish")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("realtime publish takes a channel name")
			}
			payload, err := parseJSONObject(*data)
			if err != nil {
				return err
			}
			return a.invokeAndPrintAction("realtime", *svc, "publish_message", map[string]any{
				"channel": pos[0],
				"data":    payload,
			})
		},
		"mint-token": func(args []string) error {
			fs := a.flags("realtime mint-token")
			svc := fs.String("service", "", "realtime service ID or name")
			subject := fs.String("subject", "", "subject (user ID) for the test client token")
			channel := fs.String("channel", "", "channel name for the test client token")
			ttl := fs.Int("ttl", 300, "token TTL in seconds")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			body := map[string]any{"ttl_seconds": *ttl}
			if *subject != "" {
				body["subject"] = *subject
			}
			if *channel != "" {
				body["channel"] = *channel
			}
			return a.invokeAndPrintAction("realtime", *svc, "mint_test_token", body)
		},
		"action": func(args []string) error {
			return a.serviceActionSub("realtime", args)
		},
	})
}

// --- messages (alias: messaging) --------------------------------------------

func (a *app) messagesCmd(args []string) error {
	return a.sub("messages", args, map[string]func([]string) error{
		"health": func(args []string) error {
			fs := a.flags("messages health")
			svc := fs.String("service", "", "messaging service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("messaging", *svc, "service_health", nil)
		},
		"usage": func(args []string) error {
			fs := a.flags("messages usage")
			svc := fs.String("service", "", "messaging service ID or name")
			rng := fs.String("range", "", "usage window: 24h, 7d, or 30d")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			body := map[string]any{}
			if *rng != "" {
				r := strings.ToLower(strings.TrimSpace(*rng))
				switch r {
				case "24h", "7d", "30d":
					body["range"] = r
				default:
					return usagef("--range must be one of: 24h, 7d, 30d")
				}
			}
			return a.invokeAndPrintAction("messaging", *svc, "get_usage", body)
		},
		"topics": func(args []string) error {
			fs := a.flags("messages topics")
			svc := fs.String("service", "", "messaging service ID or name")
			limit := fs.Int("limit", 0, "maximum topics to return (1-200)")
			cursor := fs.String("cursor", "", "pagination cursor from a previous listing")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if *limit < 0 || *limit > 200 {
				return usagef("--limit must be between 1 and 200")
			}
			body := map[string]any{}
			if *limit > 0 {
				body["limit"] = *limit
			}
			if *cursor != "" {
				body["cursor"] = *cursor
			}
			return a.invokeAndPrintAction("messaging", *svc, "list_topics", body)
		},
		"topic-create": func(args []string) error {
			fs := a.flags("messages topic-create")
			svc := fs.String("service", "", "messaging service ID or name")
			description := fs.String("description", "", "optional topic description")
			retentionMaxAge := fs.String("retention-max-age", "", "message retention max age as seconds or duration (e.g. 86400 or 24h)")
			retentionMaxBytes := fs.Int64("retention-max-bytes", 0, "message retention max size in bytes (>= 1024)")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("messages topic-create takes a topic name")
			}
			if *retentionMaxBytes < 0 || (*retentionMaxBytes > 0 && *retentionMaxBytes < 1024) {
				return usagef("--retention-max-bytes must be >= 1024")
			}
			body := map[string]any{"name": pos[0]}
			if *description != "" {
				body["description"] = *description
			}
			if *retentionMaxAge != "" {
				secs, err := parseSecondsDuration(*retentionMaxAge)
				if err != nil {
					return usagef("--retention-max-age: %v", err)
				}
				body["retention_max_age_seconds"] = secs
			}
			if *retentionMaxBytes > 0 {
				body["retention_max_bytes"] = *retentionMaxBytes
			}
			return a.invokeAndPrintAction("messaging", *svc, "create_topic", body)
		},
		"topic-delete": func(args []string) error {
			fs := a.flags("messages topic-delete")
			svc := fs.String("service", "", "messaging service ID or name")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("messages topic-delete takes a topic ID")
			}
			return a.invokeAndPrintAction("messaging", *svc, "delete_topic", map[string]any{"topic_id": pos[0]})
		},
		"subscriptions": func(args []string) error {
			fs := a.flags("messages subscriptions")
			svc := fs.String("service", "", "messaging service ID or name")
			topicFlag := fs.String("topic", "", "topic ID (alternative to positional TOPIC_ID)")
			limit := fs.Int("limit", 0, "maximum subscriptions to return (1-200)")
			cursor := fs.String("cursor", "", "pagination cursor from a previous listing")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			var topicID string
			switch {
			case len(pos) == 1 && *topicFlag == "":
				topicID = pos[0]
			case len(pos) == 0 && *topicFlag != "":
				topicID = *topicFlag
			default:
				return usagef("messages subscriptions takes TOPIC_ID (or --topic TOPIC_ID)")
			}
			if *limit < 0 || *limit > 200 {
				return usagef("--limit must be between 1 and 200")
			}
			body := map[string]any{"topic_id": topicID}
			if *limit > 0 {
				body["limit"] = *limit
			}
			if *cursor != "" {
				body["cursor"] = *cursor
			}
			return a.invokeAndPrintAction("messaging", *svc, "list_subscriptions", body)
		},
		"subscription-create": func(args []string) error {
			fs := a.flags("messages subscription-create")
			svc := fs.String("service", "", "messaging service ID or name")
			metadataFilter := fs.String("metadata-filter", "", "optional JSON object of metadata key/value filter rules")
			maxAttempts := fs.Int("max-attempts", 0, "maximum delivery attempts (1-20)")
			timeoutSecs := fs.Int("timeout", 0, "webhook delivery timeout in seconds (1-60)")
			idemKey := fs.String("idempotency-key", "", "optional idempotency key")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 3 {
				return usagef("messages subscription-create takes TOPIC_ID NAME ENDPOINT_URL")
			}
			if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(pos[2])), "https://") {
				return usagef("ENDPOINT_URL must be an https:// URL")
			}
			if *maxAttempts < 0 || *maxAttempts > 20 {
				return usagef("--max-attempts must be between 1 and 20")
			}
			if *timeoutSecs < 0 || *timeoutSecs > 60 {
				return usagef("--timeout must be between 1 and 60")
			}
			body := map[string]any{
				"topic_id":     pos[0],
				"name":         pos[1],
				"endpoint_url": pos[2],
			}
			if *metadataFilter != "" {
				filterObj, err := parseJSONObject(*metadataFilter)
				if err != nil {
					return usagef("--metadata-filter: %v", err)
				}
				body["metadata_filter"] = filterObj
			}
			if *maxAttempts > 0 {
				body["max_attempts"] = *maxAttempts
			}
			if *timeoutSecs > 0 {
				body["timeout_seconds"] = *timeoutSecs
			}
			if *idemKey != "" {
				body["idempotency_key"] = *idemKey
			}
			return a.invokeAndPrintAction("messaging", *svc, "create_subscription", body)
		},
		"subscription-delete": func(args []string) error {
			fs := a.flags("messages subscription-delete")
			svc := fs.String("service", "", "messaging service ID or name")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("messages subscription-delete takes a subscription ID")
			}
			return a.invokeAndPrintAction("messaging", *svc, "delete_subscription", map[string]any{"subscription_id": pos[0]})
		},
		"publish": func(args []string) error {
			fs := a.flags("messages publish")
			svc := fs.String("service", "", "messaging service ID or name")
			data := fs.String("data", "", "JSON payload to publish")
			text := fs.String("text", "", "plain text payload to publish (alternative to --data)")
			contentType := fs.String("content-type", "", "optional MIME content type (e.g. application/json)")
			metadata := fs.String("metadata", "", "optional JSON object of message metadata key/value pairs")
			idemKey := fs.String("idempotency-key", "", "optional idempotency key")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("messages publish takes a topic ID")
			}
			if *data != "" && *text != "" {
				return usagef("--data and --text cannot be used together")
			}
			if *data == "" && *text == "" {
				return usagef("messages publish requires --data JSON or --text STRING")
			}
			var payload any
			if *data != "" {
				if err := json.Unmarshal([]byte(*data), &payload); err != nil {
					return usagef("--data must be valid JSON: %v", err)
				}
			} else {
				payload = *text
			}
			body := map[string]any{
				"topic_id": pos[0],
				"payload":  payload,
			}
			if *contentType != "" {
				body["content_type"] = *contentType
			}
			if *metadata != "" {
				metaObj, err := parseJSONObject(*metadata)
				if err != nil {
					return usagef("--metadata: %v", err)
				}
				body["metadata"] = metaObj
			}
			if *idemKey != "" {
				body["idempotency_key"] = *idemKey
			}
			return a.invokeAndPrintAction("messaging", *svc, "publish_message", body)
		},
		"deliveries": func(args []string) error {
			fs := a.flags("messages deliveries")
			svc := fs.String("service", "", "messaging service ID or name")
			topicID := fs.String("topic", "", "filter deliveries by topic ID")
			subID := fs.String("subscription", "", "filter deliveries by subscription ID")
			state := fs.String("state", "", "filter by state (pending, delivering, retry_scheduled, delivered, dead_lettered, cancelled)")
			limit := fs.Int("limit", 0, "maximum deliveries to return (1-200)")
			cursor := fs.String("cursor", "", "pagination cursor from a previous listing")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if *limit < 0 || *limit > 200 {
				return usagef("--limit must be between 1 and 200")
			}
			body := map[string]any{}
			if *topicID != "" {
				body["topic_id"] = *topicID
			}
			if *subID != "" {
				body["subscription_id"] = *subID
			}
			if *state != "" {
				st := strings.ToLower(strings.TrimSpace(*state))
				switch st {
				case "pending", "delivering", "retry_scheduled", "delivered", "dead_lettered", "cancelled":
					body["state"] = st
				default:
					return usagef("--state must be one of: pending, delivering, retry_scheduled, delivered, dead_lettered, cancelled")
				}
			}
			if *limit > 0 {
				body["limit"] = *limit
			}
			if *cursor != "" {
				body["cursor"] = *cursor
			}
			return a.invokeAndPrintAction("messaging", *svc, "list_deliveries", body)
		},
		"dlq": func(args []string) error {
			fs := a.flags("messages dlq")
			svc := fs.String("service", "", "messaging service ID or name")
			topicID := fs.String("topic", "", "filter dead letters by topic ID")
			subID := fs.String("subscription", "", "filter dead letters by subscription ID")
			limit := fs.Int("limit", 0, "maximum dead letters to return (1-200)")
			cursor := fs.String("cursor", "", "pagination cursor from a previous listing")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if *limit < 0 || *limit > 200 {
				return usagef("--limit must be between 1 and 200")
			}
			body := map[string]any{}
			if *topicID != "" {
				body["topic_id"] = *topicID
			}
			if *subID != "" {
				body["subscription_id"] = *subID
			}
			if *limit > 0 {
				body["limit"] = *limit
			}
			if *cursor != "" {
				body["cursor"] = *cursor
			}
			return a.invokeAndPrintAction("messaging", *svc, "list_dead_letters", body)
		},
		"redrive": func(args []string) error {
			fs := a.flags("messages redrive")
			svc := fs.String("service", "", "messaging service ID or name")
			deliveryIDs := fs.String("delivery-ids", "", "comma-separated dead-letter delivery IDs to redrive")
			limit := fs.Int("limit", 0, "maximum dead letters to redrive (1-500)")
			idemKey := fs.String("idempotency-key", "", "optional idempotency key")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("messages redrive takes a subscription ID")
			}
			if *limit < 0 || *limit > 500 {
				return usagef("--limit must be between 1 and 500")
			}
			body := map[string]any{"subscription_id": pos[0]}
			if *deliveryIDs != "" {
				var ids []string
				for _, raw := range strings.Split(*deliveryIDs, ",") {
					if id := strings.TrimSpace(raw); id != "" {
						ids = append(ids, id)
					}
				}
				if len(ids) == 0 {
					return usagef("--delivery-ids must include at least one delivery ID")
				}
				body["delivery_ids"] = ids
			}
			if *limit > 0 {
				body["limit"] = *limit
			}
			if *idemKey != "" {
				body["idempotency_key"] = *idemKey
			}
			return a.invokeAndPrintAction("messaging", *svc, "redrive_dead_letters", body)
		},
		"keys": func(args []string) error {
			fs := a.flags("messages keys")
			svc := fs.String("service", "", "messaging service ID or name")
			includeRevoked := fs.Bool("include-revoked", false, "include revoked HTTPS keys when listing")
			createLabel := fs.String("create", "", "create a new HTTPS key with this label")
			permsFlag := fs.String("permissions", "", "comma-separated permissions when using --create (default messaging:publish; e.g. messaging:read,messaging:publish,messaging:manage)")
			revokeID := fs.String("revoke", "", "revoke an HTTPS key by key ID")
			idemKey := fs.String("idempotency-key", "", "optional idempotency key for --create or --revoke")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if *createLabel != "" && *revokeID != "" {
				return usagef("--create and --revoke cannot be used together")
			}
			if *createLabel != "" {
				body := map[string]any{"label": *createLabel}
				if *permsFlag != "" {
					var perms []string
					for _, raw := range strings.Split(*permsFlag, ",") {
						if p := strings.ToLower(strings.TrimSpace(raw)); p != "" {
							perms = append(perms, p)
						}
					}
					if len(perms) == 0 {
						return usagef("--permissions must include at least one permission")
					}
					body["permissions"] = perms
				}
				if *idemKey != "" {
					body["idempotency_key"] = *idemKey
				}
				return a.invokeAndPrintAction("messaging", *svc, "create_https_key", body)
			}
			if *revokeID != "" {
				body := map[string]any{"key_id": *revokeID}
				if *idemKey != "" {
					body["idempotency_key"] = *idemKey
				}
				return a.invokeAndPrintAction("messaging", *svc, "revoke_https_key", body)
			}
			body := map[string]any{}
			if *includeRevoked {
				body["include_revoked"] = true
			}
			return a.invokeAndPrintAction("messaging", *svc, "list_https_keys", body)
		},
		"action": func(args []string) error {
			return a.serviceActionSub("messaging", args)
		},
	})
}

// --- cdc (PostgreSQL logical-replication CDC streams) -----------------------

func (a *app) cdcCmd(args []string) error {
	return a.sub("cdc", args, map[string]func([]string) error{
		"list": func(args []string) error {
			fs := a.flags("cdc list")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			pid, err := a.resolveProjectID(pc, pt)
			if err != nil {
				return err
			}
			streams, err := pc.ListCDCStreams(a.ctx, pid)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{"project_id": pid, "streams": orEmpty(streams)})
			}
			var rows [][]string
			for _, st := range streams {
				rows = append(rows, []string{
					st.ID,
					st.SinkKind,
					st.SourceServiceID,
					st.TargetServiceID,
					st.SlotName,
					st.PublicationName,
					strings.Join(st.Tables, ","),
					st.Status,
				})
			}
			a.table([]string{"ID", "SINK", "SOURCE", "TARGET", "SLOT", "PUBLICATION", "TABLES", "STATUS"}, rows)
			return nil
		},
		"create": func(args []string) error {
			fs := a.flags("cdc create")
			sourceSel := fs.String("source", "", "source dedicated Postgres service ID or name (auto-selected when project has one)")
			targetSel := fs.String("target", "", "target Realtime or Search service ID or name (auto-selected when project has one)")
			sink := fs.String("sink", "", "CDC sink kind: realtime or search (required)")
			slot := fs.String("slot", "", "optional PostgreSQL logical replication slot name (defaults to impulse_<sink>_cdc_<slug>)")
			publication := fs.String("publication", "", "optional PostgreSQL publication name (defaults to impulse_cdc_<slot>)")
			tablesFlag := fs.String("tables", "", "comma-separated list of table names to stream (required)")
			configFlag := fs.String("config", "", "optional JSON object of sink-specific configuration")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			sinkKind := strings.ToLower(strings.TrimSpace(*sink))
			if sinkKind != "realtime" && sinkKind != "search" {
				return usagef("cdc create requires --sink realtime or --sink search")
			}
			var tables []string
			for _, raw := range strings.Split(*tablesFlag, ",") {
				if t := strings.TrimSpace(raw); t != "" {
					tables = append(tables, t)
				}
			}
			if len(tables) == 0 {
				return usagef("cdc create requires --tables with at least one table name")
			}
			var cfg map[string]any
			if *configFlag != "" {
				parsed, err := parseJSONObject(*configFlag)
				if err != nil {
					return usagef("--config: %v", err)
				}
				cfg = parsed
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			pid, err := a.resolveProjectID(pc, pt)
			if err != nil {
				return err
			}
			srcSvc, err := a.resolvePlatformService(pc, pid, "postgres", *sourceSel)
			if err != nil {
				return err
			}
			tgtSvc, err := a.resolvePlatformService(pc, pid, sinkKind, *targetSel)
			if err != nil {
				return err
			}
			slotName := strings.TrimSpace(*slot)
			if slotName == "" {
				slotName = defaultCDCSlotName(sinkKind, tables, tgtSvc.ID)
			}
			stream, err := pc.CreateCDCStream(a.ctx, pid, platform.CreateCDCStreamRequest{
				SourceServiceID: srcSvc.ID,
				TargetServiceID: tgtSvc.ID,
				SinkKind:        sinkKind,
				PublicationName: *publication,
				SlotName:        slotName,
				Tables:          tables,
				Config:          cfg,
			})
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(stream)
			}
			fmt.Fprintf(a.out(), "Created CDC stream %s (%s): %s -> %s (%s, slot=%s, publication=%s, tables=%s).\n",
				stream.ID, or(stream.Status, "pending"), stream.SourceServiceID, stream.TargetServiceID,
				stream.SinkKind, stream.SlotName, stream.PublicationName, strings.Join(stream.Tables, ","))
			return nil
		},
		"delete": func(args []string) error {
			fs := a.flags("cdc delete")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("cdc delete takes a CDC stream ID")
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			pid, err := a.resolveProjectID(pc, pt)
			if err != nil {
				return err
			}
			if err := pc.DeleteCDCStream(a.ctx, pid, pos[0]); err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{"deleted": true, "project_id": pid, "stream_id": pos[0]})
			}
			fmt.Fprintf(a.out(), "Deleted CDC stream %s.\n", pos[0])
			return nil
		},
	})
}

// --- mail -------------------------------------------------------------------

func (a *app) mailCmd(args []string) error {
	return a.sub("mail", args, map[string]func([]string) error{
		"usage": func(args []string) error {
			fs := a.flags("mail usage")
			svc := fs.String("service", "", "mail service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("mail", *svc, "get_usage", nil)
		},
		"domains": func(args []string) error {
			fs := a.flags("mail domains")
			svc := fs.String("service", "", "mail service ID or name")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			return a.invokeAndPrintAction("mail", *svc, "list_domains", nil)
		},
		"domain-add": func(args []string) error {
			fs := a.flags("mail domain-add")
			svc := fs.String("service", "", "mail service ID or name")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("mail domain-add takes a domain name")
			}
			return a.invokeAndPrintAction("mail", *svc, "add_domain", map[string]any{"domain": pos[0]})
		},
		"suppressions": func(args []string) error {
			fs := a.flags("mail suppressions")
			svc := fs.String("service", "", "mail service ID or name")
			addAddr := fs.String("add", "", "add an email address to the suppression list")
			removeAddr := fs.String("remove", "", "remove an email address from the suppression list")
			kindFlag := fs.String("kind", "", "suppression kind (manual, bounce, complaint, unsubscribe, import)")
			reason := fs.String("reason", "", "alias for --kind (mapped cleanly to suppression kind)")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if *addAddr != "" && *removeAddr != "" {
				return usagef("--add and --remove cannot be used together")
			}
			if *kindFlag != "" && *reason != "" {
				return usagef("--kind and --reason cannot be used together")
			}
			if *addAddr != "" {
				body := map[string]any{"email": *addAddr}
				rawKind := or(*kindFlag, *reason)
				if rawKind != "" {
					mapped, err := normalizeSuppressionKind(rawKind)
					if err != nil {
						return err
					}
					body["kind"] = mapped
				}
				return a.invokeAndPrintAction("mail", *svc, "add_suppression", body)
			}
			if *removeAddr != "" {
				return a.invokeAndPrintAction("mail", *svc, "remove_suppression", map[string]any{"email": *removeAddr})
			}
			return a.invokeAndPrintAction("mail", *svc, "list_suppressions", nil)
		},
		"queue": func(args []string) error {
			fs := a.flags("mail queue")
			svc := fs.String("service", "", "mail service ID or name")
			list := fs.Bool("list", false, "list individual queued messages instead of summary")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if *list {
				return a.invokeAndPrintAction("mail", *svc, "list_queue", nil)
			}
			return a.invokeAndPrintAction("mail", *svc, "get_queue_summary", nil)
		},
		"send": func(args []string) error {
			fs := a.flags("mail send")
			svcSel := fs.String("service", "", "mail service ID or name")
			from := fs.String("from", "", "sender email address (required)")
			to := fs.String("to", "", "comma-separated recipient email addresses (required)")
			subject := fs.String("subject", "", "message subject (required)")
			text := fs.String("text", "", "plain-text body")
			html := fs.String("html", "", "HTML body")
			replyTo := fs.String("reply-to", "", "optional Reply-To address")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			if *from == "" || *to == "" || *subject == "" {
				return usagef("mail send requires --from, --to, and --subject")
			}
			if *text == "" && *html == "" {
				return usagef("mail send requires --text or --html")
			}
			var recipients []string
			for _, r := range strings.Split(*to, ",") {
				if r = strings.TrimSpace(r); r != "" {
					recipients = append(recipients, r)
				}
			}
			if len(recipients) == 0 {
				return usagef("--to must include at least one recipient email")
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			pid, err := a.resolveProjectID(pc, pt)
			if err != nil {
				return err
			}
			svc, err := a.resolvePlatformService(pc, pid, "mail", *svcSel)
			if err != nil {
				return err
			}
			res, err := pc.SendMail(a.ctx, pid, svc.ID, platform.MailSendRequest{
				From:    *from,
				To:      recipients,
				Subject: *subject,
				Text:    *text,
				HTML:    *html,
				ReplyTo: *replyTo,
			})
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(res)
			}
			fmt.Fprintf(a.out(), "Sent mail via %s (%s) to %s.\n", svc.Name, svc.ID, strings.Join(recipients, ", "))
			return nil
		},
		"action": func(args []string) error {
			return a.serviceActionSub("mail", args)
		},
	})
}

// --- dns --------------------------------------------------------------------

func (a *app) dnsCmd(args []string) error {
	return a.sub("dns", args, map[string]func([]string) error{
		"zones": func(args []string) error {
			fs := a.flags("dns zones")
			org := fs.String("org", "", "org ID override")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			zones, err := pc.ListDNSZones(a.ctx, or(*org, pt.orgID))
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{"zones": orEmpty(zones)})
			}
			var rows [][]string
			for _, z := range zones {
				rows = append(rows, []string{z.ID, z.Name, or(z.Authority, "-"), or(z.NSStatus, "-"), strings.Join(z.VanityNameservers, ", ")})
			}
			a.table([]string{"ID", "ZONE", "AUTHORITY", "NS STATUS", "NAMESERVERS"}, rows)
			return nil
		},
		"records": func(args []string) error {
			fs := a.flags("dns records")
			org := fs.String("org", "", "org ID override")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("dns records takes a zone ID or domain name")
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			orgID := or(*org, pt.orgID)
			zoneID, err := a.resolveDNSZoneID(pc, orgID, pos[0])
			if err != nil {
				return err
			}
			recs, err := pc.ListDNSRecords(a.ctx, zoneID, orgID)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{"zone_id": zoneID, "records": orEmpty(recs)})
			}
			var rows [][]string
			for _, r := range recs {
				rows = append(rows, []string{r.ID, r.Type, r.Host, r.Value, strconv.Itoa(r.TTL), or(r.ManagedBy, "-")})
			}
			a.table([]string{"ID", "TYPE", "HOST", "VALUE", "TTL", "MANAGED BY"}, rows)
			return nil
		},
		"set": func(args []string) error {
			fs := a.flags("dns set")
			org := fs.String("org", "", "org ID override")
			ttl := fs.Int("ttl", 300, "record TTL in seconds")
			priority := fs.Int("priority", -1, "MX/SRV record priority")
			note := fs.String("note", "", "optional record note (pass --note \"\" to clear an existing note)")
			force := fs.Bool("force", false, "force update on a locked binding record")
			pos, err := parseAllowEmpty(fs, args, "note")
			if err != nil {
				return err
			}
			if len(pos) != 4 {
				return usagef("dns set takes ZONE TYPE HOST VALUE")
			}
			noteSet := false
			fs.Visit(func(f *flag.Flag) {
				if f.Name == "note" {
					noteSet = true
				}
			})
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			orgID := or(*org, pt.orgID)
			zoneID, err := a.resolveDNSZoneID(pc, orgID, pos[0])
			if err != nil {
				return err
			}
			mut := platform.DNSRecordMutation{
				Type:       strings.ToUpper(pos[1]),
				Host:       pos[2],
				Value:      pos[3],
				TTL:        *ttl,
				Note:       *note,
				UpdateNote: noteSet,
				Force:      *force,
			}
			if *priority >= 0 {
				p := *priority
				mut.Priority = &p
			}
			rec, err := pc.UpsertDNSRecord(a.ctx, zoneID, orgID, mut)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(rec)
			}
			fmt.Fprintf(a.out(), "Upserted %s %s -> %s (id=%s, ttl=%d).\n", rec.Type, rec.Host, rec.Value, rec.ID, rec.TTL)
			return nil
		},
		"rm": func(args []string) error {
			fs := a.flags("dns rm")
			org := fs.String("org", "", "org ID override")
			force := fs.Bool("force", false, "force delete on a locked binding record")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 2 {
				return usagef("dns rm takes ZONE RECORD_ID")
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			orgID := or(*org, pt.orgID)
			zoneID, err := a.resolveDNSZoneID(pc, orgID, pos[0])
			if err != nil {
				return err
			}
			if err := pc.DeleteDNSRecord(a.ctx, zoneID, pos[1], orgID, *force); err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{"deleted": true, "zone_id": zoneID, "record_id": pos[1]})
			}
			fmt.Fprintf(a.out(), "Deleted DNS record %s from zone %s.\n", pos[1], zoneID)
			return nil
		},
	})
}

func (a *app) resolveDNSZoneID(pc *platform.Client, orgID, zoneRef string) (string, error) {
	if !strings.Contains(zoneRef, ".") {
		return zoneRef, nil
	}
	zones, err := pc.ListDNSZones(a.ctx, orgID)
	if err != nil {
		return "", err
	}
	want := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(zoneRef)), ".")
	for _, z := range zones {
		if z.ID == zoneRef || strings.TrimSuffix(strings.ToLower(z.Name), ".") == want {
			return z.ID, nil
		}
	}
	return "", exitWith(exitNotFound, "no DNS zone %q found", zoneRef)
}

func (a *app) serviceActionSub(serviceType string, args []string) error {
	cmdName := serviceType
	switch serviceType {
	case "secrets":
		cmdName = "vault"
	case "messaging":
		cmdName = "messages"
	}
	fs := a.flags(cmdName + " action")
	svc := fs.String("service", "", cmdName+" service ID or name")
	data := fs.String("data", "", "JSON object payload for the action")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usagef("%s action takes an action name", cmdName)
	}
	payload, err := parseJSONObject(*data)
	if err != nil {
		return err
	}
	return a.invokeAndPrintAction(serviceType, *svc, pos[0], payload)
}

func parseSecretPathKey(cmd string, pos []string, keyFlag string) (string, string, error) {
	switch {
	case len(pos) == 2 && keyFlag == "":
		return pos[0], pos[1], nil
	case len(pos) == 1 && keyFlag != "":
		return pos[0], keyFlag, nil
	default:
		return "", "", usagef("%s takes PATH KEY (or PATH --key KEY)", cmd)
	}
}

func parseSecondsDuration(raw string) (int, error) {
	s := strings.TrimSpace(raw)
	if n, err := strconv.Atoi(s); err == nil {
		if n <= 0 {
			return 0, fmt.Errorf("must be > 0 seconds")
		}
		return n, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("invalid duration %q (use seconds like 300 or a duration like 5m)", raw)
	}
	if d <= 0 || d%time.Second != 0 {
		return 0, fmt.Errorf("must be a positive whole number of seconds (%q)", raw)
	}
	return int(d / time.Second), nil
}

func defaultCDCSlotName(sinkKind string, tables []string, targetID string) string {
	prefix := "impulse_" + sinkKind + "_cdc_"
	raw := ""
	if len(tables) > 0 {
		raw = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(tables[0])), "public.")
	}
	slug := sanitizeCDCSlotSlug(raw)
	if slug == "" {
		slug = sanitizeCDCSlotSlug(strings.ToLower(strings.TrimSpace(targetID)))
	}
	if slug == "" {
		slug = "stream"
	}
	maxSlug := 63 - len(prefix)
	if len(slug) > maxSlug {
		slug = strings.TrimRight(slug[:maxSlug], "_")
		if slug == "" {
			slug = "1"
		}
	}
	return prefix + slug
}

func sanitizeCDCSlotSlug(raw string) string {
	var b strings.Builder
	prevUnderscore := false
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevUnderscore = false
		} else if !prevUnderscore && b.Len() > 0 {
			b.WriteByte('_')
			prevUnderscore = true
		}
	}
	return strings.Trim(b.String(), "_")
}

func normalizeSuppressionKind(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "manual":
		return "manual", nil
	case "bounce", "hard_bounce", "bounced":
		return "bounce", nil
	case "complaint", "complained", "spam":
		return "complaint", nil
	case "unsubscribe", "unsubscribed":
		return "unsubscribe", nil
	case "import":
		return "import", nil
	default:
		return "", usagef("invalid suppression kind %q (expected manual, bounce, complaint, unsubscribe, or import)", raw)
	}
}

func (a *app) runInteractive(bin string, args []string) error {
	cmd := exec.CommandContext(a.ctx, bin, args...)
	cmd.Env = os.Environ()
	cmd.Stdin = a.env.Stdin
	cmd.Stdout = a.env.Stdout
	cmd.Stderr = a.env.Stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return &passthrough{code: exitErr.ExitCode()}
		}
		return err
	}
	return nil
}
