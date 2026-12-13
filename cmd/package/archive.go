package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
)

// pack includes only the named executable or bundle, never unrelated files
// from previous builds in dist.
func pack(out io.Writer, src fs.FS, name string) error {
	archive := zip.NewWriter(out)
	err := fs.WalkDir(src, name, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported payload entry %s", path)
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = path
		header.Method = zip.Deflate
		entry, err := archive.CreateHeader(header)
		if err != nil {
			return err
		}
		f, err := src.Open(path)
		if err != nil {
			return err
		}
		_, err = io.Copy(entry, f)
		return errors.Join(err, f.Close())
	})
	return errors.Join(err, archive.Close())
}
