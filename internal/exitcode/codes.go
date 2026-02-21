package exitcode

const (
	Success       = 0
	InvalidUsage  = 1
	UnknownID     = 2
	SourceFailure = 3
	WriteFailure  = 4
)

var descriptions = map[int]string{
	Success:       "success",
	InvalidUsage:  "invalid usage",
	UnknownID:     "unknown license ID",
	SourceFailure: "source access failure",
	WriteFailure:  "file write failure",
}

func Description(code int) string {
	if description, ok := descriptions[code]; ok {
		return description
	}
	return "unknown exit code"
}

func IsKnown(code int) bool {
	_, ok := descriptions[code]
	return ok
}
