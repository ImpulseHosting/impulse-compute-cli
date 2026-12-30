package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

func TestParseFullManifest(t *testing.T) {
	raw := `
version: 1
project: acme-app
services:
  web:
    root: ./apps/web
    builder: node
    dockerfile: Dockerfile.web
    port: 3000
    command: "npm run start"
    healthcheck:
      path: /healthz
      interval_seconds: 15
      timeout_seconds: 5
    scaling:
      min: 0
      max: 4
    firewall_policy: allowlist
    bindings:
      - db
      - binding: uploads
        access: read_write
        schemas: [public, app]
        prefix: media/
        prefixes: [a/, b/]
        previews: true
    env:
      NODE_ENV: production
      LOG_LEVEL: info
  worker:
    kind: worker
    command: "node worker.js"
    firewall_policy: open
    bindings:
      - db
  nightly:
    kind: cron
    command: "node cleanup.js"
`
	m, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if m.Version != 1 || m.Project != "acme-app" {
		t.Fatalf("unexpected header: %+v", m)
	}
	if got := m.ServiceNames(); !reflect.DeepEqual(got, []string{"nightly", "web", "worker"}) {
		t.Fatalf("ServiceNames = %v", got)
	}
	web := m.Services["web"]
	if web.Kind != "web" || web.ComputeKind() != "http" {
		t.Fatalf("web kind = %q (%q)", web.Kind, web.ComputeKind())
	}
	if web.Root != "./apps/web" || web.Builder != "node" || web.Dockerfile != "Dockerfile.web" {
		t.Fatalf("web build fields = %+v", web)
	}
	if web.Port == nil || *web.Port != 3000 || web.Command != "npm run start" {
		t.Fatalf("web runtime fields = %+v", web)
	}
	if web.HealthCheck == nil || web.HealthCheck.Path != "/healthz" || *web.HealthCheck.IntervalSeconds != 15 || *web.HealthCheck.TimeoutSeconds != 5 {
		t.Fatalf("web healthcheck = %+v", web.HealthCheck)
	}
	if web.Scaling == nil || *web.Scaling.Min != 0 || *web.Scaling.Max != 4 {
		t.Fatalf("web scaling = %+v", web.Scaling)
	}
	if web.FirewallPolicy != "allowlist" {
		t.Fatalf("web firewall_policy = %q", web.FirewallPolicy)
	}
	if web.Env["NODE_ENV"] != "production" || web.Env["LOG_LEVEL"] != "info" {
		t.Fatalf("web env = %+v", web.Env)
	}
	if len(web.Bindings) != 2 {
		t.Fatalf("web bindings len = %d", len(web.Bindings))
	}
	if web.Bindings[0].Binding != "db" || web.Bindings[0].Access != "" {
		t.Fatalf("shorthand binding = %+v", web.Bindings[0])
	}
	b1 := web.Bindings[1]
	if b1.Binding != "uploads" || b1.Access != "read_write" || b1.Prefix != "media/" ||
		!reflect.DeepEqual(b1.Schemas, []string{"public", "app"}) ||
		!reflect.DeepEqual(b1.Prefixes, []string{"a/", "b/"}) ||
		b1.Previews == nil || !*b1.Previews {
		t.Fatalf("object binding = %+v", b1)
	}

	if m.Services["worker"].ComputeKind() != "worker" {
		t.Fatalf("worker ComputeKind = %q", m.Services["worker"].ComputeKind())
	}
	if m.Services["nightly"].Kind != "cron" || m.Services["nightly"].ComputeKind() != "worker" {
		t.Fatalf("cron kind = %q (%q)", m.Services["nightly"].Kind, m.Services["nightly"].ComputeKind())
	}
}

func TestToBindingRefs(t *testing.T) {
	if got := ToBindingRefs(nil); got != nil {
		t.Fatalf("nil specs should return nil, got %#v", got)
	}
	if got := ToBindingRefs([]BindingSpec{}); got == nil || len(got) != 0 {
		t.Fatalf("empty non-nil specs should return empty non-nil slice, got %#v", got)
	}
	previews := true
	specs := []BindingSpec{
		{Binding: "db"},
		{
			Binding:  "storage",
			Access:   "read_write",
			Schemas:  []string{"public"},
			Prefix:   "assets/",
			Prefixes: []string{"assets/"},
			Previews: &previews,
		},
	}
	refs := ToBindingRefs(specs)
	want := []compute.BindingRef{
		{Binding: "db"},
		{
			Binding:  "storage",
			Access:   compute.Ptr("read_write"),
			Schemas:  []string{"public"},
			Prefix:   compute.Ptr("assets/"),
			Prefixes: []string{"assets/"},
			Previews: compute.Ptr(true),
		},
	}
	if !reflect.DeepEqual(refs, want) {
		t.Fatalf("ToBindingRefs mismatch:\ngot:  %#v\nwant: %#v", refs, want)
	}
}

