package activity

import (
	"context"
	"errors"
	"io"
	"os"
	"regexp"
	"runtime"
	"sort"
	"time"

	"github.com/steveyegge/beads/internal/lockfile"
)

const PendingDirectory = "activity-pending"
const MaxPending = 128
const MaxBatch = 64

var ErrBufferDisabled = errors.New("buffered activity opt-in is missing in Dolt; pending observations retained")

var pendingName = regexp.MustCompile(`^[a-f0-9]{64}\.json$`)

// Pending holds only already-filtered envelopes. Callers hold the queue lock
// for admission, file reads and acknowledgement, and the drain lock across
// the Dolt transaction. Lock files live as long as the queue directory.
type Pending struct {
	root    *os.Root
	dir     *os.File
	binding string
}

func OpenPending(beadsDir, binding string, create bool) (*Pending, error) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		return nil, errors.New("activity buffering requires macOS or Linux with local directory syncing")
	}
	workspace, err := os.OpenRoot(beadsDir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = workspace.Close() }()
	if create {
		err := workspace.Mkdir(PendingDirectory, 0700)
		if err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		parent, err := workspace.Open(".")
		if err != nil {
			return nil, err
		}
		if err := errors.Join(parent.Sync(), parent.Close()); err != nil {
			return nil, err
		}
	}
	info, err := workspace.Lstat(PendingDirectory)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode().Perm() != 0700 {
		return nil, errors.New("activity pending directory must be private and physical")
	}
	root, err := workspace.OpenRoot(PendingDirectory)
	if err != nil {
		return nil, err
	}
	dir, err := root.Open(".")
	if err == nil {
		var opened os.FileInfo
		opened, err = dir.Stat()
		if err == nil && os.SameFile(info, opened) {
			return &Pending{root: root, dir: dir, binding: binding}, nil
		}
		_ = dir.Close()
	}
	_ = root.Close()
	return nil, errors.New("activity pending directory identity could not be verified")
}

func (p *Pending) Close() { _ = errors.Join(p.dir.Close(), p.root.Close()) }

func (p *Pending) lock(ctx context.Context, name string, wait bool) (*os.File, error) {
	file, err := p.root.OpenFile(name, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	entry, entryErr := p.root.Lstat(name)
	if err != nil || entryErr != nil || !entry.Mode().IsRegular() || !os.SameFile(info, entry) || info.Mode().Perm() != 0600 {
		_ = file.Close()
		return nil, errors.New("activity pending lock must be a private regular file")
	}
	for ctx.Err() == nil {
		err = lockfile.FlockExclusiveNonBlocking(file)
		if err == nil {
			return file, nil // Closing releases the advisory lock.
		}
		if !wait || !lockfile.IsLocked(err) {
			_ = file.Close()
			return nil, err
		}
		timer := time.NewTimer(10 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
		case <-timer.C:
		}
	}
	_ = file.Close()
	return nil, ctx.Err()
}

func (p *Pending) QueueLock(ctx context.Context) (*os.File, error) {
	return p.lock(ctx, "queue.lock", true)
}

func (p *Pending) DrainLock(ctx context.Context, wait bool) (*os.File, error) {
	return p.lock(ctx, "drain.lock", wait)
}

func (p *Pending) Enabled() (bool, error) {
	value, err := p.load("enabled")
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if value != p.binding {
		return false, errors.New("invalid activity pending opt-in")
	}
	ignore, err := p.load(".gitignore")
	if err != nil || ignore != "*\n" {
		return false, errors.New("activity pending directory has no local ignore protection")
	}
	return true, nil
}

func (p *Pending) SetEnabled(enabled bool) error {
	if !enabled {
		err := p.root.Remove("enabled")
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return p.dir.Sync()
	}
	exists, err := p.Enabled()
	if err != nil || exists {
		return err
	}
	if err := p.publish(".gitignore", "*\n"); err != nil {
		return err
	}
	return p.publish("enabled", p.binding)
}

func (p *Pending) names() ([]string, error) {
	dir, err := p.root.Open(".")
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	entries, err := dir.ReadDir(MaxPending + 6)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		switch name {
		case "enabled", "queue.lock", "drain.lock", "staging", ".gitignore":
		default:
			if !pendingName.MatchString(name) || !entry.Type().IsRegular() {
				return nil, errors.New("invalid activity pending file")
			}
			names = append(names, name)
		}
	}
	if len(names) > MaxPending || len(entries) >= MaxPending+6 {
		return nil, errors.New("activity pending capacity exceeded")
	}
	sort.Strings(names)
	return names, nil
}

func (p *Pending) Count() (int, error) {
	names, err := p.names()
	return len(names), err
}

func (p *Pending) publish(name, content string) error {
	// The queue lock serializes publishers. A previous crash may leave this
	// sole scratch name; its contents were never acknowledged.
	if err := p.root.Remove("staging"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	file, err := p.root.OpenFile("staging", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = io.WriteString(file, content)
	if err == nil {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err != nil {
		return err
	}
	if err := p.root.Rename("staging", name); err != nil {
		return err
	}
	return p.dir.Sync()
}

func (p *Pending) load(name string) (string, error) {
	info, err := p.root.Lstat(name)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || info.Size() > MaxRecord {
		return "", errors.New("invalid activity pending envelope file")
	}
	file, err := p.root.Open(name)
	if err != nil {
		return "", err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, MaxRecord+1))
	return string(raw), err
}

func (p *Pending) Enqueue(event Event) error {
	_, value, err := event.EncodeEnvelope()
	if err != nil {
		return err
	}
	name := event.ID + ".json"
	prior, err := p.load(name)
	if err == nil {
		if err := event.CheckRetry(prior); err != nil {
			return err
		}
		return p.dir.Sync()
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	count, err := p.Count()
	if err != nil {
		return err
	}
	if count == MaxPending {
		return errors.New("activity pending capacity reached")
	}
	return p.publish(name, value)
}

func (p *Pending) Batch() ([]Event, error) {
	names, err := p.names()
	if err != nil {
		return nil, err
	}
	names = names[:min(len(names), MaxBatch)]
	batch := make([]Event, 0, len(names))
	for _, name := range names {
		raw, err := p.load(name)
		if err != nil {
			return nil, err
		}
		event, err := decodeEvent(Prefix+"event/"+name[:64], raw)
		if err != nil {
			return nil, err
		}
		batch = append(batch, event)
	}
	return batch, nil
}

func (p *Pending) Acknowledge(batch []Event) error {
	for _, event := range batch {
		if err := p.root.Remove(event.ID + ".json"); err != nil {
			return err
		}
	}
	return p.dir.Sync()
}
