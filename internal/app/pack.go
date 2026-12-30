package app

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// packed is what deploy uploads: an archive it made, or a file as it is.
type packed struct {
	file        *os.File // read from its start; removed by close when temp
	temp        bool
	size        int64
	sha256      string
	contentType string
	files       []string // what went in (an archive of a directory)
	outside     []string // symlinks that lead outside the directory
	submodules  []string // git submodules, left out
}

// packOptions are what packing must leave alone: the user's home directory
// and the root are refused whole; the CLI's own configuration (its keys)
// never goes, wherever it is.
type packOptions struct {
	home     string
	exclude  []string        // absolute paths
	skipDirs map[string]bool // directory names never packed, wherever they are (an agent's deploy: credentials)
}

func (p *packed) close() {
	if p.file == nil {
		return
	}
	name := p.file.Name()
	p.file.Close()
	if p.temp {
		os.Remove(name)
	}
}

// pack makes path's upload: a directory as a deterministic tar.gz of the
// files that go (C6-02 §4); a file as it is, when it is an archive or a
// static executable.
func pack(ctx context.Context, path string, opts packOptions) (*packed, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, usagef("%v", err)
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, usagef("%v", err)
	}
	st, err := os.Stat(real)
	if err != nil {
		return nil, usagef("%v", err)
	}
	if !st.IsDir() {
		return packFile(real)
	}
	if real == "/" || (opts.home != "" && sameDir(real, opts.home)) {
		return nil, usagef("refusing to deploy %s whole: deploy your project's directory", path)
	}
	ig, err := loadIgnore(real)
	if err != nil {
		return nil, err
	}
	names, subs, err := filesOf(ctx, real, opts.exclude, opts.skipDirs, ig)
	if err != nil {
		return nil, err
	}
	var keep []string
	for _, n := range names {
		if !ig.match(n) {
			keep = append(keep, n)
		}
	}
	if len(keep) == 0 {
		return nil, usagef("nothing to deploy in %s: no file is left once .gitignore and .impulseignore apply (a directory git ignores packs nothing: deploy it as an archive)", path)
	}
	sort.Strings(keep)
	tmp, err := os.CreateTemp("", "impulse-compute-*.tar.gz")
	if err != nil {
		return nil, err
	}
	p := &packed{file: tmp, temp: true, contentType: "application/gzip", submodules: subs}
	if err := writeArchive(ctx, tmp, real, keep, p); err != nil {
		p.close()
		return nil, err
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		p.close()
		return nil, err
	}
	return p, nil
}

// filesOf lists the files of a directory that may go, and the submodules
// left out: in a git work tree, the files git lists (tracked, and untracked
// but not ignored); outside one, every file but .git and node_modules.
// Nothing under an excluded path goes.
func filesOf(ctx context.Context, dir string, exclude []string, skipDirs map[string]bool, ig *ignore) ([]string, []string, error) {
	inside := func(p string) bool {
		for _, x := range exclude {
			if x != "" && (sameDir(p, x) || strings.HasPrefix(p, strings.TrimRight(x, string(filepath.Separator))+string(filepath.Separator))) {
				return true
			}
		}
		return false
	}
	git, err := gitMode(ctx, dir)
	if err != nil {
		return nil, nil, err
	}
	if git {
		cmd := exec.CommandContext(ctx, "git", "-C", dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", ".")
		var out, errb bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errb
		if err := cmd.Run(); err != nil {
			return nil, nil, fmt.Errorf("git ls-files: %v: %s", err, strings.TrimSpace(errb.String()))
		}
		seen := map[string]bool{}
		var names, subs []string
		for _, n := range strings.Split(out.String(), "\x00") {
			if n == "" || seen[n] {
				continue
			}
			seen[n] = true
			full := filepath.Join(dir, filepath.FromSlash(n))
			st, err := os.Lstat(full)
			switch {
			case err != nil:
				continue // deleted from the work tree
			case st.IsDir():
				subs = append(subs, n) // a submodule
				continue
			case inside(full) || underSkipped(n, skipDirs):
				continue
			}
			names = append(names, n)
		}
		// Allow explicit `!pattern` re-includes in .impulseignore (e.g. !dist/ or
		// !edge/public/**) to override .gitignore for prebuilt deploy assets while
		// keeping every other gitignored file (.env, keys, node_modules) excluded.
		if ig != nil && ig.hasNegations() {
			igCmd := exec.CommandContext(ctx, "git", "-C", dir, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--", ".")
			var igOut bytes.Buffer
			igCmd.Stdout = &igOut
			if err := igCmd.Run(); err == nil {
				for _, n := range strings.Split(igOut.String(), "\x00") {
					if n == "" || seen[n] || n == ".git" || strings.HasPrefix(n, ".git/") {
						continue
					}
					if !ig.explicitlyIncluded(n) {
						continue
					}
					full := filepath.Join(dir, filepath.FromSlash(n))
					st, err := os.Lstat(full)
					if err != nil || st.IsDir() || inside(full) || underSkipped(n, skipDirs) {
						continue
					}
					seen[n] = true
					names = append(names, n)
				}
			}
		}
		return names, subs, nil
	}
	var names []string
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel != "." && (d.Name() == ".git" || d.Name() == "node_modules" || inside(p) || skipDirs[d.Name()]) {
				return filepath.SkipDir
			}
			return nil
		}
		if inside(p) {
			return nil
		}
		names = append(names, rel)
		return nil
	})
	return names, nil, err
}

// underSkipped reports a slash path with a directory named in skip.
func underSkipped(name string, skip map[string]bool) bool {
	if len(skip) == 0 {
		return false
	}
	parts := strings.Split(name, "/")
	for _, p := range parts[:len(parts)-1] {
		if skip[p] {
			return true
		}
	}
	return false
}