func TestValidateErrors(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		want string
	}{
		{"empty", "", "empty"},
		{"wrong version", "version: 2\nservices:\n  web: {}\n", "unsupported version 2"},
		{"missing version", "services:\n  web: {}\n", "unsupported version 0"},
		{"no services", "version: 1\n", "at least one service"},
		{"bad service name", "version: 1\nservices:\n  Bad_Name: {}\n", "invalid name"},
		{"bad kind", "version: 1\nservices:\n  web:\n    kind: lambda\n", "invalid kind"},
		{"bad builder", "version: 1\nservices:\n  web:\n    builder: heroku\n", "invalid builder"},
		{"bad port low", "version: 1\nservices:\n  web:\n    port: 0\n", "port 0 out of range"},
		{"bad port high", "version: 1\nservices:\n  web:\n    port: 70000\n", "port 70000 out of range"},
		{"bad firewall", "version: 1\nservices:\n  web:\n    firewall_policy: Bad_Policy!\n", "invalid firewall_policy"},
		{"bad firewall leading dash", "version: 1\nservices:\n  web:\n    firewall_policy: -bad\n", "invalid firewall_policy"},
		{"bad healthcheck path", "version: 1\nservices:\n  web:\n    healthcheck:\n      path: health\n", "must start with '/'"},
		{"bad healthcheck interval", "version: 1\nservices:\n  web:\n    healthcheck:\n      interval_seconds: 0\n", "interval_seconds must be > 0"},
		{"bad healthcheck timeout", "version: 1\nservices:\n  web:\n    healthcheck:\n      timeout_seconds: -1\n", "timeout_seconds must be > 0"},
		{"healthcheck timeout > interval", "version: 1\nservices:\n  web:\n    healthcheck:\n      interval_seconds: 5\n      timeout_seconds: 10\n", "must be <= interval_seconds"},
		{"service name > 40 chars", "version: 1\nservices:\n  " + strings.Repeat("a", 41) + ": {}\n", "invalid name"},
		{"multi-document yaml", "version: 1\nservices:\n  web: {}\n---\nversion: 1\nservices:\n  api: {}\n", "multiple YAML documents"},
		{"empty schema entry", "version: 1\nservices:\n  web:\n    bindings:\n      - binding: db\n        schemas: [\" \"]\n", "schemas entries must not be empty"},
		{"empty prefix entry", "version: 1\nservices:\n  web:\n    bindings:\n      - binding: storage\n        prefixes: [\"\"]\n", "prefixes entries must not be empty"},
		{"bad scaling min", "version: 1\nservices:\n  web:\n    scaling:\n      min: -1\n", "scaling.min must be >= 0"},
		{"bad scaling max", "version: 1\nservices:\n  web:\n    scaling:\n      max: 0\n", "scaling.max must be >= 1"},
		{"scaling min > max", "version: 1\nservices:\n  web:\n    scaling:\n      min: 5\n      max: 2\n", "cannot exceed"},
		{"empty binding name", "version: 1\nservices:\n  web:\n    bindings:\n      - \"\"\n", "must not be empty"},
		{"duplicate binding", "version: 1\nservices:\n  web:\n    bindings:\n      - db\n      - binding: db\n", "duplicate binding"},
		{"bad binding access", "version: 1\nservices:\n  web:\n    bindings:\n      - binding: db\n        access: admin\n", "invalid access"},
		{"unknown top-level field", "version: 1\nfoo: bar\nservices:\n  web: {}\n", "field foo not found"},
		{"unknown binding field", "version: 1\nservices:\n  web:\n    bindings:\n      - binding: db\n        typo: true\n", "unknown binding field"},
		{"non-string shorthand", "version: 1\nservices:\n  web:\n    bindings:\n      - 123\n", "must be a string"},
		{"empty env key", "version: 1\nservices:\n  web:\n    env:\n      \"\": value\n", "env key must not be empty"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.yaml))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Parse(%s): err = %v, want substring %q", tc.name, err, tc.want)
			}
		})
	}
	if err := Validate(nil); err == nil {
		t.Fatal("Validate(nil) should fail")
	}
}

