package mxtogo

// The transpiled-source cache.
//
// Emission is deterministic: the same inputs produce byte-identical Go. That is
// what makes a cache safe, and it is also what lets Go's own build cache do the
// compile half: unchanged emitted files are not recompiled.
//
// What the cache saves is the EMIT itself - loading, type-checking and walking
// the whole program costs ~4 s for a program that imports a slice of the
// stdlib, while the warm `go build` after it is 0.4 s.
//
// The key is the input closure, not just the program's own files. A previous
// run records every file the loader read (every package's syntax files) and
// every package directory's listing; a later run re-hashes those and calls it a
// hit only when all of them are unchanged. A file ADDED to a package is caught
// by the listing hash, and a changed import is caught by the file hash, so no
// parse is needed to decide.

import (
	"io"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Cache is the on-disk store: state files that describe the last build of a
// scope, and one directory of emitted Go per closure key.
type Cache struct {
	Root string
}

// CacheRoot resolves the cache directory: the flag wins, then
// MOXIE_MXTOGO_CACHE, then $XDG_CACHE_HOME/mxtogo, then ~/.cache/mxtogo.
func CacheRoot(flagValue string) (string, error) {
	if flagValue != "" {
		return filepath.Abs(flagValue)
	}
	if v := os.Getenv("MOXIE_MXTOGO_CACHE"); v != "" {
		return filepath.Abs(v)
	}
	if v := os.Getenv("XDG_CACHE_HOME"); v != "" {
		return filepath.Join(v, "mxtogo"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("mxtogo: no cache directory: %w", err)
	}
	return filepath.Join(home, ".cache", "mxtogo"), nil
}

// FileHash is one input file and the hash of its contents.
type FileHash struct {
	Path string `json:"path"`
	Sum  string `json:"sum"`
}

// DirListing is one directory the load read, hashed over its entry names so an
// added or removed file invalidates the entry even when no known file changed.
type DirListing struct {
	Dir string `json:"dir"`
	Sum string `json:"sum"`
}

// Inputs is everything an emission depends on, recorded after a real emit.
type Inputs struct {
	Tool   string       `json:"tool"`
	Dir    string       `json:"dir"`
	Target string       `json:"target"`
	GOOS   string       `json:"goos"`
	GOARCH string       `json:"goarch"`
	Test   bool         `json:"test"`
	All    bool         `json:"all"`
	Root   string       `json:"root"`
	Path   string       `json:"path"`
	Files  []FileHash   `json:"files"`
	Dirs   []DirListing `json:"dirs"`
}

// Key is the content address of the whole input set.
func (in *Inputs) Key() (string, error) {
	// Dirs and Files are sorted when collected, so a plain encoding is stable.
	b, err := json.Marshal(in)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// Mismatch explains why these inputs no longer describe the tree, or "" when
// they still do. The tool and the flag set are compared first because that is
// the cheap and the common invalidator.
func (in *Inputs) Mismatch(tool, dir, target, goos, goarch, root, path string, test, all bool) string {
	switch {
	case in.Tool != tool:
		return "mxtogo was rebuilt"
	case in.Dir != dir:
		return "different program directory"
	case in.Target != target || in.GOOS != goos || in.GOARCH != goarch:
		return "different target"
	case in.Root != root || in.Path != path:
		return "different MOXIEROOT or MOXIEPATH"
	case in.Test != test || in.All != all:
		return "different package set"
	}
	for _, f := range in.Files {
		sum, err := hashFile(f.Path)
		if err != nil {
			return "input unreadable: " + f.Path
		}
		if sum != f.Sum {
			return "changed: " + f.Path
		}
	}
	for _, d := range in.Dirs {
		sum, err := hashDir(d.Dir)
		if err != nil {
			return "directory unreadable: " + d.Dir
		}
		if sum != d.Sum {
			return "directory changed: " + d.Dir
		}
	}
	return ""
}

// CollectClosure reports the files and directories a loaded program read. The
// loader hands every package its syntax files, so the file list is exact; the
// directories are the distinct parent directories of those files.
//
// A package with no directory is synthetic: the predeclared builtins are
// injected under a name like "<moxie:builtins>" that is not a file. Their real
// source is the toolchain's src/builtin, so that file is recorded instead, and a
// change to the builtin set still invalidates the entry.
func CollectClosure(p *Program, root string) (files, dirs []string) {
	seenFile := make(map[string]bool)
	seenDir := make(map[string]bool)
	synthetic := false
	add := func(name string) {
		// The loader injects the predeclared builtins into every package under
		// a name like "<moxie:builtins>": that is a position, not a file.
		if name == "" || strings.HasPrefix(name, "<") || seenFile[name] {
			return
		}
		seenFile[name] = true
		files = append(files, name)
		d := filepath.Dir(name)
		if !seenDir[d] {
			seenDir[d] = true
			dirs = append(dirs, d)
		}
	}
	for _, pkg := range p.Packages() {
		if pkg.Dir == "" {
			synthetic = true
			continue
		}
		for _, f := range pkg.Files {
			add(p.Fset.Position(f.Pos()).Filename)
		}
	}
	if synthetic && root != "" {
		builtin := filepath.Join(root, "src", "builtin", "builtin.mx")
		if _, err := os.Stat(builtin); err == nil {
			add(builtin)
		}
	}
	sort.Strings(files)
	sort.Strings(dirs)
	return files, dirs
}

// Record turns the loaded program into Inputs for the next run's check.
func Record(p *Program, tool, dir, target, goos, goarch, root, path string, test, all bool) (*Inputs, error) {
	files, dirs := CollectClosure(p, root)
	in := &Inputs{
		Tool:   tool,
		Dir:    dir,
		Target: target,
		GOOS:   goos,
		GOARCH: goarch,
		Test:   test,
		All:    all,
		Root:   root,
		Path:   path,
	}
	for _, f := range files {
		sum, err := hashFile(f)
		if err != nil {
			return nil, err
		}
		in.Files = append(in.Files, FileHash{Path: f, Sum: sum})
	}
	for _, d := range dirs {
		sum, err := hashDir(d)
		if err != nil {
			return nil, err
		}
		in.Dirs = append(in.Dirs, DirListing{Dir: d, Sum: sum})
	}
	return in, nil
}

// ToolFingerprint identifies the running binary: a rebuilt mxtogo can emit
// different Go from the same sources, so its identity is part of the key.
func ToolFingerprint() string {
	exe, err := os.Executable()
	if err != nil {
		return "unknown"
	}
	f, err := os.Open(exe)
	if err != nil {
		return "unknown"
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "unknown"
	}
	// The content, not the timestamps: installing the same binary again does not change what
	// it emits, and a rebuild that did change it must invalidate everything.
	return fmt.Sprintf("%s:%x", exe, h.Sum(nil)[:16])
}

// Scope names one build target: the program directory plus the flags that
// change what is emitted. The state file is per scope so two targets of the
// same tree do not evict each other.
func Scope(dir, target, goos, goarch string, test, all bool) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%t\x00%t", dir, target, goos, goarch, test, all)))
	return hex.EncodeToString(sum[:])[:16]
}

// LoadState reads the recorded inputs for a scope, or nil when there are none.
func (c *Cache) LoadState(scope string) (*Inputs, error) {
	b, err := os.ReadFile(filepath.Join(c.Root, "state", scope+".json"))
	if err != nil {
		return nil, err
	}
	var in Inputs
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	return &in, nil
}

// SaveState writes the recorded inputs for a scope atomically.
func (c *Cache) SaveState(scope string, in *Inputs) error {
	dir := filepath.Join(c.Root, "state")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(in, "", " ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, scope+".*.tmp")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, scope+".json"))
}

// TreeDir is where the emitted tree for a key lives.
func (c *Cache) TreeDir(key string) string {
	return filepath.Join(c.Root, "tree", key)
}

// StoreTree copies an emitted tree into the cache.
func (c *Cache) StoreTree(key, outDir string) error {
	dst := c.TreeDir(key)
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	return copyTree(outDir, dst)
}

// RestoreTree copies a cached tree into outDir, leaving identical files alone.
// It reports how many files it had to write, so the caller can say whether the
// restore was a no-op.
func (c *Cache) RestoreTree(key, outDir string) (written int, err error) {
	return copyTreeCount(c.TreeDir(key), outDir)
}

// hashFile is the content hash of one file.
func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// hashDir hashes a directory's entry names and their sizes. Contents are
// covered by the file hashes; this catches additions and removals, including a
// file that appears with the same name as one the previous run never read.
func hashDir(dir string) (string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	names := make([]string, 0, len(ents))
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return "", err
		}
		names = append(names, fmt.Sprintf("%s:%d", e.Name(), info.Size()))
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		io.WriteString(h, n)
		io.WriteString(h, "\n")
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func copyTree(src, dst string) error {
	_, err := copyTreeCount(src, dst)
	return err
}

// copyTreeCount copies every regular file under src into dst, skipping a file
// whose bytes already match. It returns the number of files written.
func copyTreeCount(src, dst string) (written int, err error) {
	return written, filepath.Walk(src, func(path string, info os.FileInfo, werr error) error {
		if werr != nil {
			return werr
		}
		rel, rerr := filepath.Rel(src, path)
		if rerr != nil {
			return rerr
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		same, serr := sameFile(path, target)
		if serr == nil && same {
			return nil
		}
		data, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		if merr := os.MkdirAll(filepath.Dir(target), 0o755); merr != nil {
			return merr
		}
		if werr := os.WriteFile(target, data, info.Mode().Perm()); werr != nil {
			return werr
		}
		written++
		return nil
	})
}

// sameFile reports whether two paths hold identical bytes.
func sameFile(a, b string) (bool, error) {
	ai, err := os.Stat(a)
	if err != nil {
		return false, err
	}
	bi, err := os.Stat(b)
	if err != nil {
		return false, err
	}
	if ai.Size() != bi.Size() {
		return false, nil
	}
	asum, err := hashFile(a)
	if err != nil {
		return false, err
	}
	bsum, err := hashFile(b)
	if err != nil {
		return false, err
	}
	return asum == bsum, nil
}
