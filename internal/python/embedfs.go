// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Read-only filesystem mounts for the import machinery (phase 94).
//
// A host mounts an fs.FS (typically the root package's embedded Lib tree
// through fs.Sub) at an absolute virtual path with RegisterEmbeddedPath. The
// path hook in internal/importbootstrap/finder.go accepts the virtual path like a directory and
// returns an FS-backed FileFinder; the loader reads source from the FS and
// the module keeps the virtual path as __file__, __spec__.origin and the
// compiled code's filename.
//
// Recorded deviations from CPython 3.15:
//   - A mounted path is virtual: it is not a file or directory on disk, so
//     bare linecache lookups that call os.stat on the path cannot read it.
//     linecache through a module's loader (get_source) uses the FS loader.
//   - The embedded tree is read-only, so no .pyc cache is written and
//     __cached__ is never set for a module loaded from a mount.
package python

import (
	"io/fs"
	"path"
	"strings"
	"sync"
)

// embeddedMount is one read-only filesystem mount at an absolute virtual path.
type embeddedMount struct {
	// virtualPath is the cleaned slash-separated mount root.
	virtualPath string
	// fsys is the filesystem rooted at the mount; relative paths inside it
	// use forward slashes and fs.ValidPath rules.
	fsys fs.FS
}

// embeddedMounts is the process-wide mount registry. Mounts are immutable
// after registration and shared by every context; embed.FS and fstest.MapFS
// are safe for concurrent reads.
var embeddedMounts struct {
	sync.RWMutex
	byPath map[string]embeddedMount
}

// CleanVirtualPath normalizes virtualPath to an absolute slash-separated
// path with no trailing slash (except the root "/").
func CleanVirtualPath(virtualPath string) string {
	return path.Clean("/" + strings.TrimPrefix(virtualPath, "/"))
}

// cleanVirtualPath is the core-internal spelling of CleanVirtualPath.
func cleanVirtualPath(virtualPath string) string {
	return CleanVirtualPath(virtualPath)
}

// RegisterEmbeddedPath mounts fsys at virtualPath for every py.Context.
//
// virtualPath is an absolute slash path such as /lib/python3.15; leading
// slashes are added if missing and path.Clean removes trailing slashes.
// Relative paths inside fsys use forward slashes. Registering the same path
// again replaces the earlier mount. It panics if virtualPath is empty or
// fsys is nil: callers pass a constant mount path and a non-nil fs.FS, and a
// nil filesystem would only fail later with a confusing import error.
//
// RegisterEmbeddedPath is safe to call before any context is created and
// from multiple goroutines; the mount table is read under a lock.
func RegisterEmbeddedPath(virtualPath string, fsys fs.FS) {
	if virtualPath == "" {
		panic("py: RegisterEmbeddedPath called with an empty virtual path")
	}
	if fsys == nil {
		panic("py: RegisterEmbeddedPath called with a nil fs.FS")
	}
	clean := cleanVirtualPath(virtualPath)
	embeddedMounts.Lock()
	if embeddedMounts.byPath == nil {
		embeddedMounts.byPath = make(map[string]embeddedMount)
	}
	embeddedMounts.byPath[clean] = embeddedMount{virtualPath: clean, fsys: fsys}
	embeddedMounts.Unlock()
}

// UnregisterEmbeddedPath removes the mount at virtualPath, or does nothing
// when none is registered. It is the counterpart of RegisterEmbeddedPath for
// hosts and tests that mount a filesystem for a scope and then remove it.
func UnregisterEmbeddedPath(virtualPath string) {
	clean := CleanVirtualPath(virtualPath)
	embeddedMounts.Lock()
	delete(embeddedMounts.byPath, clean)
	embeddedMounts.Unlock()
}

// unregisterEmbeddedPath is the core-internal spelling of
// UnregisterEmbeddedPath.
func unregisterEmbeddedPath(virtualPath string) {
	UnregisterEmbeddedPath(virtualPath)
}

// lookupEmbeddedMount returns the longest-prefix mount covering virtualPath,
// the path of virtualPath relative to that mount ("." for the mount root
// itself), and whether a mount matched.
//
// virtualPath must be an absolute slash path; a relative path never matches.
func lookupEmbeddedMount(virtualPath string) (embeddedMount, string, bool) {
	if !strings.HasPrefix(virtualPath, "/") {
		return embeddedMount{}, "", false
	}
	clean := cleanVirtualPath(virtualPath)
	embeddedMounts.RLock()
	defer embeddedMounts.RUnlock()
	var best embeddedMount
	bestLen := -1
	for p, mount := range embeddedMounts.byPath {
		matched := clean == p
		if !matched && p == "/" {
			matched = true
		}
		if !matched && strings.HasPrefix(clean, p+"/") {
			matched = true
		}
		if matched && len(p) > bestLen {
			best = mount
			bestLen = len(p)
		}
	}
	if bestLen < 0 {
		return embeddedMount{}, "", false
	}
	rel, ok := relativeToVirtualRoot(best.virtualPath, clean)
	if !ok {
		return embeddedMount{}, "", false
	}
	return best, rel, true
}

// embeddedPathMounted reports whether an exact mount is registered at
// virtualPath (not merely a parent mount covering it).
func embeddedPathMounted(virtualPath string) bool {
	return EmbeddedPathMounted(virtualPath)
}

// EmbeddedPathMounted reports whether an exact mount is registered at
// virtualPath (not merely a parent mount covering it).
func EmbeddedPathMounted(virtualPath string) bool {
	clean := CleanVirtualPath(virtualPath)
	embeddedMounts.RLock()
	_, ok := embeddedMounts.byPath[clean]
	embeddedMounts.RUnlock()
	return ok
}

// LookupEmbeddedMount returns the filesystem and virtual mount root covering
// virtualPath together with virtualPath's path relative to that mount ("."
// for the mount root itself) and whether a mount matched.
//
// virtualPath must be an absolute slash path; a relative path never matches.
// The import pipeline's FileFinder and SourceFileLoader use it to serve the
// embedded standard library mounts registered with RegisterEmbeddedPath.
func LookupEmbeddedMount(virtualPath string) (fsys fs.FS, mountRoot, rel string, ok bool) {
	mount, rel, ok := lookupEmbeddedMount(virtualPath)
	if !ok {
		return nil, "", "", false
	}
	return mount.fsys, mount.virtualPath, rel, true
}

// relativeToVirtualRoot maps virtualPath under the virtual mount root to the
// slash-separated path inside the mounted fs.FS. The root itself maps to ".",
// matching fs.FS's root path.
func relativeToVirtualRoot(root, virtualPath string) (string, bool) {
	return RelativeToVirtualRoot(root, virtualPath)
}

// RelativeToVirtualRoot maps virtualPath under the virtual mount root to the
// slash-separated path inside the mounted fs.FS. The root itself maps to ".",
// matching fs.FS's root path.
func RelativeToVirtualRoot(root, virtualPath string) (string, bool) {
	clean := CleanVirtualPath(virtualPath)
	if clean == root {
		return ".", true
	}
	if root == "/" {
		return strings.TrimPrefix(clean, "/"), true
	}
	prefix := root + "/"
	if !strings.HasPrefix(clean, prefix) {
		return "", false
	}
	return strings.TrimPrefix(clean, prefix), true
}
