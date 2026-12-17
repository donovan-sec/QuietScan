package ui

import (
	"fmt"
	"quietscan/vendordb"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func RenderUpdateModal(win fyne.Window) {
	status := widget.NewLabel("Ready to update vendor database.")
	progress := widget.NewLabel("")

	updateBtn := widget.NewButton("Download Latest IEEE OUI Data", nil)
	applyBtn := widget.NewButton("Apply Update", nil)
	closeBtn := widget.NewButton("Close", nil)

	applyBtn.Disable()
	var downloaded vendordb.OUIDatabase
	var masterSource string

	content := container.NewVBox(
		widget.NewLabelWithStyle("Update MAC Vendor Database", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		status,
		progress,
		updateBtn,
		applyBtn,
		closeBtn,
	)

	modal := widget.NewModalPopUp(content, win.Canvas())

	closeBtn.OnTapped = func() {
		modal.Hide()
	}

	updateBtn.OnTapped = func() {
		updateBtn.Disable()
		status.SetText("Downloading OUI database from IEEE…")
		progress.SetText("")

		go func() {
			time.Sleep(300 * time.Millisecond)

			local, err := vendordb.LoadLocalOUI()
			if err != nil {
				fyne.Do(func() {
					status.SetText("Error loading local OUI file: " + err.Error())
					updateBtn.Enable()
				})
				return
			}

			master, source, err := vendordb.FetchMasterOUI()
			if err != nil || len(master) == 0 {
				fyne.Do(func() {
					if err != nil {
						status.SetText("Error downloading IEEE OUI list: " + err.Error())
					} else {
						status.SetText("Downloaded vendor database was empty. Local database was not changed.")
					}
					updateBtn.Enable()
				})
				return
			}
			// Keep the download. Apply must not fetch again: a failed refetch
			// used to save an empty database over the local OUI file.
			downloaded = master
			masterSource = source

			diff := vendordb.DiffOUI(local, master)
			summary := fmt.Sprintf(
				"Source: %s\nNew Vendors: %d\nUpdated Vendors: %d\nRemoved Vendors: %d\nMaster Count: %d\nLocal Count: %d",
				masterSource,
				len(diff.NewVendors),
				len(diff.UpdatedVendors),
				len(diff.RemovedVendors),
				diff.TotalMaster,
				diff.TotalLocal,
			)

			fyne.Do(func() {
				progress.SetText(summary)
				status.SetText("Update ready. Click 'Apply Update' to finish.")
				applyBtn.Enable()
			})
		}()
	}

	applyBtn.OnTapped = func() {
		if len(downloaded) == 0 {
			status.SetText("No vendor database downloaded yet.")
			return
		}
		snapshot := downloaded
		source := masterSource
		applyBtn.Disable()
		status.SetText("Applying update…")

		go func() {
			merged := vendordb.ApplyOUIUpdate(nil, snapshot)
			if len(merged) == 0 {
				fyne.Do(func() {
					status.SetText("Refusing to save an empty vendor database.")
					applyBtn.Enable()
				})
				return
			}

			if err := vendordb.SaveLocalOUI(merged); err != nil {
				fyne.Do(func() {
					status.SetText("Error saving updated database: " + err.Error())
					applyBtn.Enable()
				})
				return
			}

			fyne.Do(func() {
				status.SetText(fmt.Sprintf("Vendor database successfully updated! (source: %s)", source))
				progress.SetText("")
			})
		}()
	}

	modal.Show()
}
