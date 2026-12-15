//go:build !((darwin && !ios) || (linux && !android) || windows)

package configstore

func newPlatformStore(string) Store { return unsupportedStore{} }
