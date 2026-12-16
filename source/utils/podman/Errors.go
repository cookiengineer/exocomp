package podman

import "errors"

var ErrorTimeout = errors.New("Command timed out.")
var ErrorIdle = errors.New("Command stopped producing output.")
var ErrorTruncated = errors.New("Output exceeded limit.")
var ErrorNotOwned = errors.New("Container is not owned by this sandbox.")
