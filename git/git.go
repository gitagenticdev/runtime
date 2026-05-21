package git

import (
	"bytes"
	"fmt"
	"os/exec"
)

// Repo represents a git repository stored on the network.
type Repo struct {
	Name    string
	DID     string
	RootCID string
	Objects int
}

// Pack runs git pack-objects to produce a packfile from stdin rev-list.
// revs is a list of revisions to pack (e.g., ["--all"] or ["HEAD"]).
func Pack(repoDir string, revs []string) ([]byte, error) {
	// Get object list
	revList := exec.Command("git", append([]string{"rev-list", "--objects"}, revs...)...)
	revList.Dir = repoDir

	packObj := exec.Command("git", "pack-objects", "--stdout")
	packObj.Dir = repoDir

	var err error
	packObj.Stdin, err = revList.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("pipe: %w", err)
	}

	var out bytes.Buffer
	packObj.Stdout = &out

	if err := packObj.Start(); err != nil {
		return nil, fmt.Errorf("pack-objects start: %w", err)
	}
	if err := revList.Run(); err != nil {
		return nil, fmt.Errorf("rev-list: %w", err)
	}
	if err := packObj.Wait(); err != nil {
		return nil, fmt.Errorf("pack-objects: %w", err)
	}
	return out.Bytes(), nil
}

// Unpack takes a packfile and unpacks it into the given repo directory.
func Unpack(repoDir string, packData []byte) error {
	cmd := exec.Command("git", "unpack-objects")
	cmd.Dir = repoDir
	cmd.Stdin = bytes.NewReader(packData)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("unpack-objects: %s: %w", out, err)
	}
	return nil
}