func TestDiscoverAndParseFile(t *testing.T) {
	dir := t.TempDir()
	got, err := Discover(dir)
	if err != nil || got != "" {
		t.Fatalf("empty dir: got=%q err=%v", got, err)
	}

	yml := filepath.Join(dir, "impulse.yml")
	if err := os.WriteFile(yml, []byte("version: 1\nservices:\n  api: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = Discover(dir)
	if err != nil || got != yml {
		t.Fatalf("yml only: got=%q want=%q err=%v", got, yml, err)
	}

	yamlPath := filepath.Join(dir, "impulse.yaml")
	if err := os.WriteFile(yamlPath, []byte("version: 1\nservices:\n  web: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = Discover(dir)
	if err != nil || got != yamlPath {
		t.Fatalf("yaml takes precedence over yml: got=%q want=%q err=%v", got, yamlPath, err)
	}

	m, err := ParseFile(got)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	if _, ok := m.Services["web"]; !ok {
		t.Fatalf("expected web service in %+v", m.Services)
	}
}

func TestParseAccessAliasNormalizationAndBuilders(t *testing.T) {
	raw := `
version: 1
services:
  web:
    builder: buildpacks
    scaling:
      min: 1
    bindings:
      - binding: ro-legacy
        access: readonly
      - binding: rw-legacy
        access: readwrite
      - binding: ro-canonical
        access: read_only
      - binding: rw-canonical
        access: read_write
`
	m, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	web := m.Services["web"]
	if web.Builder != "buildpacks" {
		t.Fatalf("builder = %q, want buildpacks", web.Builder)
	}
	if web.Scaling == nil || web.Scaling.Min == nil || *web.Scaling.Min != 1 || web.Scaling.Max != nil {
		t.Fatalf("scaling = %+v, want {min:1, max:nil}", web.Scaling)
	}
	wantAccess := []string{"read_only", "read_write", "read_only", "read_write"}
	for i, want := range wantAccess {
		if web.Bindings[i].Access != want {
			t.Fatalf("bindings[%d].Access = %q, want %q", i, web.Bindings[i].Access, want)
		}
	}

	// Direct Validate also canonicalizes legacy access aliases.
	direct := &Manifest{
		Version: 1,
		Services: map[string]ServiceSpec{
			strings.Repeat("a", 40): {
				Bindings: []BindingSpec{
					{Binding: "a", Access: "readonly"},
					{Binding: "b", Access: "readwrite"},
				},
			},
		},
	}
	if err := Validate(direct); err != nil {
		t.Fatalf("Validate(direct): %v", err)
	}
	got := direct.Services[strings.Repeat("a", 40)].Bindings
	if got[0].Access != "read_only" || got[1].Access != "read_write" {
		t.Fatalf("Validate did not canonicalize legacy access aliases: %+v", got)
	}

	for _, builder := range []string{"", "auto", "node", "deno", "dockerfile", "buildpacks", "binary", "functions"} {
		doc := "version: 1\nservices:\n  web:\n"
		if builder != "" {
			doc += "    builder: " + builder + "\n"
		}
		if _, err := Parse([]byte(doc)); err != nil {
			t.Fatalf("Parse builder %q failed: %v", builder, err)
		}
	}
}

func TestParseDocsAndDashboardExamples(t *testing.T) {
	cases := []struct {
		name string
		yaml string
	}{
		{
			name: "docs/getting-started/connect.mdx",
			yaml: `version: 1
project: my-app

services:
  web:
    kind: web
    builder: auto
    port: 3000
    healthcheck:
      path: /health
    scaling:
      min: 1
      max: 4
    firewall_policy: allowlist
    bindings:
      - main-db
      - binding: files-storage
        prefix: uploads/
      - app-cache
      - app-auth
    env:
      NODE_ENV: production
`,
		},
		{
			name: "docs/services/compute/overview.mdx",
			yaml: `version: 1
project: my-app

services:
  web:
    kind: web
    builder: auto
    port: 3000
    healthcheck:
      path: /health
    firewall_policy: allowlist
    bindings:
      - main-db
      - binding: files-storage
        prefix: uploads/
      - app-cache
      - app-auth
    env:
      NODE_ENV: production
`,
		},
		{
			name: "ProjectDashboard::buildImpulseYaml multi-service",
			yaml: `version: 1
project: shop-backend-prod
services:
  web:
    kind: web
    bindings:
      - db
      - storage
      - cache
      - auth
      - search
      - realtime
      - secrets
      - messaging
`,
		},
		{
			name: "ProjectDashboard::buildImpulseYaml empty bindings",
			yaml: `version: 1
project: starter-app
services:
  web:
    kind: web
`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, err := Parse([]byte(tc.yaml))
			if err != nil {
				t.Fatalf("Parse(%s): %v", tc.name, err)
			}
			if _, ok := m.Services["web"]; !ok {
				t.Fatalf("missing web service in %s", tc.name)
			}
		})
	}
}

func TestEnvironmentsParseAndResolve(t *testing.T) {
	raw := `
version: 1
project: acme-app
services:
  web:
    kind: web
    builder: node
    port: 3000
    command: "node server.js"
    healthcheck:
      path: /health
      interval_seconds: 15
      timeout_seconds: 5
    scaling:
      min: 2
      max: 8
    firewall_policy: allowlist
    bindings:
      - db
      - binding: media
        prefix: uploads/
    env:
      NODE_ENV: production
      LOG_LEVEL: warn
      SHARED_KEY: base-val
      SERVICE_ONLY: svc-val
  worker:
    kind: worker
    command: "node worker.js"
    env:
      LOG_LEVEL: info
      SHARED_KEY: worker-base
environments:
  production:
    branch: main
    isolation: dedicated
    env:
      APP_TIER: prod
  staging:
    branch: staging
    isolation: lightweight
    database:
      branch_from: production
      ttl_hours: 168
    env:
      NODE_ENV: staging
      LOG_LEVEL: debug
      SHARED_KEY: slot-val
    services:
      web:
        port: 3001
        command: "node server.js --staging"
        firewall_policy: open
        healthcheck:
          path: /healthz
          timeout_seconds: 3
        scaling:
          min: 0
          max: 2
        bindings:
          - db
          - binding: media
            access: readonly
            prefix: stage-uploads/
        env:
          LOG_LEVEL: trace
          SVC_OVERRIDE: yes
  preview:
    isolation: lightweight
    database:
      branch_from: staging
      ttl_hours: 48
    env:
      NODE_ENV: preview
      LOG_LEVEL: debug
    services:
      web:
        scaling:
          min: 0
          max: 1
`
	m, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if got := m.EnvironmentNames(); !reflect.DeepEqual(got, []string{"preview", "production", "staging"}) {
		t.Fatalf("EnvironmentNames = %v", got)
	}
	if m.Environments["staging"].Database == nil || m.Environments["staging"].Database.BranchFrom != "production" || *m.Environments["staging"].Database.TTLHours != 168 {
		t.Fatalf("unexpected staging database spec: %+v", m.Environments["staging"].Database)
	}

	// Resolve exact staging slot and verify deep merge precedence: service <- slot <- slot.service.
	staging, err := m.ResolveEnvironment("staging")
	if err != nil {
		t.Fatalf("ResolveEnvironment(staging) failed: %v", err)
	}
	web := staging.Services["web"]
	if web.Port == nil || *web.Port != 3001 {
		t.Fatalf("staging web port = %v, want 3001", web.Port)
	}
	if web.Command != "node server.js --staging" {
		t.Fatalf("staging web command = %q", web.Command)
	}
	if web.FirewallPolicy != "open" {
		t.Fatalf("staging web firewall_policy = %q", web.FirewallPolicy)
	}
	if web.HealthCheck == nil || web.HealthCheck.Path != "/healthz" || *web.HealthCheck.IntervalSeconds != 15 || *web.HealthCheck.TimeoutSeconds != 3 {
		t.Fatalf("staging web healthcheck = %+v", web.HealthCheck)
	}
	if web.Scaling == nil || *web.Scaling.Min != 0 || *web.Scaling.Max != 2 {
		t.Fatalf("staging web scaling = %+v", web.Scaling)
	}
	if len(web.Bindings) != 2 || web.Bindings[1].Access != "read_only" || web.Bindings[1].Prefix != "stage-uploads/" {
		t.Fatalf("staging web bindings = %+v", web.Bindings)
	}
	wantWebEnv := map[string]string{
		"NODE_ENV":     "staging",
		"LOG_LEVEL":    "trace",
		"SHARED_KEY":   "slot-val",
		"SERVICE_ONLY": "svc-val",
		"SVC_OVERRIDE": "yes",
	}
	if !reflect.DeepEqual(web.Env, wantWebEnv) {
		t.Fatalf("staging web env:\ngot:  %#v\nwant: %#v", web.Env, wantWebEnv)
	}
	// Worker gets slot-level env overrides without needing a per-service override entry.
	worker := staging.Services["worker"]
	if worker.Env["NODE_ENV"] != "staging" || worker.Env["LOG_LEVEL"] != "debug" || worker.Env["SHARED_KEY"] != "slot-val" {
		t.Fatalf("staging worker env = %#v", worker.Env)
	}

	// Original manifest must NOT have been mutated.
	if *m.Services["web"].Port != 3000 || m.Services["web"].Env["LOG_LEVEL"] != "warn" || *m.Services["web"].Scaling.Min != 2 {
		t.Fatalf("base manifest mutated: %+v", m.Services["web"])
	}

	// pr-42 falls back to m.Environments["preview"].
	pr42, err := m.ResolveEnvironment("pr-42")
	if err != nil {
		t.Fatalf("ResolveEnvironment(pr-42) failed: %v", err)
	}
	prWeb := pr42.Services["web"]
	if prWeb.Env["NODE_ENV"] != "preview" || prWeb.Env["LOG_LEVEL"] != "debug" {
		t.Fatalf("pr-42 web env = %#v", prWeb.Env)
	}
	if prWeb.Scaling == nil || *prWeb.Scaling.Min != 0 || *prWeb.Scaling.Max != 1 {
		t.Fatalf("pr-42 web scaling = %+v", prWeb.Scaling)
	}

	// An unconfigured valid slot (e.g. dev) resolves cleanly to a clone of base services.
	dev, err := m.ResolveEnvironment("dev")
	if err != nil {
		t.Fatalf("ResolveEnvironment(dev) failed: %v", err)
	}
	if dev.Services["web"].Env["NODE_ENV"] != "production" || *dev.Services["web"].Port != 3000 {
		t.Fatalf("dev fallback web = %+v", dev.Services["web"])
	}
}

func TestEnvironmentsValidationAndResolveErrors(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		want string
	}{
		{
			name: "invalid slot slug uppercase",
			yaml: "version: 1\nservices:\n  web: {}\nenvironments:\n  Prod: {}\n",
			want: "invalid slot slug",
		},
		{
			name: "invalid slot slug too long",
			yaml: "version: 1\nservices:\n  web: {}\nenvironments:\n  " + strings.Repeat("a", 33) + ": {}\n",
			want: "invalid slot slug",
		},
		{
			name: "invalid isolation",
			yaml: "version: 1\nservices:\n  web: {}\nenvironments:\n  staging:\n    isolation: shared\n",
			want: "invalid isolation",
		},
		{
			name: "invalid ttl_hours",
			yaml: "version: 1\nservices:\n  web: {}\nenvironments:\n  dev:\n    database:\n      branch_from: production\n      ttl_hours: 0\n",
			want: "ttl_hours must be > 0",
		},
		{
			name: "unknown service in override",
			yaml: "version: 1\nservices:\n  web: {}\nenvironments:\n  staging:\n    services:\n      ghost:\n        port: 8080\n",
			want: `unknown service "ghost"`,
		},
		{
			name: "invalid override port",
			yaml: "version: 1\nservices:\n  web: {}\nenvironments:\n  staging:\n    services:\n      web:\n        port: 70000\n",
			want: "port 70000 out of range",
		},
		{
			name: "invalid override firewall_policy",
			yaml: "version: 1\nservices:\n  web: {}\nenvironments:\n  staging:\n    services:\n      web:\n        firewall_policy: Bad_Policy!\n",
			want: "invalid firewall_policy",
		},
		{
			name: "production database branch forbidden",
			yaml: "version: 1\nservices:\n  web: {}\nenvironments:\n  production:\n    database:\n      branch_from: staging\n",
			want: "database branching is not allowed on production",
		},
		{
			name: "self-referential database branch_from forbidden",
			yaml: "version: 1\nservices:\n  web: {}\nenvironments:\n  staging:\n    database:\n      branch_from: staging\n",
			want: "cannot reference itself",
		},
		{
			name: "invalid override scaling",
			yaml: "version: 1\nservices:\n  web: {}\nenvironments:\n  staging:\n    services:\n      web:\n        scaling:\n          min: 3\n          max: 1\n",
			want: "cannot exceed",
		},
		{
			name: "empty slot env key",
			yaml: "version: 1\nservices:\n  web: {}\nenvironments:\n  staging:\n    env:\n      \"\": bad\n",
			want: "env key must not be empty",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.yaml))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Parse(%s): err = %v, want %q", tc.name, err, tc.want)
			}
		})
	}

	// ResolveEnvironment rejects invalid slot slugs and post-merge invalid scaling.
	minTwo := int64(2)
	maxFour := int64(4)
	maxOne := int64(1)
	m := &Manifest{
		Version: 1,
		Services: map[string]ServiceSpec{
			"web": {
				Kind:    "web",
				Scaling: &ScalingSpec{Min: &minTwo, Max: &maxFour},
			},
		},
		Environments: map[string]EnvironmentSpec{
			"dev": {
				Services: map[string]ServiceOverrideSpec{
					"web": {Scaling: &ScalingSpec{Max: &maxOne}},
				},
			},
		},
	}
	if _, err := m.ResolveEnvironment(""); err == nil || !strings.Contains(err.Error(), "invalid slot slug") {
		t.Fatalf("empty slot err = %v", err)
	}
	if _, err := m.ResolveEnvironment("BAD_SLOT"); err == nil || !strings.Contains(err.Error(), "invalid slot slug") {
		t.Fatalf("bad slot err = %v", err)
	}
	if _, err := m.ResolveEnvironment("dev"); err == nil || !strings.Contains(err.Error(), "cannot exceed") {
		t.Fatalf("post-merge invalid scaling err = %v", err)
	}

	// Manually constructed manifest with unknown service override rejected by ResolveEnvironment.
	bad := &Manifest{
		Version:  1,
		Services: map[string]ServiceSpec{"web": {Kind: "web"}},
		Environments: map[string]EnvironmentSpec{
			"dev": {Services: map[string]ServiceOverrideSpec{"unknown": {Command: "echo hi"}}},
		},
	}
	if _, err := bad.ResolveEnvironment("dev"); err == nil || !strings.Contains(err.Error(), `unknown service "unknown"`) {
		t.Fatalf("unknown service override err = %v", err)
	}
}

