package actions

// monitorEntry is the "Monitor PC" menu entry. It opens a screen that
// records what is using the computer while it is open. It only reads: FMOS
// never ends, suspends, or changes a process.
func monitorEntry() Action {
	return Action{
		ID:      "monitor-pc",
		Section: "tools",
		Group:   "Monitor",
		Name:    "Monitor PC",
		Description: "Records which programs use your processor, graphics card, memory, " +
			"and disk, every 5 seconds, and whether you were away. Start it before you " +
			"leave the PC, such as overnight, to find out what runs while nobody is " +
			"using it (for example, fans that spin up when the PC is idle). It records " +
			"only while its screen is open, and Esc stops it. Needs Administrator so it " +
			"can see every process, including Windows' own. Changes nothing.",
		Monitor:    true,
		NeedsAdmin: true,
	}
}
