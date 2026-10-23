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

	switch FileFormat(ext) {
	case PNG:
		return PNG, nil
	default:
		return "", apperr.Newf(apperr.Usage, "parse file format", "unsupported file extension: %s", ext)
	}
}

type FileOutput struct {
	FileName   string
	Dir        string
	FileFormat FileFormat
}

func (fo FileOutput) Write(img capture.Screenshot) (err error) {
	var success bool
	path := fo.FullPath()

	f, err := os.Create(path)
	if err != nil {
		return apperr.Wrap(apperr.IO, "file write", err)
	}
	defer func() {
		closeErr := f.Close()

		if !success {
			os.Remove(path)
			return
		}

		if closeErr != nil && err == nil {
			err = closeErr
			os.Remove(path)
		}
	}()

	bw := bufio.NewWriter(f)

	switch fo.FileFormat {
	case PNG:
		if err := imaging.EncodePNG(bw, img.Image); err != nil {
			return apperr.Wrap(apperr.IO, "file write", err)
		}
	}

	if err = bw.Flush(); err != nil {
		return apperr.Wrap(apperr.IO, "file write", err)
	}

	success = true
	return nil
}

func (fo FileOutput) FullPath() string {
	return filepath.Join(fo.Dir, fo.FileName)
}

func NewFileOutput(filePath string) (FileOutput, error) {
	cleanPath := filepath.Clean(filePath)
	info, err := os.Stat(cleanPath)
	exists := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return FileOutput{}, apperr.Wrap(apperr.IO, "file output", err)
	}

	fileName := filepath.Base(cleanPath)
	dir := filepath.Dir(cleanPath)
	if exists && info.IsDir() {
		dir = cleanPath
		fileName = fmt.Sprintf("screenshot_%d.png", time.Now().UnixNano())
	}

	_, err = os.Stat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return FileOutput{}, apperr.Newf(apperr.IO, "the directory %s does not exist", dir)
	}
	if err != nil {
		return FileOutput{}, apperr.Wrap(apperr.IO, "file output", err)
	}

	ext := filepath.Ext(fileName)
	fileFormat, err := parseFileFormat(ext)
	if err != nil {
		return FileOutput{}, apperr.Wrap(apperr.IO, "file output", err)
	}

	return FileOutput{
		FileName:   fileName,
		Dir:        dir,
		FileFormat: fileFormat,
	}, nil
}
