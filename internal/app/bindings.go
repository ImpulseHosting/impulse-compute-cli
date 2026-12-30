package app

import (
	"strings"
)

func (a *app) bindings(args []string) error {
	return a.sub("bindings", args, map[string]func([]string) error{
		"list": func(args []string) error {
			fs := a.flags("bindings list")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			list, err := c.ListBindings(a.ctx)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{"items": orEmpty(list.Items)})
			}
			var rows [][]string
			for _, b := range list.Items {
				envVars := strings.Join(b.EnvNames, ", ")
				rows = append(rows, []string{
					b.Name,
					b.ServiceType,
					or(b.CredentialMode, "-"),
					or(envVars, "-"),
					or(b.Generation, "-"),
				})
			}
			a.table([]string{"NAME", "TYPE", "MODE", "ENV VARS", "GENERATION"}, rows)
			return nil
		},
	})
}
