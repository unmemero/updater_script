package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// --- CONFIGURATION ---
const timeFormat = "Jan 02, 2006 at 3:04 PM"

var historyFile string

type ManagerDef struct {
	BinaryName string
	Name       string
	Cmd        string
	Args       []string
}

func main() {
	// 1. Safe History File Setup
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = os.TempDir()
	}
	historyFile = filepath.Clean(filepath.Join(homeDir, ".universal_updater_last_run"))

	// 2. App Setup
	myApp := app.New()
	myWindow := myApp.NewWindow("Universal Update Manager")
	myWindow.Resize(fyne.NewSize(650, 750))

	// 3. DATA BINDINGS
	logData := binding.NewString()
	statusData := binding.NewString()
	progressData := binding.NewFloat()
	lastUpdateData := binding.NewString()

	_ = statusData.Set("System checks ready.")

	if savedDate, err := loadLastUpdate(); err == nil {
		_ = lastUpdateData.Set("Last Successful Update: " + savedDate)
	} else {
		_ = lastUpdateData.Set("Last Successful Update: Never")
	}

	// 4. UI CONSTRUCTION
	titleLabel := widget.NewLabel("Universal System Updater")
	titleLabel.TextStyle = fyne.TextStyle{Bold: true}
	titleLabel.Alignment = fyne.TextAlignCenter

	lastUpdateLabel := widget.NewLabelWithData(lastUpdateData)
	lastUpdateLabel.Alignment = fyne.TextAlignCenter

	progressBar := widget.NewProgressBarWithData(progressData)

	statusLabel := widget.NewLabelWithData(statusData)
	statusLabel.Alignment = fyne.TextAlignCenter

	logEntry := widget.NewEntryWithData(logData)
	logEntry.MultiLine = true
	logEntry.TextStyle = fyne.TextStyle{Monospace: true}
	logEntry.SetPlaceHolder("Logs will appear here...")

	logScroll := container.NewScroll(logEntry)
	logScroll.SetMinSize(fyne.NewSize(0, 400))

	logAccordion := widget.NewAccordion(
		widget.NewAccordionItem("Show Detailed Logs", logScroll),
	)
	logAccordion.Close(0)

	// 5. DEFINITIONS
	// IMPORTANT: We use 'sudo' here. The code below injects '-S' automatically.
	allManagers := []ManagerDef{
		{"apt", "APT (Sync)", "sudo", []string{"apt", "update"}},
		{"apt", "APT (Upgrade)", "sudo", []string{"apt", "upgrade", "-y"}},
		{"pacman", "Pacman", "sudo", []string{"pacman", "-Syu", "--noconfirm"}},
		{"dnf", "DNF", "sudo", []string{"dnf", "upgrade", "-y"}},
		{"zypper", "Zypper", "sudo", []string{"zypper", "update", "-y"}},
		{"flatpak", "Flatpak", "flatpak", []string{"update", "-y"}},
		{"snap", "Snap", "sudo", []string{"snap", "refresh"}},
		{"yay", "Yay (AUR)", "yay", []string{"-Syu", "--noconfirm"}},
		{"paru", "Paru (AUR)", "paru", []string{"-Syu", "--noconfirm"}},
		{"apk", "APK (Sync)", "sudo", []string{"apk", "update"}},
		{"apk", "APK (Upgrade)", "sudo", []string{"apk", "upgrade"}},
		{"eopkg", "Eopkg", "sudo", []string{"eopkg", "up", "-y"}},
		{"xbps-install", "XBPS", "sudo", []string{"xbps-install", "-Su", "-y"}},
	}

	// --- LOGIC HELPERS ---

	var logBuffer string
	safeAppendLog := func(newText string) {
		if !strings.HasSuffix(newText, "\n") {
			newText += "\n"
		}
		logBuffer += newText
		_ = logData.Set(logBuffer)
	}

	// CORE UPDATE LOOP
	executeUpdates := func(userPassword string) {
		start := time.Now()

		_ = statusData.Set("Scanning for package managers...")
		_ = progressData.Set(0.0)
		logBuffer = ""
		_ = logData.Set("")

		safeAppendLog("=========================================")
		safeAppendLog("   UNIVERSAL UPDATE STARTED: " + start.Format(timeFormat))
		safeAppendLog("=========================================")

		go func() {
			// --- PRE-FLIGHT CHECK (Fix Locks) ---
			lockPath := "/var/lib/pacman/db.lck"
			if _, err := os.Stat(lockPath); err == nil {
				safeAppendLog("\n[WARNING] Found " + lockPath)

				//nosec G204
				checkCmd := exec.Command("pgrep", "-x", "pacman")
				if err := checkCmd.Run(); err != nil {
					safeAppendLog("[FIX] Pacman is not running. Removing stale lock file...")

					//nosec G204
					rmCmd := exec.Command("sudo", "-S", "rm", lockPath)

					// Manual Pipe Handling for Stabilitiy
					stdin, _ := rmCmd.StdinPipe()
					go func() {
						defer stdin.Close()
						io.WriteString(stdin, userPassword+"\n")
					}()

					if output, err := rmCmd.CombinedOutput(); err != nil {
						safeAppendLog("[ERROR] Failed to remove lock: " + string(output))
					} else {
						safeAppendLog("[SUCCESS] Stale lock removed. Proceeding...")
					}
				} else {
					safeAppendLog("[ERROR] Pacman is currently running. Aborting.")
					_ = statusData.Set("Update Aborted: Pacman is busy.")
					return
				}
			}

			// STEP 1: DETECT
			var activeTasks []ManagerDef
			for _, mgr := range allManagers {
				path, err := exec.LookPath(mgr.BinaryName)
				if err == nil && path != "" {
					activeTasks = append(activeTasks, mgr)
					safeAppendLog(fmt.Sprintf("[DETECTED] Found %s at %s", mgr.Name, path))
				}
			}

			if len(activeTasks) == 0 {
				_ = statusData.Set("No supported package managers found.")
				safeAppendLog("\n[ERROR] No package managers found.")
				_ = progressData.Set(0.0)
				return
			}

			// STEP 2: EXECUTE
			totalTasks := float64(len(activeTasks))
			success := true

			for i, task := range activeTasks {
				progress := float64(i) / totalTasks
				_ = progressData.Set(progress)
				_ = statusData.Set(fmt.Sprintf("Running: %s", task.Name))

				safeAppendLog("\n\n-----------------------------------------")
				safeAppendLog(fmt.Sprintf(">>> EXECUTING: %s", task.Name))
				safeAppendLog("-----------------------------------------")

				// Setup Command
				finalArgs := task.Args

				// FORCE "-S" (Stdin) mode for sudo commands
				// This replaces the failed "-A" (AskPass) attempt
				if task.Cmd == "sudo" {
					// Prepend -S (read password from stdin)
					// Prepend -p '' (empty prompt to keep logs clean)
					finalArgs = append([]string{"-S", "-p", ""}, task.Args...)
				}

				//nosec G204 -- Trusted inputs
				cmd := exec.Command(task.Cmd, finalArgs...)
				cmd.Env = os.Environ()

				// MANUAL PIPE MANAGEMENT (The Fix for Sudo-RS/Desktop)
				// We create the pipe, write the password, and CLOSE it.
				// Closing the pipe is what tells sudo "That's the whole password, go!"
				if task.Cmd == "sudo" {
					stdinPipe, err := cmd.StdinPipe()
					if err != nil {
						safeAppendLog("!!! INTERNAL ERROR: Failed to create stdin pipe: " + err.Error())
						success = false
						continue
					}

					// Write password in a goroutine so it doesn't block
					go func() {
						defer stdinPipe.Close() // CRITICAL: Close pipe after writing
						io.WriteString(stdinPipe, userPassword+"\n")
					}()
				}

				stdout, errOut := cmd.StdoutPipe()
				if errOut != nil {
					safeAppendLog("!!! INTERNAL ERROR: " + errOut.Error())
					success = false
					continue
				}

				stderr, errErr := cmd.StderrPipe()
				if errErr != nil {
					safeAppendLog("!!! INTERNAL ERROR: " + errErr.Error())
					success = false
					continue
				}

				if err := cmd.Start(); err != nil {
					safeAppendLog("!!! FAILED TO START: " + err.Error())
					success = false
					continue
				}

				multiReader := io.MultiReader(stdout, stderr)
				scanner := bufio.NewScanner(multiReader)
				for scanner.Scan() {
					safeAppendLog(scanner.Text())
				}

				if err := cmd.Wait(); err != nil {
					safeAppendLog("\n>>> STATUS: FAILED")
					success = false
				} else {
					safeAppendLog("\n>>> STATUS: SUCCESS")
				}
			}

			_ = progressData.Set(1.0)
			duration := time.Since(start).Round(time.Second)

			if success {
				_ = statusData.Set(fmt.Sprintf("Finished in %s.", duration))
				safeAppendLog("\n=========================================")
				safeAppendLog("   ALL UPDATES COMPLETED SUCCESSFULLY")
				safeAppendLog("=========================================")

				newDate := time.Now().Format(timeFormat)
				if err := saveLastUpdate(newDate); err != nil {
					safeAppendLog("[WARNING] Could not save 'Last Update' date: " + err.Error())
				} else {
					_ = lastUpdateData.Set("Last Successful Update: " + newDate)
				}

			} else {
				_ = statusData.Set("Finished with errors.")
				safeAppendLog("\n=========================================")
				safeAppendLog("   COMPLETED WITH ERRORS")
				safeAppendLog("=========================================")
			}
		}()
	}

	// --- AUTH FLOW ---
	trySudo := func(password string) bool {
		// Verify password using -S (stdin)
		//nosec G204
		cmd := exec.Command("sudo", "-S", "-v")

		stdinPipe, err := cmd.StdinPipe()
		if err != nil {
			return false
		}

		go func() {
			defer stdinPipe.Close()
			io.WriteString(stdinPipe, password+"\n")
		}()

		return cmd.Run() == nil
	}

	startAuthFlow := func() {
		passEntry := widget.NewPasswordEntry()
		passEntry.PlaceHolder = "Sudo Password"

		var authDialog dialog.Dialog

		items := []*widget.FormItem{
			widget.NewFormItem("Password", passEntry),
		}

		authDialog = dialog.NewForm("Authentication Required", "Start Update", "Cancel", items, func(confirmed bool) {
			if !confirmed {
				_ = statusData.Set("Update cancelled.")
				return
			}
			password := passEntry.Text
			_ = statusData.Set("Verifying password...")

			if trySudo(password) {
				passEntry.SetText("")
				executeUpdates(password)
			} else {
				_ = statusData.Set("Incorrect password.")
				dialog.ShowError(fmt.Errorf("Incorrect password. Please try again."), myWindow)
			}
		}, myWindow)

		authDialog.Resize(fyne.NewSize(400, 200))
		authDialog.Show()
		myWindow.Canvas().Focus(passEntry)
	}

	startBtn := widget.NewButton("Start Update", func() {
		startAuthFlow()
	})
	startBtn.Importance = widget.HighImportance

	content := container.NewVBox(
		layout.NewSpacer(),
		titleLabel,
		lastUpdateLabel,
		layout.NewSpacer(),
		progressBar,
		statusLabel,
		container.NewPadded(startBtn),
		layout.NewSpacer(),
		widget.NewSeparator(),
		logAccordion,
	)

	myWindow.SetContent(content)
	myWindow.ShowAndRun()
}

// --- FILE HELPERS ---

func saveLastUpdate(dateStr string) error {
	return os.WriteFile(historyFile, []byte(dateStr), 0600)
}

func loadLastUpdate() (string, error) {
	//nosec G304
	data, err := os.ReadFile(historyFile)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
