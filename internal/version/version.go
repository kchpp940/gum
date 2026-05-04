// Package version provides version information for gum.
package version

var (
	Version   = "unknown"
	CommitSHA = ""
)

func SetVersion(v, sha string) {
	Version = v
	CommitSHA = sha
}

func GetVersion() string {
	return Version
}

func GetCommitSHA() string {
	return CommitSHA
}
