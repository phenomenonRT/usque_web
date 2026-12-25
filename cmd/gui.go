package cmd

import (
	"log"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/Diniboy1123/usque/gui"
	"github.com/spf13/cobra"
)

var guiCmd = &cobra.Command{
	Use:   "gui",
	Short: "Start a local web-based control panel (register, connect, disconnect)",
	Long: "Starts a small HTTP server on 127.0.0.1 serving a one-page control panel " +
		"and opens it in your default browser. It drives the regular usque " +
		"subcommands (register, socks, http-proxy, ...) as a child process, so " +
		"everything those support (including --bypass) is available here too.",
	Run: func(cmd *cobra.Command, args []string) {
		configPath, err := cmd.Flags().GetString("config")
		if err != nil {
			log.Fatalf("Failed to get config path: %v", err)
		}

		port, err := cmd.Flags().GetInt("gui-port")
		if err != nil {
			log.Fatalf("Failed to get gui-port: %v", err)
		}

		noBrowser, err := cmd.Flags().GetBool("no-browser")
		if err != nil {
			log.Fatalf("Failed to get no-browser flag: %v", err)
		}

		self, err := os.Executable()
		if err != nil {
			log.Fatalf("Failed to resolve own executable path: %v", err)
		}

		mgr := gui.NewManager(self, configPath)
		srv := gui.NewServer(mgr)

		url, err := srv.ListenAndOpen(port)
		if err != nil {
			log.Fatalf("Failed to start GUI server: %v", err)
		}

		log.Printf("usque control panel listening on %s", url)
		if !noBrowser {
			if err := openBrowser(url); err != nil {
				log.Printf("Could not auto-open a browser (%v); open %s manually", err, url)
			}
		} else {
			log.Printf("Open %s in your browser", url)
		}

		// Block until Ctrl+C / SIGTERM, then let any running tunnel child
		// process receive the same signal and exit cleanly.
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		<-sig
		_ = mgr.Disconnect()
	},
}

func openBrowser(url string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", url).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	default: // linux, bsd, etc.
		return exec.Command("xdg-open", url).Start()
	}
}

func init() {
	guiCmd.Flags().Int("gui-port", 0, "Port for the local control panel (0 = pick a free port)")
	guiCmd.Flags().Bool("no-browser", false, "Don't auto-open a browser; just print the URL")
	rootCmd.AddCommand(guiCmd)
}
