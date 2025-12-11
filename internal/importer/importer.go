package importer

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"photo-import/internal/exifutil"
)

type Options struct {
	Src      string
	Dst      string
	DryRun   bool
	Parallel int
}

func Run(opt Options) error {
	files, err := os.ReadDir(opt.Src)
	if err != nil {
		return err
	}

	sem := make(chan struct{}, opt.Parallel)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error

	for _, f := range files {
		if f.IsDir() {
			continue
		}

		name := f.Name()
		srcPath := filepath.Join(opt.Src, name)

		wg.Add(1)
		go func() {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			ts, err := exifutil.GetDateTime(srcPath)
			if err != nil {
				info, _ := os.Stat(srcPath)
				ts = info.ModTime()
			}

			outDir := filepath.Join(
				opt.Dst,
				ts.Format("2006"),
				ts.Format("01"),
				ts.Format("02"),
			)

			outPath := filepath.Join(outDir, name)

			if opt.DryRun {
				fmt.Printf("[DRY] %s -> %s\n", srcPath, outPath)
				return
			}

			os.MkdirAll(outDir, 0755)

			if _, err := os.Stat(outPath); err == nil {
				fmt.Printf("[SKIP] %s 既に存在\n", outPath)
				return
			}

			if err := copyFile(srcPath, outPath); err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
				return
			}

			fmt.Printf("[COPY] %s -> %s\n", srcPath, outPath)
		}()
	}

	wg.Wait()
	return firstErr
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}
