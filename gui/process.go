// Package gui implements a small local HTTP control panel for usque.
//
// Design: instead of re-implementing usque's tunnel/bypass logic (which lives in
// unexported helpers inside cmd/ and is tightly coupled to Cobra flag parsing),
// this package drives the already-built `usque` binary as a child process, the
// same way popular proxy-client GUIs (v2rayNG, Nekoray, sing-box-based apps)
// wrap their underlying CLI core. That keeps the GUI in sync with upstream
// usque automatically and avoids duplicating/forking its internals.
package gui

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// Mode is one of usque's tunnel subcommands that this GUI can drive.
type Mode string

const (
	ModeSocks       Mode = "socks"
	ModeHTTPProxy   Mode = "http-proxy"
	ModeL4Socks     Mode = "l4-socks"
	ModeL4HTTPProxy Mode = "l4-http-proxy"
	ModeNativeTun   Mode = "nativetun" // Linux/Windows only, needs elevated privileges
)

// ConnectOptions mirrors the handful of usque flags a GUI user actually needs;
// everything else keeps usque's own defaults.
type ConnectOptions struct {
	Mode       Mode
	Bind       string // default 0.0.0.0
	Port       string // default depends on mode
	Bypass     bool   // --bypass, TSPU/DPI evasion sweep
	BypassSNI  string // optional --bypass-sni override
	HTTP2      bool   // --http2 fallback transport
	ConfigPath string // path to usque's config.json
}

// Status is a point-in-time snapshot of the managed usque process.
type Status struct {
	Running    bool      `json:"running"`
	Mode       string    `json:"mode"`
	StartedAt  time.Time `json:"started_at"`
	LastLine   string    `json:"last_line"`
	Registered bool      `json:"registered"`
}

// Manager owns the single child usque process this GUI controls and the
// rolling log buffer the UI polls.
type Manager struct {
	BinaryPath string // path to the usque binary (defaults to self, "usque", or usque.exe)
	ConfigPath string

	mu      sync.Mutex
	cmd     *exec.Cmd
	cancel  context.CancelFunc
	started time.Time
	mode    Mode
	log     []string
	maxLog  int
}

func NewManager(binaryPath, configPath string) *Manager {
	return &Manager{BinaryPath: binaryPath, ConfigPath: configPath, maxLog: 500}
}

func (m *Manager) appendLog(line string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.log = append(m.log, line)
	if len(m.log) > m.maxLog {
		m.log = m.log[len(m.log)-m.maxLog:]
	}
}

// Logs returns a copy of the buffered output lines since the process started.
func (m *Manager) Logs() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, len(m.log))
	copy(out, m.log)
	return out
}

// IsRegistered reports whether a usque config file already exists.
func (m *Manager) IsRegistered() bool {
	_, err := os.Stat(m.ConfigPath)
	return err == nil
}

// Register runs `usque register --accept-tos` once, synchronously, and
// returns its combined output for display.
func (m *Manager) Register(deviceName string) (string, error) {
	args := []string{"--config", m.ConfigPath, "register", "--accept-tos"}
	if deviceName != "" {
		args = append(args, "-n", deviceName)
	}
	cmd := exec.Command(m.BinaryPath, args...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// Status reports whether a tunnel is currently running.
func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	last := ""
	if len(m.log) > 0 {
		last = m.log[len(m.log)-1]
	}
	return Status{
		Running:    m.cmd != nil,
		Mode:       string(m.mode),
		StartedAt:  m.started,
		LastLine:   last,
		Registered: m.IsRegistered(),
	}
}

// Connect starts the chosen usque mode as a child process if one isn't
// already running. The process's stdout/stderr are streamed into the log
// buffer so the web UI can show live progress (including bypass sweep
// results).
func (m *Manager) Connect(opts ConnectOptions) error {
	m.mu.Lock()
	if m.cmd != nil {
		m.mu.Unlock()
		return fmt.Errorf("already connected in mode %s; disconnect first", m.mode)
	}
	m.mu.Unlock()

	if !m.IsRegistered() {
		return fmt.Errorf("not registered yet: run Register first")
	}

	args := []string{"--config", m.ConfigPath, string(opts.Mode)}
	if opts.Bind != "" {
		args = append(args, "-b", opts.Bind)
	}
	if opts.Port != "" {
		args = append(args, "-p", opts.Port)
	}
	if opts.HTTP2 {
		args = append(args, "--http2")
	}
	if opts.Bypass {
		args = append(args, "--bypass")
		if opts.BypassSNI != "" {
			args = append(args, "--bypass-sni", opts.BypassSNI)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, m.BinaryPath, args...)
	cmd.Dir = filepath.Dir(m.ConfigPath)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return err
	}

	if err := cmd.Start(); err != nil {
		cancel()
		return fmt.Errorf("failed to start usque %s: %w", opts.Mode, err)
	}

	m.mu.Lock()
	m.cmd = cmd
	m.cancel = cancel
	m.started = time.Now()
	m.mode = opts.Mode
	m.log = nil
	m.mu.Unlock()

	go m.pump(stdout, "out")
	go m.pump(stderr, "err")
	go m.wait()

	return nil
}

func (m *Manager) pump(r io.Reader, tag string) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		m.appendLog(scanner.Text())
	}
}

func (m *Manager) wait() {
	m.mu.Lock()
	cmd := m.cmd
	m.mu.Unlock()
	if cmd == nil {
		return
	}
	err := cmd.Wait()
	m.mu.Lock()
	m.cmd = nil
	m.cancel = nil
	m.mu.Unlock()
	if err != nil {
		m.appendLog(fmt.Sprintf("[gui] process exited: %v", err))
	} else {
		m.appendLog("[gui] process exited")
	}
}

// Disconnect stops the running tunnel process, if any.
func (m *Manager) Disconnect() error {
	m.mu.Lock()
	cmd := m.cmd
	cancel := m.cancel
	m.mu.Unlock()

	if cmd == nil {
		return fmt.Errorf("not connected")
	}
	if cancel != nil {
		cancel()
	}
	if cmd.Process != nil {
		_ = cmd.Process.Signal(os.Interrupt)
		time.AfterFunc(3*time.Second, func() {
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
			}
		})
	}
	return nil
}
