// Command dev runs ardoise's checks and local stack. Run it from the repo root:
//
//	go -C tools run ./dev verify
//	go -C tools run ./dev help
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	markdownlint  = "markdownlint-cli2@0.24.2"
	lycheeImage   = "lycheeverse/lychee:0.24.2@sha256:e2d19e57cf6ab037026f20b8e449a1f30d9d7f81eef4194763aab2eab20bd28d"
	postgresImage = "postgres:16-alpine@sha256:1d5b02d3a9941fbd52437db4107f8c52d6297dac553ca1e5c299ebb3756b4857"
	fuzzExecs     = "200000x"
)

var goModules = []string{"apps/backend", "libs/shared", "tools"}

type step struct {
	name  string
	about string
	run   func(*env) error
}

var steps = []step{
	{"fmt", "gofmt reports no unformatted Go files", checkFmt},
	{"docs", "markdownlint finds no issue in the Markdown files", docs},
	{"lint", "golangci-lint, then deadcode finds nothing unreachable", lint},
	{"unit", "Go tests without a database, shuffled", unit},
	{"race", "Go tests without a database under the race detector", race},
	{"fuzz", "every fuzz target for " + fuzzExecs + " executions", fuzz},
	{"integration", "Go tests against a fresh Postgres database", integration},
	{"frontend", "frontend install, unit tests, type-check and build", frontend},
	{"e2e", "Playwright against the built API and a fresh Postgres database", e2e},
}

var extras = []step{
	{"verify", "every step above, in order, stopping at the first failure", nil},
	{"vuln", "govulncheck and bun audit (reads live advisory data, so not part of verify)", vuln},
	{"links", "lychee finds no broken link in the docs (reads live sites, so not part of verify)", links},
	{"up", "Postgres, the API on :8080 and the frontend on :5173 until Ctrl-C", up},
}

type env struct {
	ctx      context.Context
	root     string
	seed     uint64
	verbose  bool
	pg       *postgres
	cleanups []func()
}

func main() {
	os.Exit(run())
}

func run() int {
	fs := flag.NewFlagSet("dev", flag.ContinueOnError)
	seed := fs.Uint64("seed", uint64(time.Now().UnixNano()%(1<<31)), "seed for go test -shuffle")
	verbose := fs.Bool("v", false, "stream command output instead of printing it only on failure")
	fs.Usage = usage
	if err := fs.Parse(os.Args[1:]); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		usage()
		return 2
	}

	root, err := repoRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	e := &env{ctx: ctx, root: root, seed: *seed, verbose: *verbose}
	defer e.cleanup()

	name := fs.Arg(0)
	var selected []step
	switch name {
	case "help":
		usage()
		return 0
	case "verify":
		selected = steps
	default:
		for _, s := range append(steps[:len(steps):len(steps)], extras...) {
			if s.name == name && s.run != nil {
				selected = []step{s}
			}
		}
	}
	if selected == nil {
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", name)
		usage()
		return 2
	}

	fmt.Printf("shuffle seed %d (rerun with -seed %d)\n", e.seed, e.seed)
	start := time.Now()
	for _, s := range selected {
		t := time.Now()
		err := s.run(e)
		status := "ok  "
		if err != nil {
			status = "FAIL"
		}
		fmt.Printf("%s %-12s %6.1fs\n", status, s.name, time.Since(t).Seconds())
		if err != nil {
			fmt.Fprintf(os.Stderr, "\n%s: %v\n", s.name, err)
			return 1
		}
	}
	if len(selected) > 1 {
		fmt.Printf("all %d steps passed in %.1fs\n", len(selected), time.Since(start).Seconds())
	}
	return 0
}

func usage() {
	fmt.Fprint(os.Stderr, "usage: go -C tools run ./dev [-seed N] [-v] <command>\n\ncommands:\n")
	for _, s := range append(steps[:len(steps):len(steps)], extras...) {
		fmt.Fprintf(os.Stderr, "  %-12s %s\n", s.name, s.about)
	}
}

func repoRoot() (string, error) {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", errors.New("run this from inside the ardoise git checkout")
	}
	return strings.TrimSpace(string(out)), nil
}

func (e *env) cleanup() {
	for i := len(e.cleanups) - 1; i >= 0; i-- {
		e.cleanups[i]()
	}
}

func (e *env) path(rel string) string { return filepath.Join(e.root, rel) }

func (e *env) cmd(dir string, extraEnv []string, name string, args ...string) *exec.Cmd {
	c := exec.CommandContext(e.ctx, name, args...)
	c.Dir = e.path(dir)
	c.Env = append(withoutKeys(os.Environ(), "TEST_DB_URL", "GOFLAGS"), extraEnv...)
	c.Cancel = func() error { return c.Process.Signal(os.Interrupt) }
	c.WaitDelay = 5 * time.Second
	return c
}

