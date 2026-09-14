package udts

// Terminal states a Poller waits on. Sourced from StatusData.Status enum.
const (
	stateCreated              = "Created"
	stateChecking             = "Checking"
	stateStarted              = "Started"
	stateDumping              = "Dumping"
	stateLoading              = "Loading"
	stateSyncing              = "Syncing"
	stateSynced               = "Synced"
	stateStopped              = "Stopped"
	stateDone                 = "Done"
	stateSuccess              = "Success"
	stateFailed               = "Failed"
	stateFailedUnrecoverable  = "FailedUnrecoverable"
	stateStoppedUnrecoverable = "StoppedUnrecoverable"
	stateRetryPending         = "RetryPending"
)
