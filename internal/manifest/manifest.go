// Package manifest loads and validates v1 impulse.yaml manifests.
package manifest

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

// DefaultNames are the filenames checked by Discover, in order.
var DefaultNames = []string{"impulse.yaml", "impulse.yml"}

var (
	serviceNameRE    = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)
	envSlugRE        = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)
	firewallPolicyRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
)

func validFirewallPolicy(v string) bool {
	switch v {
	case "", "allowlist", "open", "none":
		return true
	default:
		return firewallPolicyRE.MatchString(v)
	}
}

// Environment isolation modes.
const (
	IsolationLightweight = "lightweight"
	IsolationDedicated   = "dedicated"
)

// Manifest represents a v1 impulse.yaml configuration file.
type Manifest struct {
	Version      int                        `yaml:"version" json:"version"`
	Project      string                     `yaml:"project,omitempty" json:"project,omitempty"`
	Services     map[string]ServiceSpec     `yaml:"services" json:"services"`
	Environments map[string]EnvironmentSpec `yaml:"environments,omitempty" json:"environments,omitempty"`
}

// EnvironmentSpec defines slot-level deployment overrides in impulse.yaml.
type EnvironmentSpec struct {
	Branch    string                         `yaml:"branch,omitempty" json:"branch,omitempty"`
	Isolation string                         `yaml:"isolation,omitempty" json:"isolation,omitempty"`
	Database  *DatabaseBranchSpec            `yaml:"database,omitempty" json:"database,omitempty"`
	Env       map[string]string              `yaml:"env,omitempty" json:"env,omitempty"`
	Services  map[string]ServiceOverrideSpec `yaml:"services,omitempty" json:"services,omitempty"`
}

// DatabaseBranchSpec configures database branching for an environment slot.
type DatabaseBranchSpec struct {
	BranchFrom string `yaml:"branch_from,omitempty" json:"branch_from,omitempty"`
	TTLHours   *int   `yaml:"ttl_hours,omitempty" json:"ttl_hours,omitempty"`
}

// ServiceOverrideSpec overrides selected service fields for a deployment slot.
type ServiceOverrideSpec struct {
	Scaling        *ScalingSpec      `yaml:"scaling,omitempty" json:"scaling,omitempty"`
	HealthCheck    *HealthCheckSpec  `yaml:"healthcheck,omitempty" json:"healthcheck,omitempty"`
	FirewallPolicy string            `yaml:"firewall_policy,omitempty" json:"firewall_policy,omitempty"`
	Command        string            `yaml:"command,omitempty" json:"command,omitempty"`
	Port           *int64            `yaml:"port,omitempty" json:"port,omitempty"`
	Bindings       []BindingSpec     `yaml:"bindings,omitempty" json:"bindings,omitempty"`
	Env            map[string]string `yaml:"env,omitempty" json:"env,omitempty"`
}

// ValidEnvironmentSlot reports whether slot is a valid environment slot slug
// (^[a-z][a-z0-9-]{0,31}$).
func ValidEnvironmentSlot(slot string) bool {
	return envSlugRE.MatchString(slot)
}

// ServiceSpec declares a single service in impulse.yaml.
type ServiceSpec struct {
	Kind           string            `yaml:"kind,omitempty" json:"kind,omitempty"`
	Root           string            `yaml:"root,omitempty" json:"root,omitempty"`
	Builder        string            `yaml:"builder,omitempty" json:"builder,omitempty"`
	Dockerfile     string            `yaml:"dockerfile,omitempty" json:"dockerfile,omitempty"`
	Port           *int64            `yaml:"port,omitempty" json:"port,omitempty"`
	Command        string            `yaml:"command,omitempty" json:"command,omitempty"`
	HealthCheck    *HealthCheckSpec  `yaml:"healthcheck,omitempty" json:"healthcheck,omitempty"`
	Scaling        *ScalingSpec      `yaml:"scaling,omitempty" json:"scaling,omitempty"`
	FirewallPolicy string            `yaml:"firewall_policy,omitempty" json:"firewall_policy,omitempty"`
	Bindings       []BindingSpec     `yaml:"bindings,omitempty" json:"bindings,omitempty"`
	Env            map[string]string `yaml:"env,omitempty" json:"env,omitempty"`
}