func (e *env) exec(dir string, extraEnv []string, name string, args ...string) error {
	_, err := e.output(dir, extraEnv, name, args...)
	return err
}

func (e *env) output(dir string, extraEnv []string, name string, args ...string) (string, error) {
	c := e.cmd(dir, extraEnv, name, args...)
	var stdout, all bytes.Buffer
	if e.verbose {
		fmt.Printf("$ (cd %s && %s %s)\n", dir, name, strings.Join(args, " "))
		c.Stdout, c.Stderr = io.MultiWriter(&stdout, os.Stdout), os.Stderr
	} else {
		c.Stdout, c.Stderr = io.MultiWriter(&stdout, &all), &all
	}
	if err := c.Run(); err != nil {
		os.Stderr.Write(all.Bytes())
		return stdout.String(), fmt.Errorf("(cd %s && %s %s): %w", dir, name, strings.Join(args, " "), err)
	}
	return stdout.String(), nil
}

func withoutKeys(environ []string, keys ...string) []string {
	out := environ[:0:0]
	for _, kv := range environ {
		drop := false
		for _, k := range keys {
			if strings.HasPrefix(kv, k+"=") {
				drop = true
			}
		}
		if !drop {
			out = append(out, kv)
		}
	}
	return out
}

func (e *env) tool(name string) (string, error) {
	bin := e.path(".cache/bin")
	pkgs := map[string]string{
		"golangci-lint": "github.com/golangci/golangci-lint/v2/cmd/golangci-lint",
		"deadcode":      "golang.org/x/tools/cmd/deadcode",
		"govulncheck":   "golang.org/x/vuln/cmd/govulncheck",
	}
	if err := e.exec("tools", nil, "go", "build", "-o", bin+string(filepath.Separator), pkgs[name]); err != nil {
		return "", err
	}
	return filepath.Join(bin, name), nil
}

func checkFmt(e *env) error {
	out, err := e.output(".", nil, "gofmt", "-l", "apps/backend", "libs/shared", "tools")
	if err != nil {
		return err
	}
	if out = strings.TrimSpace(out); out != "" {
		return fmt.Errorf("run gofmt -w on:\n%s", out)
	}
	return nil
}

func docs(e *env) error {
	return e.exec(".", nil, "bunx", markdownlint)
}

func links(e *env) error {
	return e.exec(".", nil, "docker", "run", "--rm", "-v", e.root+":/repo:ro", "-w", "/repo", lycheeImage,
		"--no-progress", "--include-fragments", "--exclude", `localhost|127\.0\.0\.1|your-app`,
		"README.md", "CONTRIBUTING.md", "SECURITY.md", "docs", ".github")
}

func lint(e *env) error {
	golangci, err := e.tool("golangci-lint")
	if err != nil {
		return err
	}
	deadcode, err := e.tool("deadcode")
	if err != nil {
		return err
	}
	for _, m := range goModules {
		if err = e.exec(m, nil, golangci, "run", "--config", e.path(".golangci.yml"), "./..."); err != nil {
			return err
		}
	}
	// libs/shared has no callers of its own, so analyze it from the backend's roots.
	out, err := e.output("apps/backend", nil, deadcode, "-test", "-filter", "^ardoise/", "./...", "ardoise/libs/shared/...")
	if err != nil {
		return err
	}
	if out = strings.TrimSpace(out); out != "" {
		return fmt.Errorf("deadcode found unreachable functions:\n%s", out)
	}
	return nil
}

func (e *env) goTest(extraEnv []string, args ...string) error {
	for _, m := range goModules {
		base := []string{"test", "-count=1", "-shuffle=" + strconv.FormatUint(e.seed, 10)}
		if err := e.exec(m, extraEnv, "go", append(base, append(args, "./...")...)...); err != nil {
			return err
		}
	}
	return nil
}

func unit(e *env) error { return e.goTest(nil) }
func race(e *env) error { return e.goTest(nil, "-race") }

var fuzzLine = regexp.MustCompile(`^(Fuzz\w+)$`)
var okLine = regexp.MustCompile(`^ok\s+(\S+)`)

