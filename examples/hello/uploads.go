package main

import (
	"os"
	"path/filepath"

	"github.com/Toolifya/bracket/http"
	"github.com/Toolifya/bracket/imaging"
)

// Upload accepts a multipart/form-data body with an "avatar" file, saves it in
// a temporary directory and reports the sanitized metadata. The temporary
// directory is removed before the response is returned.
func Upload(c *http.Context) error {
	file, err := c.FormFile("avatar")
	if err != nil {
		return err
	}

	dir, err := os.MkdirTemp("", "bracket-upload-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	path, err := file.Save(dir)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, map[string]any{
		"name":         file.Filename,
		"content_type": file.ContentType,
		"size":         file.Size,
		"saved":        filepath.Base(path),
	})
}

// Gallery accepts several uploaded images under the "images" field and reports
// each image's decoded dimensions without storing anything.
func Gallery(c *http.Context) error {
	files, err := c.FormFiles("images")
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return http.Unprocessable("at least one image is required")
	}

	type imageInfo struct {
		Name   string `json:"name"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
		Format string `json:"format"`
	}

	infos := make([]imageInfo, 0, len(files))
	for _, file := range files {
		source, err := file.Open()
		if err != nil {
			return err
		}
		info, detectErr := imaging.Detect(source)
		source.Close()
		if detectErr != nil {
			return http.BadRequest("invalid image " + file.Filename).With(detectErr)
		}
		infos = append(infos, imageInfo{
			Name:   file.Filename,
			Width:  info.Width,
			Height: info.Height,
			Format: info.Format,
		})
	}

	return c.JSON(http.StatusOK, map[string]any{"images": infos})
}
