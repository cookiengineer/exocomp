package browser

func closeBrowserSessions(sessions []*browserSession) {

	for _, session := range sessions {
		session.Browser.Close()
	}

}
