package output

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/caio-machado/cdtam/internal/apperr"
	"github.com/caio-machado/cdtam/internal/capture"
	"github.com/caio-machado/cdtam/internal/imaging"
)

type FileFormat string

const (
	PNG FileFormat = "png"
)

func parseFileFormat(ext string) (FileFormat, error) {
	ext = strings.ToLower(strings.TrimPrefix(ext, "."))

	if ext == "" {
		return "", apperr.New(apperr.Usage, "output.parseFileFormat",
			"output path must end with .png, or point to an existing directory")
	}

	switch FileFormat(ext) {
	case PNG:
		return PNG, nil
	default:
		return "", apperr.Newf(apperr.Usage, "output.parseFileFormat",
			"unsupported file extension %q (supported: .png)", "."+ext)
	}
}

type FileOutput struct {
	FileName   string
	Dir        string
	FileFormat FileFormat
}

func (fo FileOutput) Write(img capture.Screenshot) (err error) {
	var success, closed bool
	path := fo.FullPath()

	pattern := fmt.Sprintf(".cdtam-*.%s", fo.FileFormat)
	tmp, err := os.CreateTemp(fo.Dir, pattern)
	if err != nil {
		return apperr.Wrap(apperr.IO, "output.FileOutput.Write", err)
	}
	defer func() {
		if success {
			return
		}

		if !closed {
			tmp.Close()
		}

		os.Remove(tmp.Name())
	}()

	mode := os.FileMode(0o644)
	if info, statErr := os.Stat(path); statErr == nil {
		mode = info.Mode().Perm()
	}
	if err := tmp.Chmod(mode); err != nil {
		return apperr.Wrap(apperr.IO, "output.FileOutput.Write", err)
	}

	bw := bufio.NewWriter(tmp)

	switch fo.FileFormat {
	case PNG:
		if err := imaging.EncodePNG(bw, img.Image); err != nil {
			return apperr.Wrap(apperr.IO, "output.FileOutput.Write", err)
		}
	}

	if err = bw.Flush(); err != nil {
		return apperr.Wrap(apperr.IO, "output.FileOutput.Write", err)
	}

	if err = tmp.Close(); err != nil {
		return apperr.Wrap(apperr.IO, "output.FileOutput.Write", err)
	}
	closed = true

	if err := os.Rename(tmp.Name(), path); err != nil {
		return apperr.Wrap(apperr.IO, "output.FileOutput.Write", err)
	}
	success = true
	return nil
}

func (fo FileOutput) FullPath() string {
	return filepath.Join(fo.Dir, fo.FileName)
}

func (fo FileOutput) Describe() string {
	return fmt.Sprintf("file %q", fo.FullPath())
}

func NewFileOutput(filePath string) (FileOutput, error) {
	cleanPath := filepath.Clean(filePath)
	info, err := os.Stat(cleanPath)
	exists := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return FileOutput{}, apperr.Wrap(apperr.IO, "output.NewFileOutput", err)
	}

	fileName := filepath.Base(cleanPath)
	dir := filepath.Dir(cleanPath)
	if exists && info.IsDir() {
		dir = cleanPath
		fileName = fmt.Sprintf("screenshot_%d.png", time.Now().UnixNano())
	}

	_, err = os.Stat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return FileOutput{}, apperr.Newf(apperr.NotFound, "output.NewFileOutput", "the directory %s does not exist", dir)
	}
	if err != nil {
		return FileOutput{}, apperr.Wrap(apperr.IO, "output.NewFileOutput", err)
	}

	ext := filepath.Ext(fileName)
	fileFormat, err := parseFileFormat(ext)
	if err != nil {
		return FileOutput{}, apperr.WrapAs(apperr.Usage, "output.NewFileOutput", err)
	}

	return FileOutput{
		FileName:   fileName,
		Dir:        dir,
		FileFormat: fileFormat,
	}, nil
}
