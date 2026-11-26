package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/apple/pkl-go/pkl"
)

func main() {
	client, err := pkl.NewExternalReaderClient(pkl.WithExternalClientResourceReader(sopsReader{}))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Run(); err != nil {
		log.Fatal(err)
	}
}

type sopsReader struct{}

var _ pkl.ResourceReader = sopsReader{}

func (sopsReader) Scheme() string { return "sops" }

func (sopsReader) HasHierarchicalUris() bool { return true }

func (sopsReader) IsGlobbable() bool { return false }

func (sopsReader) ListElements(url.URL) ([]pkl.PathElement, error) {
	return nil, fmt.Errorf("sops resources do not support globbing")
}

func (sopsReader) Read(uri url.URL) ([]byte, error) {
	path, err := resourcePath(uri)
	if err != nil {
		return nil, err
	}

	args := []string{"decrypt"}
	if uri.Fragment != "" {
		args = append(args, "--output-type", "json")
	}
	// The absolute path cannot be interpreted as a SOPS option or as stdin.
	data, err := exec.Command("sops", append(args, "--", path)...).Output()
	if err != nil {
		// SOPS diagnostics can include file contents. Keep them out of Pkl errors.
		return nil, fmt.Errorf("cannot decrypt %q with sops: %w", path, err)
	}
	if uri.Fragment == "" {
		return data, nil
	}
	return selectValue(data, uri.Fragment)
}

func resourcePath(uri url.URL) (string, error) {
	if uri.User != nil || uri.RawQuery != "" || uri.ForceQuery || uri.Port() != "" {
		return "", fmt.Errorf("expected a local SOPS path without URI options")
	}

	path := uri.Path
	if uri.Opaque != "" {
		var err error
		path, err = url.PathUnescape(uri.Opaque)
		if err != nil {
			return "", err
		}
	}
	if uri.Host != "" {
		// Match the hpkl convention: sops://dir/file is relative to the working directory.
		path = uri.Host + path
	}
	if path == "" {
		return "", fmt.Errorf("missing SOPS file path")
	}
	return filepath.Abs(filepath.FromSlash(path))
}

func selectValue(data []byte, fragment string) ([]byte, error) {
	value := json.RawMessage(bytes.TrimSpace(data))
	if !json.Valid(value) {
		return nil, fmt.Errorf("SOPS did not return a single JSON value")
	}

	for _, token := range strings.Split(strings.TrimPrefix(fragment, "/"), "/") {
		key := strings.NewReplacer("~1", "/", "~0", "~").Replace(token)
		switch value[0] {
		case '{':
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(value, &fields); err != nil {
				return nil, fmt.Errorf("cannot read SOPS object")
			}
			value = fields[key]
		case '[':
			var items []json.RawMessage
			if err := json.Unmarshal(value, &items); err != nil {
				return nil, fmt.Errorf("cannot read SOPS array")
			}
			index, err := strconv.Atoi(key)
			if err != nil || index < 0 || index >= len(items) || strconv.Itoa(index) != key {
				return nil, fmt.Errorf("invalid SOPS array index %q", key)
			}
			value = items[index]
		default:
			return nil, fmt.Errorf("cannot descend into a scalar SOPS value")
		}
		if len(value) == 0 {
			return nil, fmt.Errorf("SOPS object has no key %q", key)
		}
	}

	if value[0] == '"' {
		var decoded string
		if err := json.Unmarshal(value, &decoded); err != nil {
			return nil, fmt.Errorf("cannot decode SOPS string")
		}
		return []byte(decoded), nil
	}
	return value, nil
}
