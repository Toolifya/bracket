package load

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

type listPackage struct {
	ImportPath string
	Dir        string
	Name       string
	Export     string
	GoFiles    []string
	CgoFiles   []string
	DepOnly    bool
	Error      *struct {
		Err string
	}
}

func list(dir string, deps bool) ([]listPackage, error) {
	args := []string{"list", "-e"}
	if deps {
		args = append(args, "-deps", "-export")
	}
	args = append(args, "-json", ".")

	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	var stderr strings.Builder
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}
		return nil, fmt.Errorf("go list %s: %s", dir, message)
	}

	decoder := json.NewDecoder(strings.NewReader(string(output)))
	var packages []listPackage
	for {
		var pkg listPackage
		if err := decoder.Decode(&pkg); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("decode go list output: %w", err)
		}
		packages = append(packages, pkg)
	}
	return packages, nil
}

func targetPackage(packages []listPackage) *listPackage {
	for i := range packages {
		if !packages[i].DepOnly && packages[i].Dir != "" {
			return &packages[i]
		}
	}
	return nil
}
