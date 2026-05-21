// Package git implements the git protocol handler over IPFS.
//
// Git objects (commits, trees, blobs) are stored as content-addressed
// IPFS blocks. A repo's "ref" is a CID signed by the owner's DID.
package git

// Repo represents a git repository stored on IPFS.
type Repo struct {
	Name    string
	DID     string
	RootCID string
	Objects int
}

// Pack walks the repo's object graph and returns the root CID after pinning.
// TODO: real implementation using go-git + go-ipfs-api.
func Pack(_ *Repo) (string, error) {
	return "bafkreiplaceholder", nil
}

// Unpack fetches a repo by CID and writes objects to the local working dir.
// TODO: real implementation.
func Unpack(_ string, _ string) error {
	return nil
}