func fuzz(e *env) error {
	ran := 0
	for _, m := range goModules {
		out, err := e.output(m, nil, "go", "test", "-list", "^Fuzz", "./...")
		if err != nil {
			return err
		}
		var targets []string
		for _, line := range strings.Split(out, "\n") {
			if f := fuzzLine.FindStringSubmatch(line); f != nil {
				targets = append(targets, f[1])
			} else if p := okLine.FindStringSubmatch(line); p != nil {
				for _, t := range targets {
					ran++
					if err := e.exec(m, nil, "go", "test", "-run", "^$", "-fuzz", "^"+t+"$", "-fuzztime", fuzzExecs, p[1]); err != nil {
						return err
					}
				}
				targets = nil
			}
		}
	}
	if ran == 0 {
		return errors.New("no fuzz targets found")
	}
	return nil
}

func integration(e *env) error {
	url, err := e.database("integration")
	if err != nil {
		return err
	}
	return e.exec("apps/backend", []string{"TEST_DB_URL=" + url}, "go", "test", "-count=1",
		"-shuffle="+strconv.FormatUint(e.seed, 10), "-p", "1", "./...")
}

func checkBun(e *env) error {
	pkg, err := os.ReadFile(e.path("apps/frontend/package.json"))
	if err != nil {
		return err
	}
	m := regexp.MustCompile(`"packageManager":\s*"bun@([^"]+)"`).FindSubmatch(pkg)
	if m == nil {
		return errors.New(`apps/frontend/package.json has no "packageManager": "bun@<version>"`)
	}
	have, err := e.output(".", nil, "bun", "--version")
	if err != nil {
		return fmt.Errorf("bun is required: %w", err)
	}
	if strings.TrimSpace(have) != string(m[1]) {
		return fmt.Errorf("bun %s is installed but package.json pins %s; run: bun upgrade --version %s", strings.TrimSpace(have), m[1], m[1])
	}
	return nil
}

func frontend(e *env) error {
	if err := checkBun(e); err != nil {
		return err
	}
	for _, args := range [][]string{
		{"install", "--frozen-lockfile"},
		{"test", "src/"},
		{"run", "build"},
	} {
		if err := e.exec("apps/frontend", nil, "bun", args...); err != nil {
			return err
		}
	}
	return nil
}

func e2e(e *env) error {
	if err := checkBun(e); err != nil {
		return err
	}
	if err := e.exec("apps/frontend", nil, "bun", "install", "--frozen-lockfile"); err != nil {
		return err
	}
	if err := e.exec("apps/frontend", nil, "bunx", "playwright", "install", "chromium"); err != nil {
		return err
	}
	url, err := e.database("e2e")
	if err != nil {
		return err
	}
	api, err := e.startAPI(url)
	if err != nil {
		return err
	}
	web, err := e.startWeb(api)
	if err != nil {
		return err
	}
	return e.exec("apps/frontend", []string{"CI=1", "API_URL=" + api, "WEB_URL=" + web},
		"bunx", "playwright", "test", "--reporter=line")
}

func (e *env) startAPI(dbURL string) (string, error) {
	bin := e.path(".cache/bin/ardoise-api")
	if err := e.exec(".", nil, "go", "build", "-o", bin, "./apps/backend/cmd/api"); err != nil {
		return "", err
	}
	port, err := freePort()
	if err != nil {
		return "", err
	}
	return e.startServer("api", ".", "/health", port, []string{
		"DATABASE_URL=" + dbURL,
		"JWT_SECRET=verify-only-secret",
		"CORS_ORIGIN=*",
		"PORT=" + strconv.Itoa(port),
		"WEB_DIR=" + e.path(".cache/no-web"),
	}, bin)
}

func (e *env) startWeb(apiURL string) (string, error) {
	port, err := freePort()
	if err != nil {
		return "", err
	}
	return e.startServer("web", "apps/frontend", "/", port, []string{"API_URL=" + apiURL},
		"bun", "run", "dev", "--host", "127.0.0.1", "--port", strconv.Itoa(port), "--strictPort")
}

// startServer runs a server in its own process group until this process exits
// and returns its base URL once GET readyPath answers 200. Each probe has its
// own timeout because a request sent while Vite 8 is still starting can hang.
func (e *env) startServer(name, dir, readyPath string, port int, env []string, bin string, args ...string) (string, error) {
	logPath := e.path(".cache/" + name + ".log")
	logFile, err := os.Create(logPath)
	if err != nil {
		return "", err
	}
	c := e.cmd(dir, env, bin, args...)
	c.Stdout, c.Stderr = logFile, logFile
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := c.Start(); err != nil {
		return "", err
	}
	var exitErr error
	exited := make(chan struct{})
	go func() { exitErr = c.Wait(); close(exited) }()
	e.cleanups = append(e.cleanups, func() {
		_ = syscall.Kill(-c.Process.Pid, syscall.SIGINT)
		select {
		case <-exited:
		case <-time.After(5 * time.Second):
			_ = syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
		}
		_ = logFile.Close()
	})

	base := "http://127.0.0.1:" + strconv.Itoa(port)
	probe := http.Client{Timeout: time.Second}
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-exited:
			log, _ := os.ReadFile(logPath)
			return "", fmt.Errorf("%s exited before becoming ready: %w\n%s", name, exitErr, log)
		default:
		}
		if resp, err := probe.Get(base + readyPath); err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return base, nil
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return "", fmt.Errorf("%s not ready after 60s; log at %s", name, logPath)
}

