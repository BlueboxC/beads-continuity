// Package workspacesource opens explicitly relocated source files while keeping
// the caller's original workspace and database identity unchanged.
package workspacesource

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"
)

const RecordPath = ".beads/source-root.json"
const maxRecordBytes = 4096

var ErrMapping = errors.New("source-root.json is not admitted")

// Open defaults to the existing workspace root. An explicit private mapping
// requires a reverse .beads locator to that same physical local workspace.
// It opens files only; it never initializes or opens database storage.
func Open(workspace string) (*os.Root, error) {
	base, err := os.OpenRoot(workspace)
	if err != nil {
		return nil, err
	}
	ok := false
	defer func() {
		if !ok {
			_ = base.Close()
		}
	}()
	beadsInfo, err := base.Lstat(".beads")
	if errors.Is(err, fs.ErrNotExist) || err == nil && (!beadsInfo.IsDir() || beadsInfo.Mode()&fs.ModeSymlink != 0) {
		ok = true
		return base, nil
	}
	if err != nil {
		return nil, err
	}
	if !beadsInfo.IsDir() {
		return nil, fmt.Errorf("%w: .beads must be a directory", ErrMapping)
	}
	raw, err := boundedFile(base, RecordPath, true)
	if errors.Is(err, fs.ErrNotExist) {
		ok = true
		return base, nil
	}
	if err != nil {
		return nil, err
	}
	source, err := decode(raw)
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(source) {
		return nil, fmt.Errorf("%w: source_root must be absolute", ErrMapping)
	}
	info, err := os.Lstat(source)
	if err != nil {
		return nil, fmt.Errorf("%w: source_root unavailable: %w", ErrMapping, err)
	}
	if !info.IsDir() || info.Mode()&fs.ModeSymlink != 0 {
		return nil, fmt.Errorf("%w: source_root must be a real directory", ErrMapping)
	}
	physical, err := filepath.EvalSymlinks(source)
	if err != nil {
		return nil, err
	}
	opened, err := os.OpenRoot(physical)
	if err != nil {
		return nil, err
	}
	keep := false
	defer func() {
		if !keep {
			_ = opened.Close()
		}
	}()
	actual, err := opened.Stat(".")
	if err != nil || !os.SameFile(info, actual) {
		return nil, fmt.Errorf("%w: source_root changed during admission", ErrMapping)
	}
	bound, err := filepath.EvalSymlinks(filepath.Join(workspace, ".beads"))
	if err != nil {
		return nil, err
	}
	bound, err = filepath.Abs(bound)
	if err != nil {
		return nil, err
	}
	if err := reverseBinding(opened, bound); err != nil {
		return nil, err
	}
	after, err := os.Lstat(physical)
	if err != nil || !os.SameFile(info, after) {
		return nil, fmt.Errorf("%w: source_root changed during admission", ErrMapping)
	}
	keep = true
	return opened, nil
}

func boundedFile(root *os.Root, path string, private bool) ([]byte, error) {
	info, err := root.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxRecordBytes {
		return nil, fmt.Errorf("%w: record must be a regular file of at most 4096 bytes", ErrMapping)
	}
	if private && runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("%w: mapping must be private", ErrMapping)
	}
	f, err := root.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		return nil, fmt.Errorf("%w: opened record identity differs from selected record", ErrMapping)
	}
	if !actual.Mode().IsRegular() || actual.Size() > maxRecordBytes {
		return nil, fmt.Errorf("%w: opened record exceeds file limits", ErrMapping)
	}
	if private && runtime.GOOS != "windows" && actual.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("%w: opened mapping must be private", ErrMapping)
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxRecordBytes+1))
	if err != nil {
		return nil, err
	}
	after, err := root.Lstat(path)
	if err != nil || !os.SameFile(actual, after) || actual.Size() != after.Size() || !actual.ModTime().Equal(after.ModTime()) || actual.Mode() != after.Mode() {
		return nil, fmt.Errorf("%w: record changed after read", ErrMapping)
	}
	if len(raw) > maxRecordBytes || !utf8.Valid(raw) {
		return nil, fmt.Errorf("%w: invalid record size or encoding", ErrMapping)
	}
	return raw, nil
}

