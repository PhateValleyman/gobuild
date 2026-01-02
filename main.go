package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	version = "1.0"

	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
)

func main() {
	args := os.Args[1:]

	if len(args) > 0 {
		switch args[0] {
		case "-v", "--version":
			printVersion()
			return
		case "-h", "--help":
			printHelp()
			return
		case "--vendor":
			if err := handleVendor(); err != nil {
				fatal(err)
			}
			return
		default:
			fatal(errors.New("unknown option: " + args[0]))
		}
	}

	if err := buildProject(); err != nil {
		fatal(err)
	}
}

func printVersion() {
	fmt.Printf(colorCyan+
		"gobuild v%s\nby PhateValleyman\nJonas.Ned@outlook.com\n"+
		colorReset, version)
}

func printHelp() {
	fmt.Println(colorBlue + "Usage:" + colorReset)
	fmt.Println("  gobuild              Build current Go project")
	fmt.Println("  gobuild --vendor     Download and vendor dependencies")
	fmt.Println("  gobuild -v | --version  Show version")
	fmt.Println("  gobuild -h | --help     Show this help")
}

func buildProject() error {
	args := []string{"build", "-x", "-trimpath"}

	if dirExists("vendor") {
		fmt.Println(colorGreen + "vendor directory detected, using -mod=vendor" + colorReset)
		args = append(args, "-mod=vendor")
	}

	cmd := exec.Command("go", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println(colorYellow + "Running: go " + strings.Join(args, " ") + colorReset)
	return cmd.Run()
}

func handleVendor() error {
	if !fileExists("go.mod") {
		fmt.Println(colorYellow + "go.mod not found, initializing module..." + colorReset)
		repo, err := readGitRepo()
		if err != nil {
			return err
		}
		if err := runCmd("go", "mod", "init", repo); err != nil {
			return err
		}
	}

	fmt.Println(colorGreen + "Vendoring dependencies..." + colorReset)
	return runCmd("go", "mod", "vendor", "-v")
}

func readGitRepo() (string, error) {
	file, err := os.Open(filepath.Join(".git", "config"))
	if err != nil {
		return "", errors.New("cannot open .git/config")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "url =") {
			url := strings.TrimSpace(strings.TrimPrefix(line, "url ="))
			url = strings.TrimSuffix(url, ".git")
			url = strings.TrimPrefix(url, "https://")
			return url, nil
		}
	}
	return "", errors.New("repository URL not found in .git/config")
}

func runCmd(name string, args ...string) error {
	fmt.Println(colorCyan + "Running: " + name + " " + strings.Join(args, " ") + colorReset)
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func dirExists(path string) bool {
	i, err := os.Stat(path)
	return err == nil && i.IsDir()
}

func fileExists(path string) bool {
	i, err := os.Stat(path)
	return err == nil && !i.IsDir()
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, colorRed+"Error: "+err.Error()+colorReset)
	os.Exit(1)
}