func TestFirewallPoliciesAndJSONTags(t *testing.T) {
	for _, fp := range []string{"allowlist", "open", "none", "egress-payments", "strict-1"} {
		doc := "version: 1\nservices:\n  web:\n    firewall_policy: " + fp + "\n"
		if _, err := Parse([]byte(doc)); err != nil {
			t.Fatalf("firewall_policy %q should be valid, got %v", fp, err)
		}
	}

	raw := `
version: 1
project: shop
services:
  web:
    kind: web
    port: 3000
    firewall_policy: custom-egress
    healthcheck:
      path: /health
      interval_seconds: 15
      timeout_seconds: 5
    scaling:
      min: 1
      max: 4
    bindings:
      - binding: media
        access: read_write
        prefix: uploads/
        previews: true
`
	m, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	js := string(b)
	for _, want := range []string{`"firewall_policy":"custom-egress"`, `"interval_seconds":15`, `"timeout_seconds":5`, `"min":1`, `"max":4`, `"binding":"media"`, `"prefix":"uploads/"`} {
		if !strings.Contains(js, want) {
			t.Fatalf("manifest JSON missing %s:\n%s", want, js)
		}
	}
	for _, bad := range []string{`"FirewallPolicy"`, `"IntervalSeconds"`, `"HealthCheck"`, `"Binding"`} {
		if strings.Contains(js, bad) {
			t.Fatalf("manifest JSON leaked untagged PascalCase key %s:\n%s", bad, js)
		}
	}
}
