package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"gobox/internal/config"
	"gobox/internal/module"
	"gobox/internal/scaffold"

	_ "gobox/internal/modules/database"
	_ "gobox/internal/modules/grpc"
	_ "gobox/internal/modules/kafka"
	_ "gobox/internal/modules/nats"
	_ "gobox/internal/modules/redis"
)

const configFile = "gobox.yml"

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
	)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func newCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "new [project-name]",
		Short: "Create a new GoBox project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			if _, err := os.Stat(name); err == nil {
				return fmt.Errorf("directory %q already exists", name)
			}

			fmt.Printf("Creating project %q...\n", name)

			if err := scaffold.CreateProject(name); err != nil {
				return fmt.Errorf("scaffold: %w", err)
			}

			pf, err := config.LoadProject(filepath.Join(name, configFile))
			if err != nil {
				return err
			}
			if err := scaffold.GenerateCompose(name, pf.Modules); err != nil {
				return err
			}

			goMod := exec.Command("go", "mod", "init", name)
			goMod.Dir = name
			goMod.Stdout = os.Stdout
			goMod.Stderr = os.Stderr
			if err := goMod.Run(); err != nil {
				return fmt.Errorf("go mod init: %w", err)
			}

			fmt.Println("\nProject created successfully!")
			fmt.Printf("\n  cd %s\n", name)
			fmt.Println("  cp .env.example .env")
			fmt.Println("  task infra")
			fmt.Println("  task dev")
			fmt.Println("\nAdd modules:")
			fmt.Println("  gobox add redis")
			fmt.Println("  gobox add auth")
			fmt.Println("  gobox add swagger")
			return nil
		},
	}
}

func addCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "add [module]",
		Short: "Enable a module in the current project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			if name == "auth" {
				return addAuth()
			}
			if name == "swagger" {
				return addSwagger()
			}
			if name == "pgbouncer" {
				return addSimple(name)
			}

			infra := []string{"database", "redis", "nats", "kafka", "grpc", "cors", "csrf"}
			available := append(module.Available(), "cors", "csrf", "pgbouncer", "auth", "swagger")
			if !slices.Contains(available, name) {
				slices.Sort(available)
				return fmt.Errorf("unknown module %q\navailable: %s", name, strings.Join(available, ", "))
			}

			_ = infra
			return addSimple(name)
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

			fmt.Printf("Module %q disabled\n", name)
			fmt.Println("  docker-compose.yml updated")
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

			all := []string{"database", "redis", "nats", "kafka", "grpc", "cors", "csrf", "pgbouncer", "auth", "swagger"}

			fmt.Println("Modules:")
			for _, name := range all {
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

func addSimple(name string) error {
	pf, err := config.LoadProject(configFile)
	if err != nil {
		return err
	}

	if pf.HasModule(name) {
		fmt.Printf("Module %q is already enabled\n", name)
		return nil
	}

	pf.AddModule(name)
	if err := pf.Save(configFile); err != nil {
		return err
	}

	if err := scaffold.GenerateCompose(".", pf.Modules); err != nil {
		return err
	}

	fmt.Printf("Module %q enabled\n", name)
	fmt.Println("  docker-compose.yml updated")
	fmt.Println("  Run: task infra")
	return nil
}

func addAuth() error {
	pf, err := config.LoadProject(configFile)
	if err != nil {
		return err
	}

	if pf.HasModule("auth") {
		fmt.Println("Auth module is already enabled")
		return nil
	}

	pf.AddModule("auth")
	if err := pf.Save(configFile); err != nil {
		return err
	}

	if err := scaffold.ScaffoldAuth(".", pf.Name); err != nil {
		return err
	}

	fmt.Println("Auth module enabled")
	return nil
}

func addSwagger() error {
	pf, err := config.LoadProject(configFile)
	if err != nil {
		return err
	}

	if pf.HasModule("swagger") {
		fmt.Println("Swagger module is already enabled")
		return nil
	}

	pf.AddModule("swagger")
	if err := pf.Save(configFile); err != nil {
		return err
	}

	fmt.Println("Swagger/Scalar module enabled")
	fmt.Println("  Run: task swagger")
	fmt.Println("  Scalar UI: http://localhost:8080/scalar")
	fmt.Println("  Swagger JSON: http://localhost:8080/swagger/doc.json")
	return nil
}
