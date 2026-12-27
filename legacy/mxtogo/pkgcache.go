package mxtogo

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"moxie/loader"
)

// PackageCache stores one emitted package directory per content address.
//
// The address is derived from the SOURCES: the package's own file hashes, the addresses of
// the packages it imports, the emitter's fingerprint and a salt naming the target and the flag
// set. Nothing is keyed on the emitted bytes, so a nondeterministic emission can only cost a
// Go rebuild - it can never hand back the wrong package.
type PackageCache struct {
	Root string
	Tool string
	Salt string
	// Keys maps an import path to the address its emitted form is stored under. A package
	// whose dependency has no key is not cached: it cannot be addressed.
	Keys map[string]string
	// dirs records where each package was emitted to. emitProgram decides that path - a
	// tested package and an extra program's main are not at outDir/<import path> - so the
	// address is paired with the directory the emitter actually used.
	dirs map[string]string
	// restored records the addresses that came from the cache.
	restored map[string]bool
	// Stored records the directories already written, so a package emitted twice in one
	// build is copied once.
	Stored map[string]bool
	// Counts for the verbose report.
	Restored int
	Emitted  int
}

// NewPackageCache returns a cache rooted at dir. A tool or salt that does not name the exact
// emitter and target must not be reused, so both are part of every address.
func NewPackageCache(dir, tool, salt string) *PackageCache {
	return &PackageCache{
		Root:   dir,
		Tool:   tool,
		Salt:   salt,
		Keys:     map[string]string{},
		Stored:   map[string]bool{},
		dirs:     map[string]string{},
		restored: map[string]bool{},
	}
}

// key is the content address of one package, or "" when it cannot be addressed.
func (c *PackageCache) key(p *Program, pkg *loader.Package) string {
	if c == nil || pkg == nil {
		return ""
	}
	h := sha256.New()
	fmt.Fprintf(h, "tool=%s\ntarget=%s/%s/%s\nsalt=%s\npath=%s\n",
		c.Tool, p.Target, p.GOOS, p.GOARCH, c.Salt, pkg.ImportPath)

	var files []string
	for _, f := range pkg.Files {
		name := p.Fset.Position(f.Pos()).Filename
		if strings.HasPrefix(name, "<moxie:") {
			continue
		}
		files = append(files, name)
	}
	sort.Strings(files)
	for _, name := range files {
		sum, ok := pkg.FileHashes[name]
		if !ok {
			// A file whose hash the loader did not record cannot be addressed, and a
			// silently stale package is worse than a slow build.
			return ""
		}
		fmt.Fprintf(h, "file=%s:%x\n", name, sum)
	}

	deps := append([]string(nil), pkg.Imports...)
	sort.Strings(deps)
	for _, d := range deps {
		if _, native := nativeImports[d]; native {
			continue
		}
		k, ok := c.Keys[d]
		if !ok {
			return ""
		}
		fmt.Fprintf(h, "dep=%s:%s\n", d, k)
	}
	return hex.EncodeToString(h.Sum(nil)[:16])
}

// dir is where the package with this address lives in the cache.
func (c *PackageCache) dir(key string) string {
	return filepath.Join(c.Root, key[:2], key)
}

// Restore copies a cached package into dir and reports whether it was there.
func (c *PackageCache) Restore(key, dir string) bool {
	if c == nil || key == "" {
		return false
	}
	if _, err := os.Stat(c.dir(key)); err != nil {
		return false
	}
	if _, err := copyTreeCount(c.dir(key), dir); err != nil {
		// A cache that cannot be read is a cache miss, not a failure.
		fmt.Fprintf(os.Stderr, "mxtogo: package cache unreadable (%s): %v\n", key[:12], err)
		os.RemoveAll(c.dir(key))
		return false
	}
	c.Restored++
	c.restored[key] = true
	return true
}

// store copies an emitted package directory into the cache.
func (c *PackageCache) store(key, dir string) {
	if c == nil || key == "" || c.Stored[key] {
		return
	}
	c.Stored[key] = true
	dst := c.dir(key)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return
	}
	tmp := dst + ".tmp"
	os.RemoveAll(tmp)
	if err := copyTree(dir, tmp); err != nil {
		os.RemoveAll(tmp)
		return
	}
	os.RemoveAll(dst)
	if err := os.Rename(tmp, dst); err != nil {
		os.RemoveAll(tmp)
	}
}

// flush stores every package that was emitted rather than restored.
func (c *PackageCache) flush() {
	if c == nil {
		return
	}
	for key, dir := range c.dirs {
		if c.restored[key] {
			continue
		}
		c.store(key, dir)
		c.Emitted++
	}
}