// HealthCheckSpec defines an HTTP health check in impulse.yaml.
type HealthCheckSpec struct {
	Path            string `yaml:"path,omitempty" json:"path,omitempty"`
	IntervalSeconds *int64 `yaml:"interval_seconds,omitempty" json:"interval_seconds,omitempty"`
	TimeoutSeconds  *int64 `yaml:"timeout_seconds,omitempty" json:"timeout_seconds,omitempty"`
}

// ScalingSpec defines service instance scaling bounds in impulse.yaml.
type ScalingSpec struct {
	Min *int64 `yaml:"min,omitempty" json:"min,omitempty"`
	Max *int64 `yaml:"max,omitempty" json:"max,omitempty"`
}

// BindingSpec declares a binding reference on a service. In YAML it accepts
// either a string shorthand ("- db") or a mapping ("{binding: db, ...}").
type BindingSpec struct {
	Binding  string   `yaml:"binding" json:"binding"`
	Access   string   `yaml:"access,omitempty" json:"access,omitempty"`
	Schemas  []string `yaml:"schemas,omitempty" json:"schemas,omitempty"`
	Prefix   string   `yaml:"prefix,omitempty" json:"prefix,omitempty"`
	Prefixes []string `yaml:"prefixes,omitempty" json:"prefixes,omitempty"`
	Previews *bool    `yaml:"previews,omitempty" json:"previews,omitempty"`
}

var bindingAllowedFields = map[string]bool{
	"binding":  true,
	"access":   true,
	"schemas":  true,
	"prefix":   true,
	"prefixes": true,
	"previews": true,
}

// UnmarshalYAML accepts either a scalar binding name or a binding object.
func (b *BindingSpec) UnmarshalYAML(value *yaml.Node) error {
	if value == nil {
		return errors.New("empty binding entry")
	}
	if value.Kind == yaml.AliasNode && value.Alias != nil {
		value = value.Alias
	}
	switch value.Kind {
	case yaml.ScalarNode:
		if value.ShortTag() != "!!str" {
			return fmt.Errorf("line %d: binding shorthand must be a string", value.Line)
		}
		var name string
		if err := value.Decode(&name); err != nil {
			return fmt.Errorf("line %d: invalid binding shorthand: %w", value.Line, err)
		}
		*b = BindingSpec{Binding: name}
		return nil
	case yaml.MappingNode:
		seenKeys := make(map[string]bool, len(value.Content)/2)
		for i := 0; i+1 < len(value.Content); i += 2 {
			keyNode := value.Content[i]
			if keyNode.Kind != yaml.ScalarNode || keyNode.ShortTag() != "!!str" {
				return fmt.Errorf("line %d: binding field name must be a string", keyNode.Line)
			}
			key := keyNode.Value
			if !bindingAllowedFields[key] {
				return fmt.Errorf("line %d: unknown binding field %q", keyNode.Line, key)
			}
			if seenKeys[key] {
				return fmt.Errorf("line %d: duplicate binding field %q", keyNode.Line, key)
			}
			seenKeys[key] = true
		}
		type rawBinding BindingSpec
		var raw rawBinding
		if err := value.Decode(&raw); err != nil {
			return fmt.Errorf("line %d: invalid binding object: %w", value.Line, err)
		}
		*b = BindingSpec(raw)
		b.Access = normalizeBindingAccess(b.Access)
		return nil
	default:
		return fmt.Errorf("line %d: binding entry must be a string or object", value.Line)
	}
}

func normalizeBindingAccess(access string) string {
	switch access {
	case "readonly":
		return "read_only"
	case "readwrite":
		return "read_write"
	default:
		return access
	}
}

// EffectiveKind returns the service's manifest kind, defaulting to "web".
func (s ServiceSpec) EffectiveKind() string {
	if s.Kind == "" {
		return "web"
	}
	return s.Kind
}

