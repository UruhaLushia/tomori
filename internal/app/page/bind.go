package page

import "github.com/egoist/mygo/ui"

// bindValue creates a signal backed by *ptr whose user edits sync back to *ptr
// before save runs, while optional rev signals push external changes to UI.
func bindValue[T comparable](ptr *T, save func(), rev ...*ui.Signal[uint64]) (*ui.Signal[T], func()) {
	sig := ui.NewSignal(*ptr)
	for _, r := range rev {
		ui.Watch(r.Get, func(_, _ uint64) { sig.Set(*ptr) })
	}
	return sig, func() {
		*ptr = sig.Peek()
		if save != nil {
			save()
		}
	}
}

// bindReader creates a signal synchronized with read() and committing edits via set + save.
func bindReader[T comparable](read func() T, set func(T), save func()) (*ui.Signal[T], func()) {
	sig := ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(v, _ T) { sig.Set(v) })
	return sig, func() {
		if set != nil {
			set(sig.Peek())
		}
		if save != nil {
			save()
		}
	}
}

// dialogOpen bridges an app-owned Open boolean (via read()) to a *ui.Signal[bool]
// for kit.Dialog, invoking closeFn when dismissed by keyboard or backdrop.
func dialogOpen(read func() bool, closeFn func()) *ui.Signal[bool] {
	open := ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(v, _ bool) { open.Set(v) })
	ui.Watch(open.Get, func(v, prev bool) {
		if !v && prev && ui.Untrack(read) && closeFn != nil {
			closeFn()
		}
	})
	return open
}
