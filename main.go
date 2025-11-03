package main

import (
	"fmt"
	"os/exec"
	"time"

	"github.com/getlantern/systray"

	_ "embed"
)

//go:embed assets/notif.png
var iconEnabledWithNotifications []byte

//go:embed assets/enabled.png
var iconEnabled []byte

//go:embed assets/disabled.png
var iconDisabled []byte

func main() {
	onReady := func() {
		systray.SetTitle("Dunst Tray App")
		systray.SetTooltip("Dunst Notification Tray App")

		systray.SetIcon(iconDisabled)

		// Create menu items
		mChecked := systray.AddMenuItemCheckbox("Enabled", "Enable Dunst notifications", true)
		open := systray.AddMenuItem("View History", "Pop notification history")
		reload := systray.AddMenuItem("Reload Service", "Reload the settings of the running dunst instance")
		reload.SetTemplateIcon(iconDisabled, iconDisabled)
		systray.AddSeparator()
		quit := systray.AddMenuItem("Quit", "Exit the app")

		go func() {
			// Goroutine to periodically check Dunst notification status and other update logic
			// for the menu items
			for {
				stateOutput, err := exec.Command("dunstctl", "is-paused").Output()
				if err == nil {
					if string(stateOutput) == "false\n" {
						mChecked.Check()
						mChecked.SetTitle("Enabled")
						systray.SetIcon(iconEnabled)
					} else {
						mChecked.Uncheck()
						mChecked.SetTitle("Disabled")
						systray.SetIcon(iconDisabled)
					}
				}

				time.Sleep(1 * time.Second)
			}
		}()

		// Goroutine to handle menu events
		go func() {

			for {
				select {
				case <-open.ClickedCh:
					exec.Command("dunstctl", "history-pop").Start()
				case <-reload.ClickedCh:
					exec.Command("dunstctl", "reload").Start()

				case <-mChecked.ClickedCh:
					if mChecked.Checked() {
						exec.Command("dunstctl", "set-paused", "true").Start()
						mChecked.Uncheck()
						mChecked.SetTitle("Disabled")
					} else {
						exec.Command("dunstctl", "set-paused", "false").Start()
						mChecked.Check()
						mChecked.SetTitle("Enabled")
					}
				case <-quit.ClickedCh:
					systray.Quit()
					return
				}
			}
		}()
	}

	onExit := func() {
		fmt.Println("Tray app exited cleanly.")
	}
	systray.Run(onReady, onExit)
}
