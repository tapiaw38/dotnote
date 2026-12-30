package cli

func Available() bool                 { return false }
func brokenPipe(error) bool           { return false }
func terminalSize(uintptr) (int, int) { return 80, 24 }