type postgres struct {
	container string
	port      string
}

// database returns a URL for a new, empty database in a Postgres container
// that lives as long as this process.
func (e *env) database(name string) (string, error) {
	if e.pg == nil {
		pg, err := e.startPostgres()
		if err != nil {
			return "", err
		}
		e.pg = pg
	}
	if err := e.exec(".", nil, "docker", "exec", e.pg.container, "createdb", "-U", "postgres", name); err != nil {
		return "", err
	}
	return fmt.Sprintf("postgresql://postgres:verify@127.0.0.1:%s/%s?sslmode=disable", e.pg.port, name), nil
}

func (e *env) startPostgres() (*postgres, error) {
	out, err := e.output(".", nil, "docker", "run", "-d", "--rm",
		"--label", "ardoise.verify=1",
		"-e", "POSTGRES_PASSWORD=verify",
		"-p", "127.0.0.1::5432",
		postgresImage)
	if err != nil {
		return nil, fmt.Errorf("start Postgres (is Docker running?): %w", err)
	}
	id := strings.TrimSpace(out)
	e.cleanups = append(e.cleanups, func() { _ = exec.Command("docker", "rm", "-f", id).Run() })

	mapping, err := e.output(".", nil, "docker", "port", id, "5432/tcp")
	if err != nil {
		return nil, err
	}
	_, port, err := net.SplitHostPort(strings.SplitN(strings.TrimSpace(mapping), "\n", 2)[0])
	if err != nil {
		return nil, fmt.Errorf("parse docker port %q: %w", mapping, err)
	}

	// The image's init runs a socket-only server first, so a TCP check inside
	// the container only passes once the real server is listening.
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		if exec.CommandContext(e.ctx, "docker", "exec", id, "pg_isready", "-h", "127.0.0.1", "-U", "postgres").Run() == nil {
			return &postgres{container: id, port: port}, nil
		}
		if e.ctx.Err() != nil {
			return nil, e.ctx.Err()
		}
		time.Sleep(200 * time.Millisecond)
	}
	return nil, errors.New("postgres not ready after 60s")
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

func vuln(e *env) error {
	govulncheck, err := e.tool("govulncheck")
	if err != nil {
		return err
	}
	for _, m := range []string{"apps/backend", "libs/shared"} {
		if err := e.exec(m, nil, govulncheck, "./..."); err != nil {
			return err
		}
	}
	return e.exec("apps/frontend", nil, "bun", "audit")
}

func up(e *env) error {
	const container = "ardoise-dev-db"
	if exec.Command("docker", "inspect", container).Run() != nil {
		if err := e.exec(".", nil, "docker", "run", "-d", "--name", container,
			"-e", "POSTGRES_PASSWORD=password", "-e", "POSTGRES_DB=ardoise",
			"-p", "127.0.0.1:5432:5432", "-v", "ardoise-dev-data:/var/lib/postgresql/data",
			postgresImage); err != nil {
			return err
		}
	} else if err := e.exec(".", nil, "docker", "start", container); err != nil {
		return err
	}
	for exec.CommandContext(e.ctx, "docker", "exec", container, "pg_isready", "-h", "127.0.0.1", "-U", "postgres").Run() != nil {
		select {
		case <-e.ctx.Done():
			return nil
		case <-time.After(200 * time.Millisecond):
		}
	}

	env := []string{
		"DATABASE_URL=postgresql://postgres:password@127.0.0.1:5432/ardoise?sslmode=disable",
		"JWT_SECRET=local-dev-secret",
		"CORS_ORIGIN=http://localhost:5173",
	}
	api := e.cmd(".", env, "go", "run", "./apps/backend/cmd/api")
	web := e.cmd("apps/frontend", nil, "bun", "run", "dev")
	for _, c := range []*exec.Cmd{api, web} {
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		c.Cancel = func() error { return syscall.Kill(-c.Process.Pid, syscall.SIGINT) }
		if err := c.Start(); err != nil {
			return err
		}
	}
	fmt.Println("API http://localhost:8080, frontend http://localhost:5173; Ctrl-C stops both (the database keeps running: docker stop " + container + ")")
	<-e.ctx.Done()
	_ = api.Wait()
	_ = web.Wait()
	return nil
}
