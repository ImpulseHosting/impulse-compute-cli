package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var validInitServiceRE = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

func (a *app) initCmd(args []string) error {
	fs := a.flags("init")
	template := fs.String("template", "node", "starter template: node, edge, sandbox, or docker")
	name := fs.String("name", "", "service name (defaults to directory basename)")
	dir := fs.String("dir", ".", "target directory to initialize")
	force := fs.Bool("force", false, "overwrite existing impulse.yaml and starter files")

	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 1 {
		return usagef("usage: impulse-compute init [--template node|edge|sandbox|docker] [--name NAME] [--dir PATH] [--force] [DIR]")
	}
	targetDir := *dir
	if len(pos) == 1 {
		targetDir = pos[0]
	}
	absDir, err := filepath.Abs(targetDir)
	if err != nil {
		return err
	}

	svcName := strings.TrimSpace(*name)
	if svcName == "" {
		svcName = sanitizeServiceName(filepath.Base(absDir))
	}
	if !validInitServiceRE.MatchString(svcName) {
		return usagef("service name %q must start with a lowercase letter and contain only lowercase letters, digits, and hyphens (max 40 chars)", svcName)
	}

	tpl := strings.ToLower(strings.TrimSpace(*template))
	files, nextSteps, err := scaffoldTemplate(tpl, svcName)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return err
	}

	if !*force {
		for rel := range files {
			full := filepath.Join(absDir, rel)
			if _, statErr := os.Stat(full); statErr == nil {
				return usagef("%s already exists (pass --force to overwrite)", full)
			}
		}
	}

	written := make([]string, 0, len(files))
	for rel, content := range files {
		full := filepath.Join(absDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			return err
		}
		written = append(written, rel)
	}

	if a.json {
		return a.printJSON(map[string]any{
			"service":  svcName,
			"template": tpl,
			"dir":      absDir,
			"files":    written,
		})
	}

	fmt.Fprintf(a.out(), "Initialized ImpulseCompute %s project %q in %s:\n", tpl, svcName, absDir)
	for _, f := range written {
		fmt.Fprintf(a.out(), "  + %s\n", f)
	}
	fmt.Fprintf(a.out(), "\nNext steps:\n%s", nextSteps)
	return nil
}

func sanitizeServiceName(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-', r == '_', r == ' ', r == '.':
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	for strings.Contains(out, "--") {
		out = strings.ReplaceAll(out, "--", "-")
	}
	if out == "" || out[0] < 'a' || out[0] > 'z' {
		out = "app-" + out
		out = strings.TrimRight(out, "-")
	}
	if len(out) > 40 {
		out = strings.TrimRight(out[:40], "-")
	}
	if out == "" {
		return "my-service"
	}
	return out
}

func scaffoldTemplate(tpl, svcName string) (map[string]string, string, error) {
	switch tpl {
	case "node":
		return map[string]string{
			"impulse.yaml": fmt.Sprintf(`version: 1
services:
  %s:
    kind: web
    builder: node
    port: 8080
    command: node server.mjs
    healthcheck:
      path: /healthz
      interval_seconds: 15
      timeout_seconds: 5
    firewall_policy: allowlist
`, svcName),
			"package.json": fmt.Sprintf(`{
  "name": %q,
  "version": "0.1.0",
  "private": true,
  "type": "module",
  "scripts": {
    "start": "node server.mjs",
    "dev": "node --watch server.mjs"
  }
}
`, svcName),
			"server.mjs": `import http from "node:http";

const port = Number(process.env.PORT || 8080);

http.createServer((req, res) => {
  if (req.url === "/healthz") {
    res.writeHead(200, { "Content-Type": "application/json" });
    res.end(JSON.stringify({ ok: true }));
    return;
  }
  res.writeHead(200, { "Content-Type": "application/json" });
  res.end(JSON.stringify({
    service: process.env.IMPULSE_SERVICE || "node-worker",
    path: req.url,
    runtime: "firecracker-kvm",
  }));
}).listen(port, () => {
  console.log("Listening on port", port);
});
`,
		}, "  impulse-compute dev\n  impulse-compute deploy\n", nil

	case "edge":
		return map[string]string{
			"impulse.yaml": fmt.Sprintf(`version: 1
services:
  %s:
    kind: web
    builder: functions
    port: 8080
    healthcheck:
      path: /
      interval_seconds: 15
      timeout_seconds: 5
    firewall_policy: allowlist
`, svcName),
			"index.ts": `export default {
  async fetch(req: Request): Promise<Response> {
    const url = new URL(req.url);
    return Response.json({
      ok: true,
      path: url.pathname,
      runtime: "edge-runtime",
    });
  },
};
`,
		}, "  impulse-compute deploy\n", nil

	case "sandbox":
		return map[string]string{
			"impulse.yaml": fmt.Sprintf(`version: 1
services:
  %s:
    kind: worker
    builder: node
    command: node agent.mjs
    firewall_policy: allowlist
`, svcName),
			"package.json": fmt.Sprintf(`{
  "name": %q,
  "version": "0.1.0",
  "private": true,
  "type": "module",
  "dependencies": {
    "e2b": "^1.0.0"
  }
}
`, svcName),
			"agent.mjs": `// Drop-in E2B SDK starter targeting ImpulseCompute Firecracker sandboxes.
// Set E2B_DOMAIN=dfw.sbx.impulse.run and E2B_API_KEY=icompk_v1_...
import { Sandbox } from "e2b";

const sbx = await Sandbox.create({ template: "node" });
const out = await sbx.commands.run("node -v && uname -a");
console.log(out.stdout);
await sbx.kill();
`,
		}, "  impulse-compute dev -- node agent.mjs\n  impulse-compute deploy\n", nil

	case "docker":
		return map[string]string{
			"impulse.yaml": fmt.Sprintf(`version: 1
services:
  %s:
    kind: web
    builder: dockerfile
    dockerfile: Dockerfile
    port: 8080
    healthcheck:
      path: /healthz
      interval_seconds: 15
      timeout_seconds: 5
    firewall_policy: allowlist
`, svcName),
			"Dockerfile": `FROM node:24-slim
WORKDIR /app
COPY server.mjs ./
EXPOSE 8080
CMD ["node", "server.mjs"]
`,
			"server.mjs": `import http from "node:http";

http.createServer((req, res) => {
  res.writeHead(200, { "Content-Type": "application/json" });
  res.end(JSON.stringify({ ok: true, builder: "dockerfile", path: req.url }));
}).listen(Number(process.env.PORT || 8080));
`,
		}, "  impulse-compute deploy\n", nil

	default:
		return nil, "", usagef("unknown --template %q (expected node, edge, sandbox, or docker)", tpl)
	}
}
