// Package access takes read or write access to a path away from the
// current user for the length of a test, the way chmod does on Unix and a
// deny entry does on Windows (Feature 020, research R-20). It is imported
// only from test files.
package access
