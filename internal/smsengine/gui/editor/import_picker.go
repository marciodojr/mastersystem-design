package editor

func (a *artImport) chooseArtwork(folder string) {
	a.picker = startDesktopPicker(folder, "Open artwork", "--file-filter=Artwork | *.png *.PNG *.webp *.WEBP")
	if a.picker == nil {
		a.browse(folder)
	}
}

func (a *artImport) picking() bool { return a.picker != nil || a.folder != "" }

// An initial cancellation leaves Import. A replacement cancellation resumes
// the original review, including any edits that have not been previewed yet.
func (w *workspace) cancelArtworkPicker() {
	a := w.importer
	if a.path == "" {
		w.closeImport()
		return
	}
	a.folder = ""
	a.files = nil
	w.PointerClaimed = true
}

func (w *workspace) pollArtworkPicker() {
	a := w.importer
	picker := a.picker
	select {
	case choice := <-picker.done:
		picker.cancel()
		a.picker = nil
		switch {
		case choice.err != nil:
			a.browse(picker.folder)
		case choice.path == "":
			w.cancelArtworkPicker()
		default:
			w.selectArtwork(choice.path)
		}
	default:
	}
}
