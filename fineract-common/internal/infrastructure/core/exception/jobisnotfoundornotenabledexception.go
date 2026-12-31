package coreexception

// JobIsNotFoundOrNotEnabledException is thrown when a job is not found or is
// disabled.
type JobIsNotFoundOrNotEnabledException struct {
	*AbstractPlatformException
}

func NewJobIsNotFoundOrNotEnabledException(jobName string) *JobIsNotFoundOrNotEnabledException {
	return &JobIsNotFoundOrNotEnabledException{
		AbstractPlatformException: NewAbstractPlatformException(
			"error.msg.job.disabled", "Job "+jobName+" is not found or it is disabled"),
	}
}

func NewJobIsNotFoundOrNotEnabledExceptionWithCause(e error, jobName string) *JobIsNotFoundOrNotEnabledException {
	return &JobIsNotFoundOrNotEnabledException{
		AbstractPlatformException: NewAbstractPlatformExceptionWithCause(
			"error.msg.job.disabled", "Job "+jobName+" is not found or it is disabled", e),
	}
}
