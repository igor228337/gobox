package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"gobox/internal/config"
	"gobox/internal/scaffold"
)

const configFile = "gobox.yml"

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

var allModules = []string{
	"database", "redis", "nats", "kafka", "grpc",
	"auth", "swagger", "metrics", "pgbouncer",
	"cors", "csrf",
}

func main() {
	root := &cobra.Command{
		Use:   "gobox",
		Short: "GoBox - modular Go backend framework",
	}

	root.AddCommand(
		newCmd(),
		addCmd(),
		removeCmd(),
		listCmd(),
		setupCmd(),
		versionCmd(),
		serviceCmd(),
	)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show GoBox version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("gobox version %s\n", version)
			fmt.Printf("commit: %s\n", commit)
			fmt.Printf("date:   %s\n", date)
		},
	}
}

func newCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "new [project-name]",
		Short: "Create a new GoBox project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			if _, err := os.Stat(name); err == nil {
				return fmt.Errorf("directory %q already exists", name)
			}

			modules, _ := cmd.Flags().GetStringSlice("modules")
			if len(modules) == 0 {
				modules = []string{"database"}
			}
			modules = normalizeModules(modules)

			projectType, _ := cmd.Flags().GetString("type")

			if projectType == "micro" {
				return createMicroProject(name, modules)
			}

			return createMonolithProject(name, modules)
		},
	}
	cmd.Flags().StringSlice("modules", nil, "modules to enable (e.g. --modules=database,redis,metrics)")
	cmd.Flags().String("type", "mono", "project type: mono (monolith) or micro (microservices)")
	return cmd
}

func createMonolithProject(name string, modules []string) error {
	fmt.Printf("Creating project %q with modules: %s\n", name, strings.Join(modules, ", "))

	if err := scaffold.CreateProject(name, modules); err != nil {
		return fmt.Errorf("scaffold: %w", err)
	}

	pf, err := config.LoadProject(filepath.Join(name, configFile))
	if err != nil {
		return err
	}
	if err := scaffold.GenerateCompose(name, pf.Modules); err != nil {
		return err
	}

	if err := scaffold.RunGoModInit(name, name); err != nil {
		return err
	}
	if err := scaffold.BootstrapProject(name); err != nil {
		return err
	}

	fmt.Println("\nProject created successfully!")
	fmt.Printf("\n  cd %s\n", name)
	fmt.Println("  gobox setup")
	fmt.Println("  task infra")
	fmt.Println("  task dev")
	fmt.Println("\nAdd modules:")
	fmt.Println("  gobox add redis")
	fmt.Println("  gobox add auth")
	fmt.Println("  gobox add metrics")
	return nil
}

func createMicroProject(name string, modules []string) error {
	fmt.Printf("Creating microservice workspace %q\n", name)

	if err := scaffold.CreateMicroWorkspace(name, modules); err != nil {
		return fmt.Errorf("scaffold micro: %w", err)
	}
	if err := scaffold.BootstrapProject(name); err != nil {
		return err
	}

	fmt.Println("\nMicroservice workspace created!")
	fmt.Printf("\n  cd %s\n", name)
	fmt.Println("  gobox setup")
	fmt.Println("  task infra")
	fmt.Println("\nAdd services:")
	fmt.Printf("  cd %s && gobox service add user-svc --modules=database,auth\n", name)
	fmt.Printf("  cd %s && gobox service add order-svc --modules=database,nats\n", name)
	return nil
}

func serviceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "service",
		Short: "Manage microservices in a workspace",
	}

	addSvc := &cobra.Command{
		Use:   "add [service-name]",
		Short: "Add a new microservice to the workspace",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			modules, _ := cmd.Flags().GetStringSlice("modules")
			if len(modules) == 0 {
				modules = []string{"database"}
			}
			modules = normalizeModules(modules)

			pf, err := config.LoadProject(configFile)
			if err != nil {
				return fmt.Errorf("not in a GoBox workspace (no gobox.yml found)")
			}

			workspaceName := pf.Name
			svcDir := filepath.Join("services", name)

			if _, err := os.Stat(svcDir); err == nil {
				return fmt.Errorf("service %q already exists", name)
			}

			fmt.Printf("Creating service %q with modules: %s\n", name, strings.Join(modules, ", "))

			modulePath := workspaceName + "/services/" + name
			if err := scaffold.CreateService(svcDir, name, modulePath, modules); err != nil {
				return err
			}
			if err := scaffold.BootstrapProject(svcDir); err != nil {
				return err
			}

			allModules := collectAllServiceModules(".")
			if err := scaffold.GenerateCompose(".", allModules); err != nil {
				return err
			}

			fmt.Printf("\nService %q created in services/%s\n", name, name)
			fmt.Println("  docker-compose.yml updated")
			fmt.Println("  Run: go mod tidy")
			return nil
		},
	}
	addSvc.Flags().StringSlice("modules", nil, "modules for this service")
	cmd.AddCommand(addSvc)
	return cmd
}

