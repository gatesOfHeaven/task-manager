package gitlab

type InvalidPrivateTokenError struct{}

func (InvalidPrivateTokenError) Error() string {
	return "Invalid GitLab private token"
}

type ProjectNotFoundError struct{}

func (ProjectNotFoundError) Error() string {
	return "GitLab project not found"
}

type AccessDeniedError struct{}

func (AccessDeniedError) Error() string {
	return "Provide maintainer-level access for the Access Token"
}

type MergeRequestMethodNotAllowedError struct{}

func (MergeRequestMethodNotAllowedError) Error() string {
	return "GitLab merge request cannot be merged"
}

type MergeRequestShaMismatchError struct{}

func (MergeRequestShaMismatchError) Error() string {
	return "SHA does not match HEAD of source branch"
}

type MergeRequestFailedError struct{}

func (MergeRequestFailedError) Error() string {
	return "Branch cannot be merged"
}
