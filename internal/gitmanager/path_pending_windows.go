package gitmanager

// Until T111 brings source_windows.go, planoutput to Windows and
// allowlist_windows.go, these fail closed on Windows as on any other
// unsupported platform, with the v0.9.0 detail (F020-FR-020). T111 removes
// them one by one; nothing reaches them while windowsGitEnabled is false.

var errUnsupportedPlatform = inspectFailure(ReasonPlatformUnsupported, "%s", WindowsDeferral)

func readSource(scope string, path []byte, precedence uint64, _ *Budget) sourceRead {
	return failedSource(scope, path, precedence, SourceReadUnsupported)
}

func readTreeSource(scope string, path []byte, precedence uint64, _ *Budget) sourceRead {
	return failedSource(scope, path, precedence, SourceReadUnsupported)
}

// WritePlanOutput fails closed until plan outputs come to Windows (T111).
func WritePlanOutput(PlanOutputRequest, []byte) (string, *PlanRejection) {
	return "", reject(ReasonPlatformUnsupported, "%s", WindowsDeferral)
}

func readLiteralFile([]byte, string, int64) (FileContent, error) {
	return FileContent{}, errUnsupportedPlatform
}
