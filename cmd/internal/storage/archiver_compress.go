package storage

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
)

func compressDirectory(name, dir, comment string) error {
	file, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_TRUNC, filePerm)
	if err != nil {
		return err
	}

	defer func() { _ = file.Close() }()

	writer := zip.NewWriter(file)

	defer func() { _ = writer.Close() }()

	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}

	defer func() { _ = root.Close() }()

	err = writer.SetComment(comment)
	if err != nil {
		return err
	}

	return writer.AddFS(root.FS())
}

func compressFiles(dest string, files []string, comment string) error {
	file, err := os.OpenFile(dest, os.O_RDWR|os.O_CREATE|os.O_TRUNC, filePerm)
	if err != nil {
		return err
	}

	defer func() { _ = file.Close() }()

	writer := zip.NewWriter(file)

	defer func() { _ = writer.Close() }()

	err = writer.SetComment(comment)
	if err != nil {
		return err
	}

	for _, file := range files {
		f, err := writer.Create(filepath.Base(file))
		if err != nil {
			return err
		}

		err = addFileToZip(f, file)
		if err != nil {
			return err
		}
	}

	return nil
}

func addFileToZip(f io.Writer, file string) error {
	in, err := os.Open(file)
	if err != nil {
		return err
	}

	defer func() { _ = in.Close() }()

	_, err = io.Copy(f, in)
	if err != nil {
		return err
	}

	return nil
}

func extractZipFile(root *os.Root, file *zip.File) error {
	outputPath := filepath.FromSlash(file.Name)

	if file.FileInfo().IsDir() {
		return root.MkdirAll(outputPath, 0o700)
	}

	err := root.MkdirAll(filepath.Dir(outputPath), 0o700)
	if err != nil {
		return err
	}

	data, err := file.Open()
	if err != nil {
		return err
	}

	defer func() { _ = data.Close() }()

	output, err := root.OpenFile(outputPath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, filePerm)
	if err != nil {
		return err
	}

	defer func() { _ = output.Close() }()

	_, err = io.Copy(output, data)
	if err != nil {
		return err
	}

	return nil
}