// ComputeKind translates the manifest kind into the Compute API's service kind.
func (s ServiceSpec) ComputeKind() string {
	switch s.EffectiveKind() {
	case "worker", "cron":
		return "worker"
	default:
		return "http"
	}
}

// ServiceNames returns the sorted list of service names declared in m.
func (m *Manifest) ServiceNames() []string {
	if m == nil || len(m.Services) == 0 {
		return nil
	}
	names := make([]string, 0, len(m.Services))
	for name := range m.Services {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// EnvironmentNames returns the sorted list of environment slot names declared in m.
func (m *Manifest) EnvironmentNames() []string {
	if m == nil || len(m.Environments) == 0 {
		return nil
	}
	names := make([]string, 0, len(m.Environments))
	for name := range m.Environments {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// EnvironmentSpecFor returns the EnvironmentSpec matching slot, falling back to
// the "preview" spec for pr-* slots when no exact match exists.
func (m *Manifest) EnvironmentSpecFor(slot string) (EnvironmentSpec, bool) {
	if m == nil || len(m.Environments) == 0 {
		return EnvironmentSpec{}, false
	}
	if spec, ok := m.Environments[slot]; ok {
		return spec, true
	}
	if strings.HasPrefix(slot, "pr-") {
		if spec, ok := m.Environments["preview"]; ok {
			return spec, true
		}
	}
	return EnvironmentSpec{}, false
}

// ResolveEnvironment returns a new validated Manifest with slot overrides applied.
// It validates slot (^[a-z][a-z0-9-]{0,31}$), matches m.Environments[slot] or falls
// back to m.Environments["preview"] for pr-* slots, deep-merges env with precedence
// service <- slot <- slot.service, merges service overrides, rejects unknown service
// names in overrides, and calls Validate on the resulting manifest without mutating m.
func (m *Manifest) ResolveEnvironment(slot string) (*Manifest, error) {
	if m == nil {
		return nil, errors.New("manifest is nil")
	}
	if !ValidEnvironmentSlot(slot) {
		return nil, fmt.Errorf("environment %q: invalid slot slug (must match %s)", slot, envSlugRE.String())
	}

	resolved := m.clone()
	if envSpec, ok := m.EnvironmentSpecFor(slot); ok {
		for _, svcName := range sortedOverrideKeys(envSpec.Services) {
			if _, exists := resolved.Services[svcName]; !exists {
				return nil, fmt.Errorf("environment %q: override references unknown service %q", slot, svcName)
			}
		}
		for _, svcName := range resolved.ServiceNames() {
			svc := resolved.Services[svcName]
			ov, hasOv := envSpec.Services[svcName]

			// Deep-merge env: service <- slot <- slot.service.
			if len(svc.Env) > 0 || len(envSpec.Env) > 0 || (hasOv && len(ov.Env) > 0) {
				mergedEnv := make(map[string]string, len(svc.Env)+len(envSpec.Env)+len(ov.Env))
				for k, v := range svc.Env {
					mergedEnv[k] = v
				}
				for k, v := range envSpec.Env {
					mergedEnv[k] = v
				}
				if hasOv {
					for k, v := range ov.Env {
						mergedEnv[k] = v
					}
				}
				svc.Env = mergedEnv
			}

			if hasOv {
				if ov.Port != nil {
					p := *ov.Port
					svc.Port = &p
				}
				if ov.Command != "" {
					svc.Command = ov.Command
				}
				if ov.FirewallPolicy != "" {
					svc.FirewallPolicy = ov.FirewallPolicy
				}
				if ov.HealthCheck != nil {
					if svc.HealthCheck == nil {
						svc.HealthCheck = &HealthCheckSpec{}
					}
					if ov.HealthCheck.Path != "" {
						svc.HealthCheck.Path = ov.HealthCheck.Path
					}
					if ov.HealthCheck.IntervalSeconds != nil {
						v := *ov.HealthCheck.IntervalSeconds
						svc.HealthCheck.IntervalSeconds = &v
					}
					if ov.HealthCheck.TimeoutSeconds != nil {
						v := *ov.HealthCheck.TimeoutSeconds
						svc.HealthCheck.TimeoutSeconds = &v
					}
				}
				if ov.Scaling != nil {
					if svc.Scaling == nil {
						svc.Scaling = &ScalingSpec{}
					}
					if ov.Scaling.Min != nil {
						v := *ov.Scaling.Min
						svc.Scaling.Min = &v
					}
					if ov.Scaling.Max != nil {
						v := *ov.Scaling.Max
						svc.Scaling.Max = &v
					}
				}
				if ov.Bindings != nil {
					svc.Bindings = cloneBindings(ov.Bindings)
				}
			}

			resolved.Services[svcName] = svc
		}
	}

	if err := Validate(resolved); err != nil {
		return nil, err
	}
	return resolved, nil
}

func (m *Manifest) clone() *Manifest {
	out := &Manifest{
		Version: m.Version,
		Project: m.Project,
	}
	if m.Services != nil {
		out.Services = make(map[string]ServiceSpec, len(m.Services))
		for k, s := range m.Services {
			out.Services[k] = cloneServiceSpec(s)
		}
	}
	if m.Environments != nil {
		out.Environments = make(map[string]EnvironmentSpec, len(m.Environments))
		for k, e := range m.Environments {
			out.Environments[k] = cloneEnvironmentSpec(e)
		}
	}
	return out
}

func cloneServiceSpec(s ServiceSpec) ServiceSpec {
	out := s
	out.Port = cloneInt64Ptr(s.Port)
	out.HealthCheck = cloneHealthCheck(s.HealthCheck)
	out.Scaling = cloneScaling(s.Scaling)
	out.Bindings = cloneBindings(s.Bindings)
	out.Env = cloneStringMap(s.Env)
	return out
}

func cloneEnvironmentSpec(e EnvironmentSpec) EnvironmentSpec {
	out := EnvironmentSpec{
		Branch:    e.Branch,
		Isolation: e.Isolation,
		Env:       cloneStringMap(e.Env),
	}
	if e.Database != nil {
		db := DatabaseBranchSpec{BranchFrom: e.Database.BranchFrom}
		if e.Database.TTLHours != nil {
			v := *e.Database.TTLHours
			db.TTLHours = &v
		}
		out.Database = &db
	}
	if e.Services != nil {
		out.Services = make(map[string]ServiceOverrideSpec, len(e.Services))
		for k, ov := range e.Services {
			out.Services[k] = ServiceOverrideSpec{
				Scaling:        cloneScaling(ov.Scaling),
				HealthCheck:    cloneHealthCheck(ov.HealthCheck),
				FirewallPolicy: ov.FirewallPolicy,
				Command:        ov.Command,
				Port:           cloneInt64Ptr(ov.Port),
				Bindings:       cloneBindings(ov.Bindings),
				Env:            cloneStringMap(ov.Env),
			}
		}
	}
	return out
}

func cloneInt64Ptr(p *int64) *int64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneHealthCheck(hc *HealthCheckSpec) *HealthCheckSpec {
	if hc == nil {
		return nil
	}
	return &HealthCheckSpec{
		Path:            hc.Path,
		IntervalSeconds: cloneInt64Ptr(hc.IntervalSeconds),
		TimeoutSeconds:  cloneInt64Ptr(hc.TimeoutSeconds),
	}
}

func cloneScaling(sc *ScalingSpec) *ScalingSpec {
	if sc == nil {
		return nil
	}
	return &ScalingSpec{
		Min: cloneInt64Ptr(sc.Min),
		Max: cloneInt64Ptr(sc.Max),
	}
}

func cloneBindings(in []BindingSpec) []BindingSpec {
	if in == nil {
		return nil
	}
	out := make([]BindingSpec, len(in))
	for i, b := range in {
		cp := b
		cp.Schemas = slices.Clone(b.Schemas)
		cp.Prefixes = slices.Clone(b.Prefixes)
		if b.Previews != nil {
			v := *b.Previews
			cp.Previews = &v
		}
		out[i] = cp
	}
	return out
}

func cloneStringMap(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func sortedOverrideKeys(m map[string]ServiceOverrideSpec) []string {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Discover looks for impulse.yaml or impulse.yml directly inside dir.
// It returns ("", nil) if neither file exists.
func Discover(dir string) (string, error) {
	if dir == "" {
		dir = "."
	}
	for _, name := range DefaultNames {
		p := filepath.Join(dir, name)
		st, err := os.Stat(p)
		if err == nil {
			if !st.IsDir() {
				return p, nil
			}
			continue
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	return "", nil
}

// Parse decodes and validates a v1 impulse.yaml document from data.
func Parse(data []byte) (*Manifest, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, fmt.Errorf("impulse.yaml is empty (expected version: 1)")
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("impulse.yaml is empty (expected version: 1)")
		}
		return nil, fmt.Errorf("parse impulse.yaml: %w", err)
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("multiple YAML documents are not supported")
		}
		return nil, fmt.Errorf("trailing yaml content: %w", err)
	}
	for name, spec := range m.Services {
		if spec.Kind == "" {
			spec.Kind = "web"
			m.Services[name] = spec
		}
	}
	if err := Validate(&m); err != nil {
		return nil, err
	}
	return &m, nil
}

// ParseFile reads, decodes, and validates a v1 impulse.yaml file from disk.
func ParseFile(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return m, nil
}

// Validate checks a Manifest against the v1 impulse.yaml contract.
func Validate(m *Manifest) error {
	if m == nil {
		return errors.New("manifest is nil")
	}
	if m.Version != 1 {
		return fmt.Errorf("unsupported version %d (expected 1)", m.Version)
	}
	if len(m.Services) == 0 {
		return errors.New("services must define at least one service")
	}
	for _, name := range m.ServiceNames() {
		if !serviceNameRE.MatchString(name) {
			return fmt.Errorf("service %q: invalid name (must match %s)", name, serviceNameRE.String())
		}
		spec := m.Services[name]
		switch spec.EffectiveKind() {
		case "web", "worker", "cron":
		default:
			return fmt.Errorf("service %q: invalid kind %q (expected web, worker, or cron)", name, spec.Kind)
		}
		switch spec.Builder {
		case "", "auto", "node", "deno", "dockerfile", "buildpacks", "binary", "functions":
		default:
			return fmt.Errorf("service %q: invalid builder %q", name, spec.Builder)
		}
		if spec.Port != nil && (*spec.Port < 1 || *spec.Port > 65535) {
			return fmt.Errorf("service %q: port %d out of range (1-65535)", name, *spec.Port)
		}
		if !validFirewallPolicy(spec.FirewallPolicy) {
			return fmt.Errorf("service %q: invalid firewall_policy %q (expected allowlist, open, none, or a valid policy slug matching %s)", name, spec.FirewallPolicy, firewallPolicyRE.String())
		}
		if hc := spec.HealthCheck; hc != nil {
			if hc.Path != "" && !strings.HasPrefix(hc.Path, "/") {
				return fmt.Errorf("service %q: healthcheck.path %q must start with '/'", name, hc.Path)
			}
			if hc.IntervalSeconds != nil && *hc.IntervalSeconds <= 0 {
				return fmt.Errorf("service %q: healthcheck.interval_seconds must be > 0", name)
			}
			if hc.TimeoutSeconds != nil && *hc.TimeoutSeconds <= 0 {
				return fmt.Errorf("service %q: healthcheck.timeout_seconds must be > 0", name)
			}
			if hc.IntervalSeconds != nil && hc.TimeoutSeconds != nil && *hc.TimeoutSeconds > *hc.IntervalSeconds {
				return fmt.Errorf("service %q: healthcheck.timeout_seconds (%d) must be <= interval_seconds (%d)", name, *hc.TimeoutSeconds, *hc.IntervalSeconds)
			}
		}
		if sc := spec.Scaling; sc != nil {
			if sc.Min != nil && *sc.Min < 0 {
				return fmt.Errorf("service %q: scaling.min must be >= 0", name)
			}
			if sc.Max != nil && *sc.Max < 1 {
				return fmt.Errorf("service %q: scaling.max must be >= 1", name)
			}
			if sc.Min != nil && sc.Max != nil && *sc.Min > *sc.Max {
				return fmt.Errorf("service %q: scaling.min (%d) cannot exceed scaling.max (%d)", name, *sc.Min, *sc.Max)
			}
		}
		seenBindings := make(map[string]bool, len(spec.Bindings))
		for i := range spec.Bindings {
			spec.Bindings[i].Access = normalizeBindingAccess(spec.Bindings[i].Access)
			b := spec.Bindings[i]
			if b.Binding == "" || strings.TrimSpace(b.Binding) != b.Binding {
				return fmt.Errorf("service %q: bindings[%d].binding must not be empty or have surrounding whitespace", name, i)
			}
			if seenBindings[b.Binding] {
				return fmt.Errorf("service %q: duplicate binding %q", name, b.Binding)
			}
			seenBindings[b.Binding] = true
			switch b.Access {
			case "", "read_write", "read_only":
			default:
				return fmt.Errorf("service %q: binding %q has invalid access %q (expected read_write or read_only)", name, b.Binding, b.Access)
			}
			for _, schema := range b.Schemas {
				if strings.TrimSpace(schema) == "" {
					return fmt.Errorf("service %q: binding %q: schemas entries must not be empty", name, b.Binding)
				}
			}
			for _, prefix := range b.Prefixes {
				if strings.TrimSpace(prefix) == "" {
					return fmt.Errorf("service %q: binding %q: prefixes entries must not be empty", name, b.Binding)
				}
			}
		}
		for k := range spec.Env {
			if strings.TrimSpace(k) == "" {
				return fmt.Errorf("service %q: env key must not be empty", name)
			}
		}
	}
	for _, slot := range m.EnvironmentNames() {
		if !ValidEnvironmentSlot(slot) {
			return fmt.Errorf("environment %q: invalid slot slug (must match %s)", slot, envSlugRE.String())
		}
		envSpec := m.Environments[slot]
		if err := validateEnvironment(slot, envSpec, m.Services); err != nil {
			return err
		}
	}
	return nil
}

func validateEnvironment(slot string, envSpec EnvironmentSpec, services map[string]ServiceSpec) error {
	switch envSpec.Isolation {
	case "", IsolationLightweight, IsolationDedicated:
	default:
		return fmt.Errorf("environment %q: invalid isolation %q (expected lightweight or dedicated)", slot, envSpec.Isolation)
	}
	if envSpec.Database != nil {
		if slot == "production" {
			return fmt.Errorf("environment %q: database branching is not allowed on production", slot)
		}
		if bf := envSpec.Database.BranchFrom; bf != "" {
			if !envSlugRE.MatchString(bf) {
				return fmt.Errorf("environment %q: database.branch_from %q must match %s", slot, bf, envSlugRE.String())
			}
			if bf == slot {
				return fmt.Errorf("environment %q: database.branch_from cannot reference itself (%q)", slot, slot)
			}
		}
		if envSpec.Database.TTLHours != nil && *envSpec.Database.TTLHours <= 0 {
			return fmt.Errorf("environment %q: database.ttl_hours must be > 0", slot)
		}
	}
	for k := range envSpec.Env {
		if strings.TrimSpace(k) == "" {
			return fmt.Errorf("environment %q: env key must not be empty", slot)
		}
	}
	for _, svcName := range sortedOverrideKeys(envSpec.Services) {
		if _, exists := services[svcName]; !exists {
			return fmt.Errorf("environment %q: override references unknown service %q", slot, svcName)
		}
		ov := envSpec.Services[svcName]
		if err := validateServiceOverride(slot, svcName, ov); err != nil {
			return err
		}
	}
	return nil
}

func validateServiceOverride(slot, svcName string, ov ServiceOverrideSpec) error {
	prefix := fmt.Sprintf("environment %q service %q", slot, svcName)
	if ov.Port != nil && (*ov.Port < 1 || *ov.Port > 65535) {
		return fmt.Errorf("%s: port %d out of range (1-65535)", prefix, *ov.Port)
	}
	if !validFirewallPolicy(ov.FirewallPolicy) {
		return fmt.Errorf("%s: invalid firewall_policy %q (expected allowlist, open, none, or a valid policy slug matching %s)", prefix, ov.FirewallPolicy, firewallPolicyRE.String())
	}
	if hc := ov.HealthCheck; hc != nil {
		if hc.Path != "" && !strings.HasPrefix(hc.Path, "/") {
			return fmt.Errorf("%s: healthcheck.path %q must start with '/'", prefix, hc.Path)
		}
		if hc.IntervalSeconds != nil && *hc.IntervalSeconds <= 0 {
			return fmt.Errorf("%s: healthcheck.interval_seconds must be > 0", prefix)
		}
		if hc.TimeoutSeconds != nil && *hc.TimeoutSeconds <= 0 {
			return fmt.Errorf("%s: healthcheck.timeout_seconds must be > 0", prefix)
		}
		if hc.IntervalSeconds != nil && hc.TimeoutSeconds != nil && *hc.TimeoutSeconds > *hc.IntervalSeconds {
			return fmt.Errorf("%s: healthcheck.timeout_seconds (%d) must be <= interval_seconds (%d)", prefix, *hc.TimeoutSeconds, *hc.IntervalSeconds)
		}
	}
	if sc := ov.Scaling; sc != nil {
		if sc.Min != nil && *sc.Min < 0 {
			return fmt.Errorf("%s: scaling.min must be >= 0", prefix)
		}
		if sc.Max != nil && *sc.Max < 1 {
			return fmt.Errorf("%s: scaling.max must be >= 1", prefix)
		}
		if sc.Min != nil && sc.Max != nil && *sc.Min > *sc.Max {
			return fmt.Errorf("%s: scaling.min (%d) cannot exceed scaling.max (%d)", prefix, *sc.Min, *sc.Max)
		}
	}
	seenBindings := make(map[string]bool, len(ov.Bindings))
	for i := range ov.Bindings {
		ov.Bindings[i].Access = normalizeBindingAccess(ov.Bindings[i].Access)
		b := ov.Bindings[i]
		if b.Binding == "" || strings.TrimSpace(b.Binding) != b.Binding {
			return fmt.Errorf("%s: bindings[%d].binding must not be empty or have surrounding whitespace", prefix, i)
		}
		if seenBindings[b.Binding] {
			return fmt.Errorf("%s: duplicate binding %q", prefix, b.Binding)
		}
		seenBindings[b.Binding] = true
		switch b.Access {
		case "", "read_write", "read_only":
		default:
			return fmt.Errorf("%s: binding %q has invalid access %q (expected read_write or read_only)", prefix, b.Binding, b.Access)
		}
		for _, schema := range b.Schemas {
			if strings.TrimSpace(schema) == "" {
				return fmt.Errorf("%s: binding %q: schemas entries must not be empty", prefix, b.Binding)
			}
		}
		for _, pfx := range b.Prefixes {
			if strings.TrimSpace(pfx) == "" {
				return fmt.Errorf("%s: binding %q: prefixes entries must not be empty", prefix, b.Binding)
			}
		}
	}
	for k := range ov.Env {
		if strings.TrimSpace(k) == "" {
			return fmt.Errorf("%s: env key must not be empty", prefix)
		}
	}
	return nil
}

// ToBindingRefs converts manifest binding specs into Compute API BindingRefs.
func ToBindingRefs(specs []BindingSpec) []compute.BindingRef {
	if specs == nil {
		return nil
	}
	refs := make([]compute.BindingRef, 0, len(specs))
	for _, b := range specs {
		ref := compute.BindingRef{
			Binding: b.Binding,
		}
		if access := normalizeBindingAccess(b.Access); access != "" {
			ref.Access = compute.Ptr(access)
		}
		if len(b.Schemas) > 0 {
			ref.Schemas = slices.Clone(b.Schemas)
		}
		if b.Prefix != "" {
			ref.Prefix = compute.Ptr(b.Prefix)
		}
		if len(b.Prefixes) > 0 {
			ref.Prefixes = slices.Clone(b.Prefixes)
		}
		if b.Previews != nil {
			ref.Previews = compute.Ptr(*b.Previews)
		}
		refs = append(refs, ref)
	}
	return refs
}
