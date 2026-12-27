package app

func inspectMenu(v View) {
	if button == 0 || len(items) != len(titles) {
		panic("missing status menu")
	}
	if image := button.Send(sel("image")); image == 0 || image != statusImages[v.trayState()] {
		panic("incorrect status bar icon")
	}
	check := func(i int, want string, enabled bool) {
		title := items[i].Send(sel("title"))
		if title.Send(sel("isEqualToString:"), str(want))&1 == 0 || (items[i].Send(sel("isEnabled"))&1 != 0) != enabled {
			panic("NSMenuItem mismatch: " + want)
		}
	}
	exercise(v, check, func(i int) {
		menu := items[i].Send(sel("menu"))
		index := menu.Send(sel("indexOfItem:"), items[i])
		menu.Send(sel("performActionForItemAtIndex:"), int(index))
	})
}