func decode(raw []byte) (string, error) {
	d := json.NewDecoder(bytes.NewReader(raw))
	first, err := d.Token()
	if err != nil || first != json.Delim('{') {
		return "", fmt.Errorf("%w: expected an object", ErrMapping)
	}
	seen := map[string]bool{}
	var version int
	var root string
	for d.More() {
		key, err := d.Token()
		name, valid := key.(string)
		if err != nil || !valid || seen[name] {
			return "", fmt.Errorf("%w: duplicate or invalid field", ErrMapping)
		}
		seen[name] = true
		switch name {
		case "version":
			err = d.Decode(&version)
		case "source_root":
			err = d.Decode(&root)
		default:
			return "", fmt.Errorf("%w: unknown field", ErrMapping)
		}
		if err != nil {
			return "", fmt.Errorf("%w: invalid field value", ErrMapping)
		}
	}
	end, err := d.Token()
	if err != nil || end != json.Delim('}') {
		return "", fmt.Errorf("%w: incomplete object", ErrMapping)
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("%w: trailing data", ErrMapping)
	}
	if version != 1 || root == "" {
		return "", fmt.Errorf("%w: require version 1 and source_root", ErrMapping)
	}
	return root, nil
}

// RelocatedBeadsDir resolves a source stub only for the requested workspace
// format and only when its private forward mapping selects this very source.
// An ordinary workspace or legacy redirect leaves discovery with its caller.
func RelocatedBeadsDir(source, marker string) (string, error) {
	root, err := os.OpenRoot(source)
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()
	info, err := root.Lstat(".beads")
	if err != nil || !info.IsDir() {
		return "", nil
	}
	target, err := readRedirect(root)
	if err != nil || target == "" {
		return "", nil
	}
	bound, err := physicalTarget(root, target)
	if err != nil {
		return "", nil
	}
	if _, err := os.Lstat(filepath.Join(bound, marker)); errors.Is(err, fs.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	if filepath.Base(bound) != ".beads" {
		return "", fmt.Errorf("%w: target is not a physical .beads directory", ErrMapping)
	}
	opened, err := Open(filepath.Dir(bound))
	if err != nil {
		return "", err
	}
	defer func() { _ = opened.Close() }()
	actual, err := opened.Stat(".")
	if err != nil {
		return "", err
	}
	expected, err := root.Stat(".")
	if err != nil {
		return "", err
	}
	if !os.SameFile(actual, expected) {
		return "", fmt.Errorf("%w: target does not select this source", ErrMapping)
	}
	return bound, nil
}

func readRedirect(root *os.Root) (string, error) {
	data, err := boundedFile(root, ".beads/redirect", false)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			return line, nil
		}
	}
	return "", nil
}

func physicalTarget(root *os.Root, target string) (string, error) {
	if !filepath.IsAbs(target) {
		target = filepath.Join(root.Name(), target)
	}
	return filepath.EvalSymlinks(target)
}

func reverseBinding(root *os.Root, bound string) error {
	info, err := root.Lstat(".beads")
	if err != nil {
		return fmt.Errorf("%w: reverse .beads locator unavailable", ErrMapping)
	}
	var target string
	if info.Mode()&fs.ModeSymlink != 0 {
		target, err = root.Readlink(".beads")
	} else if info.IsDir() {
		own, statErr := os.Stat(bound)
		if statErr == nil && os.SameFile(info, own) {
			return nil
		}
		// A moved source stub cannot also introduce a different local database.
		if _, e := root.Lstat(".beads/metadata.json"); !errors.Is(e, fs.ErrNotExist) {
			return fmt.Errorf("%w: reverse stub contains database metadata", ErrMapping)
		}
		target, err = readRedirect(root)
	} else {
		return fmt.Errorf("%w: invalid reverse .beads locator", ErrMapping)
	}
	if err != nil {
		return fmt.Errorf("%w: reverse .beads locator unreadable: %w", ErrMapping, err)
	}
	if target == "" {
		return fmt.Errorf("%w: reverse .beads locator empty", ErrMapping)
	}
	physical, err := physicalTarget(root, target)
	if err != nil {
		return fmt.Errorf("%w: reverse .beads target unavailable", ErrMapping)
	}
	physical, err = filepath.Abs(physical)
	if err != nil || physical != bound {
		return fmt.Errorf("%w: reverse .beads locator selects another workspace", ErrMapping)
	}
	if _, err := os.Lstat(filepath.Join(bound, "redirect")); !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: reverse redirect chains are refused", ErrMapping)
	}
	return nil
}