func collectAllServiceModules(workspaceDir string) []string {
	modulesSet := map[string]bool{}

	servicesDir := filepath.Join(workspaceDir, "services")
	entries, err := os.ReadDir(servicesDir)
	if err != nil {
		return nil
	}

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		cfgPath := filepath.Join(servicesDir, e.Name(), "gobox.yml")
		pf, err := config.LoadProject(cfgPath)
		if err != nil {
			continue
		}
		for _, m := range pf.Modules {
			modulesSet[m] = true
		}
	}

	result := make([]string, 0, len(modulesSet))
	for m := range modulesSet {
		result = append(result, m)
	}
	return result
}

func addCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "add [module]",
		Short: "Enable a module in the current project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			if !slices.Contains(allModules, name) {
				slices.Sort(allModules)
				return fmt.Errorf("unknown module %q\navailable: %s", name, strings.Join(allModules, ", "))
			}

			pf, err := config.LoadProject(configFile)
			if err != nil {
				return err
			}

			if pf.HasModule(name) {
				fmt.Printf("Module %q is already enabled\n", name)
				return nil
			}

			pf.AddModule(name)
			for _, moduleName := range normalizeModules(pf.Modules) {
				pf.AddModule(moduleName)
			}
			if err := pf.Save(configFile); err != nil {
				return err
			}

			if name == "auth" {
				if err := scaffold.ScaffoldAuth(".", name); err != nil {
					return err
				}
			}

			if err := scaffold.ScaffoldModule(".", name, pf.Name); err != nil {
				return err
			}

			if err := scaffold.GenerateCompose(".", pf.Modules); err != nil {
				return err
			}

			if err := scaffold.UpdateMainGoImports(".", pf.Modules); err != nil {
				return err
			}
			if err := scaffold.BootstrapProject("."); err != nil {
				return err
			}

			fmt.Printf("Module %q enabled\n", name)
			fmt.Println("  gobox.yml updated")
			fmt.Println("  cmd/api/main.go updated")
			fmt.Println("  docker-compose.yml updated")
			fmt.Println("  Run: go mod tidy")
			return nil
		},
	}
}

func setupCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "setup",
		Short: "Create .env and JWT keys for the current project",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := scaffold.BootstrapProject("."); err != nil {
				return err
			}

			fmt.Println("Project bootstrap complete")
			fmt.Println("  .env ensured")
			fmt.Println("  certs/private.pem ensured")
			fmt.Println("  certs/public.pem ensured")
			return nil
		},
	}
}

func removeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove [module]",
		Short: "Disable a module in the current project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			pf, err := config.LoadProject(configFile)
			if err != nil {
				return err
			}

			if !pf.HasModule(name) {
				fmt.Printf("Module %q is not enabled\n", name)
				return nil
			}

			pf.RemoveModule(name)
			if err := pf.Save(configFile); err != nil {
				return err
			}

			if err := scaffold.GenerateCompose(".", pf.Modules); err != nil {
				return err
			}

			if err := scaffold.UpdateMainGoImports(".", pf.Modules); err != nil {
				return err
			}

			fmt.Printf("Module %q disabled\n", name)
			fmt.Println("  docker-compose.yml updated")
			fmt.Println("  cmd/api/main.go updated")
			return nil
		},
	}
}

func listCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all available and enabled modules",
		RunE: func(cmd *cobra.Command, args []string) error {
			pf, err := config.LoadProject(configFile)
			if err != nil {
				return err
			}

			fmt.Println("Modules:")
			for _, name := range allModules {
				marker := "  "
				if pf.HasModule(name) {
					marker = "* "
				}
				fmt.Printf("  %s%s\n", marker, name)
			}
			return nil
		},
	}
}

func normalizeModules(modules []string) []string {
	set := make(map[string]struct{}, len(modules)+1)
	for _, moduleName := range modules {
		set[moduleName] = struct{}{}
	}

	if _, ok := set["auth"]; ok {
		set["database"] = struct{}{}
	}
	if _, ok := set["pgbouncer"]; ok {
		set["database"] = struct{}{}
	}

	normalized := make([]string, 0, len(set))
	for moduleName := range set {
		normalized = append(normalized, moduleName)
	}
	slices.Sort(normalized)
	return normalized
}
