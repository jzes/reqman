package requestcurl

const (
	parseCommandErrorFormat      = "parse curl command: %w"
	missingCommandErrorMessage   = "missing curl command"
	expectedCommandErrorMessage  = "expected curl command"
	multipleBodiesErrorMessage   = "multiple request bodies are not supported"
	invalidJSONBodyErrorMessage  = "request body must be valid JSON"
	missingFlagValueErrorFormat  = "missing value for %s"
	unsupportedMethodErrorFormat = "unsupported HTTP method %q"
)
