package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"english-study/internal/store"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func resolveDataDir() string {
	if v := strings.TrimSpace(os.Getenv("ENGLISH_STUDY_DATA_DIR")); v != "" {
		if abs, e := filepath.Abs(v); e == nil {
			return abs
		}
		return v
	}
	if exe, e := os.Executable(); e == nil && runtime.GOOS == "windows" {
		return filepath.Join(filepath.Dir(exe), "data")
	}
	if cwd, e := os.Getwd(); e == nil {
		candidate := filepath.Join(cwd, "data")
		if _, e = os.Stat(candidate); e == nil {
			return candidate
		}
	}
	if home, e := os.UserHomeDir(); e == nil {
		return filepath.Join(home, "EnglishStudyData")
	}
	return "data"
}

func copyFile(src, dst string) error {
	in, e := os.Open(src)
	if e != nil {
		return e
	}
	defer in.Close()
	if e = os.MkdirAll(filepath.Dir(dst), 0o755); e != nil {
		return e
	}
	tmp := dst + ".tmp"
	out, e := os.Create(tmp)
	if e != nil {
		return e
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return closeErr
	}
	return os.Rename(tmp, dst)
}

func jsonUnmarshal(raw string, v any) error { return json.Unmarshal([]byte(raw), v) }

func (a *App) ExportBackup() (string, error) {
	s, e := a.requireStore()
	if e != nil {
		return "", e
	}
	if e = s.Checkpoint(); e != nil {
		return "", e
	}
	defaultName := "english-study-backup-" + time.Now().Format("2006-01-02") + ".study"
	path, e := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{Title: "导出完整数据包", DefaultFilename: defaultName, Filters: []wailsruntime.FileFilter{{DisplayName: "English Study Data", Pattern: "*.study"}}})
	if e != nil {
		return "", e
	}
	if path == "" {
		return "", errors.New("export cancelled")
	}
	if !strings.HasSuffix(strings.ToLower(path), ".study") {
		path += ".study"
	}
	f, e := os.Create(path)
	if e != nil {
		return "", e
	}
	zw := zip.NewWriter(f)
	manifest := map[string]any{"format": "english-study-data", "version": "1.0", "app_version": appVersion, "created_at": time.Now().Format(time.RFC3339)}
	b, _ := json.MarshalIndent(manifest, "", "  ")
	if e = zipBytes(zw, "manifest.json", b); e != nil {
		zw.Close()
		f.Close()
		return "", e
	}
	if e = zipFile(zw, s.Path(), "study.db"); e != nil {
		zw.Close()
		f.Close()
		return "", e
	}
	for _, dir := range []string{"audio", "source"} {
		root := filepath.Join(a.dataDir, dir)
		_ = filepath.Walk(root, func(p string, info os.FileInfo, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if info.IsDir() {
				return nil
			}
			rel, _ := filepath.Rel(a.dataDir, p)
			return zipFile(zw, p, filepath.ToSlash(rel))
		})
	}
	if e = zw.Close(); e != nil {
		f.Close()
		return "", e
	}
	if e = f.Close(); e != nil {
		return "", e
	}
	return path, nil
}

func (a *App) ImportBackup() (string, error) {
	path, e := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{Title: "导入完整数据包", Filters: []wailsruntime.FileFilter{{DisplayName: "English Study Data", Pattern: "*.study;*.zip"}}})
	if e != nil {
		return "", e
	}
	if path == "" {
		return "", errors.New("import cancelled")
	}
	tmp, e := os.MkdirTemp("", "english-study-restore-")
	if e != nil {
		return "", e
	}
	defer os.RemoveAll(tmp)
	if e = extractZip(path, tmp); e != nil {
		return "", e
	}
	dbPath := filepath.Join(tmp, "study.db")
	if _, e = os.Stat(dbPath); e != nil {
		return "", errors.New("backup does not contain study.db")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.store != nil {
		_ = a.store.Close()
		a.store = nil
	}
	rollback := a.dataDir + ".restore-old"
	_ = os.RemoveAll(rollback)
	if e = os.Rename(a.dataDir, rollback); e != nil {
		return "", fmt.Errorf("cannot prepare restore: %w", e)
	}
	if e = os.MkdirAll(a.dataDir, 0o755); e == nil {
		e = copyTree(tmp, a.dataDir)
	}
	if e != nil {
		_ = os.RemoveAll(a.dataDir)
		_ = os.Rename(rollback, a.dataDir)
		a.store, _ = openStore(filepath.Join(a.dataDir, "study.db"))
		return "", e
	}
	newStore, e := openStore(filepath.Join(a.dataDir, "study.db"))
	if e != nil {
		_ = os.RemoveAll(a.dataDir)
		_ = os.Rename(rollback, a.dataDir)
		a.store, _ = openStore(filepath.Join(a.dataDir, "study.db"))
		return "", e
	}
	a.store = newStore
	_ = os.RemoveAll(rollback)
	return path, nil
}

func openStore(path string) (*store.Store, error) { return store.Open(path) }

func zipBytes(zw *zip.Writer, name string, b []byte) error {
	w, e := zw.Create(name)
	if e != nil {
		return e
	}
	_, e = w.Write(b)
	return e
}
func zipFile(zw *zip.Writer, path, name string) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return e
	}
	h, e := zip.FileInfoHeader(info)
	if e != nil {
		return e
	}
	h.Name = name
	h.Method = zip.Deflate
	w, e := zw.CreateHeader(h)
	if e != nil {
		return e
	}
	_, e = io.Copy(w, f)
	return e
}
func extractZip(path, dst string) error {
	r, e := zip.OpenReader(path)
	if e != nil {
		return e
	}
	defer r.Close()
	for _, f := range r.File {
		clean := filepath.Clean(f.Name)
		if strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
			return errors.New("invalid backup path")
		}
		target := filepath.Join(dst, clean)
		if f.FileInfo().IsDir() {
			if e = os.MkdirAll(target, 0o755); e != nil {
				return e
			}
			continue
		}
		if e = os.MkdirAll(filepath.Dir(target), 0o755); e != nil {
			return e
		}
		in, e := f.Open()
		if e != nil {
			return e
		}
		out, e := os.Create(target)
		if e != nil {
			in.Close()
			return e
		}
		_, copyErr := io.Copy(out, in)
		closeErr := out.Close()
		in.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}
func copyTree(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		return copyFile(path, target)
	})
}
