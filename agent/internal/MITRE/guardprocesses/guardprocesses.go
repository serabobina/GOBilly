package guardprocesses

type GuardProcesses interface {
	BackgroundTasks()
}

func New() GuardProcesses {
	return newGuardProcesses()

}
