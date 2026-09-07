package repair

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/sirrobot01/decypharr/pkg/arr"
	"github.com/sirrobot01/decypharr/pkg/storage"
)

const orphanLibraryProbeTimeout = 8 * time.Second

// probeOrphanArrCandidate checks Arr library files that have no managed
// Decypharr entry. A dead symlink / empty FUSE dir / I/O error is HealthBroken
// so healBrokenEntry can DeleteFiles + SearchMissing.
func (r *Service) probeOrphanArrCandidate(ctx context.Context, runID string, c *candidate) *storage.EntryHealth {
	s := r.storage
	h, _ := s.GetEntryHealth(c.name)
	if h == nil {
		h = &storage.EntryHealth{EntryName: c.name}
	}
	previous := h.Status
	h.PreviousStatus = previous
	h.Status = storage.HealthRepairing
	h.ActiveRunID = runID
	h.Protocol = ""
	r.saveHealth(h)

	results := make([]fileResult, 0, len(c.contentMap))
	for _, cf := range c.contentMap {
		results = append(results, probeOrphanLibraryFile(ctx, cf))
	}

	broken := r.brokenFiles(c, results)
	final := rollupStatus(results)
	h.Status = final
	h.FileCount = len(results)
	h.BrokenFiles = broken
	h.BrokenCount = len(broken)
	h.LastCheckedAt = time.Now()
	h.NextCheckDueAt = h.LastCheckedAt.Add(r.recheckInterval())
	h.Dirty = false
	h.DirtyReason = ""
	h.ActiveRunID = ""
	h.PreviousStatus = ""
	switch final {
	case storage.HealthHealthy:
		h.LastOKAt = h.LastCheckedAt
		h.FailureReason = ""
	case storage.HealthBroken:
		h.LastFailedAt = h.LastCheckedAt
		h.FailureReason = topReason(broken)
	}
	r.saveHealth(h)
	return h
}

func probeOrphanLibraryFile(ctx context.Context, cf arr.ContentFile) fileResult {
	name := cf.TargetPath
	if name == "" {
		name = filepath.Base(cf.Path)
	}
	res := fileResult{name: name}
	if cf.Path == "" {
		res.broken = true
		res.reason = "library_missing"
		return res
	}

	pctx, cancel := context.WithTimeout(ctx, orphanLibraryProbeTimeout)
	defer cancel()

	type probe struct {
		err   error
		isDir bool
		empty bool
		n     int
	}
	ch := make(chan probe, 1)
	go func() {
		fi, err := os.Stat(cf.Path)
		if err != nil {
			ch <- probe{err: err}
			return
		}
		if fi.IsDir() {
			ents, err := os.ReadDir(cf.Path)
			ch <- probe{err: err, isDir: true, empty: err == nil && len(ents) == 0}
			return
		}
		f, err := os.Open(cf.Path)
		if err != nil {
			ch <- probe{err: err}
			return
		}
		defer f.Close()
		buf := make([]byte, 1)
		n, err := f.Read(buf)
		if n > 0 {
			ch <- probe{n: n}
			return
		}
		ch <- probe{err: err, n: n}
	}()

	select {
	case <-pctx.Done():
		res.broken = true
		res.reason = "library_read_timeout"
		return res
	case p := <-ch:
		if p.err != nil {
			if os.IsNotExist(p.err) {
				res.broken = true
				res.reason = "library_missing"
				return res
			}
			res.broken = true
			res.reason = "library_unreadable"
			return res
		}
		if p.isDir && p.empty {
			res.broken = true
			res.reason = "library_empty_dir"
			return res
		}
		if !p.isDir && p.n == 0 {
			res.broken = true
			res.reason = "library_empty_file"
			return res
		}
		res.healthy = true
		return res
	}
}