// gitMode reports whether dir is in a git work tree, so git's view decides
// what goes. Where a .git is at or above dir, git must answer: a git that is
// missing or cannot run is refused, never taken as "not a work tree", since
// .gitignore would then be passed over (and with it .env and keys).
func gitMode(ctx context.Context, dir string) (bool, error) {
	above := gitAbove(dir)
	if _, err := exec.LookPath("git"); err != nil {
		if above {
			return false, usagef("%s is in a git work tree, but there is no git to read its .gitignore: install git, or deploy an archive", dir)
		}
		return false, nil
	}
	cmd := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--is-inside-work-tree")
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	switch {
	case err == nil && strings.TrimSpace(out.String()) == "true":
		return true, nil
	case err == nil:
		return false, usagef("%s is inside a git directory, not a work tree", dir)
	case !above && strings.Contains(errb.String(), "not a git repository"):
		return false, nil
	}
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	msg := strings.TrimSpace(errb.String())
	if i := strings.IndexByte(msg, '\n'); i >= 0 {
		msg = msg[:i]
	}
	return false, usagef("git cannot read %s, so its .gitignore cannot be honoured: %s", dir, or(msg, err.Error()))
}

// gitAbove reports a .git (a directory, or a worktree's file) at or above
// dir.
func gitAbove(dir string) bool {
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
			return true
		}
		if filepath.Dir(d) == d {
			return false
		}
	}
}

// sameDir reports two paths that name one directory.
func sameDir(a, b string) bool {
	ra, err1 := filepath.EvalSymlinks(a)
	rb, err2 := filepath.EvalSymlinks(b)
	if err1 != nil || err2 != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return ra == rb
}

func loadIgnore(dir string) (*ignore, error) {
	f, err := os.Open(filepath.Join(dir, ".impulseignore"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return parseIgnore(f)
}

// writeArchive writes the files as a tar.gz that the same files always make
// the same bytes of: names sorted, times and owners zeroed, modes 0644 or
// 0755. Symlinks go as links; anything else that is not a regular file is
// left out.
func writeArchive(ctx context.Context, w io.Writer, dir string, names []string, p *packed) error {
	h := sha256.New()
	counted := &countingWriter{w: io.MultiWriter(w, h)}
	gz, err := gzip.NewWriterLevel(counted, gzip.BestCompression)
	if err != nil {
		return err
	}
	gz.ModTime = time.Time{}
	tw := tar.NewWriter(gz)
	epoch := time.Unix(0, 0).UTC()
	for _, n := range names {
		if err := ctx.Err(); err != nil {
			return err
		}
		full := filepath.Join(dir, filepath.FromSlash(n))
		st, err := os.Lstat(full)
		if err != nil {
			return err
		}
		hdr := &tar.Header{Name: n, ModTime: epoch, Format: tar.FormatPAX}
		switch {
		case st.Mode()&fs.ModeSymlink != 0:
			target, err := os.Readlink(full)
			if err != nil {
				return err
			}
			hdr.Typeflag, hdr.Linkname, hdr.Mode = tar.TypeSymlink, target, 0o777
			if leadsOutside(n, target) {
				p.outside = append(p.outside, n)
			}
			if err := tw.WriteHeader(hdr); err != nil {
				return err
			}
		case st.Mode().IsRegular():
			hdr.Typeflag, hdr.Size, hdr.Mode = tar.TypeReg, st.Size(), 0o644
			if st.Mode().Perm()&0o111 != 0 {
				hdr.Mode = 0o755
			}
			if err := tw.WriteHeader(hdr); err != nil {
				return err
			}
			f, err := os.Open(full)
			if err != nil {
				return err
			}
			_, err = io.CopyN(tw, f, st.Size())
			f.Close()
			if err != nil {
				return fmt.Errorf("%s changed while it was packed: %w", n, err)
			}
		default:
			continue
		}
		p.files = append(p.files, n)
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	p.size = counted.n
	p.sha256 = hex.EncodeToString(h.Sum(nil))
	return nil
}

// leadsOutside reports a symlink at name whose target leaves the directory.
func leadsOutside(name, target string) bool {
	if filepath.IsAbs(target) || strings.HasPrefix(target, "/") {
		return true
	}
	joined := filepath.ToSlash(filepath.Clean(filepath.Join(filepath.Dir(filepath.FromSlash(name)), filepath.FromSlash(target))))
	return joined == ".." || strings.HasPrefix(joined, "../")
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(b []byte) (int, error) {
	n, err := c.w.Write(b)
	c.n += int64(n)
	return n, err
}

// packFile takes a file as it is: an archive, or a static executable (the
// binary builder's); anything else is refused.
func packFile(path string) (*packed, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, usagef("%v", err)
	}
	head := make([]byte, 4)
	n, _ := io.ReadFull(f, head)
	head = head[:n]
	ct := ""
	lower := strings.ToLower(path)
	switch {
	case strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz"):
		ct = "application/gzip"
	case strings.HasSuffix(lower, ".tar"):
		ct = "application/x-tar"
	case strings.HasSuffix(lower, ".zip"):
		ct = "application/zip"
	case bytes.Equal(head, []byte("\x7fELF")):
		ct = "application/octet-stream"
	default:
		f.Close()
		return nil, usagef("%s is neither a directory, an archive (.tar.gz, .tar, .zip) nor an executable", path)
	}
	h := sha256.New()
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		f.Close()
		return nil, err
	}
	size, err := io.Copy(h, f)
	if err != nil {
		f.Close()
		return nil, err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		f.Close()
		return nil, err
	}
	return &packed{file: f, size: size, sha256: hex.EncodeToString(h.Sum(nil)), contentType: ct}, nil
}
