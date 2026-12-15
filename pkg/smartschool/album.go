package smartschool

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"

	"github.com/gosimple/slug"
)

var ErrNoNewImages = errors.New("no new images left")

func (ss *SmartSchoolClient) BackupAlbums() error {
	if !ss.Albums {
		return nil
	}

	if err := os.MkdirAll(path.Join(ss.BackupRoot, "albums"), 0o750); err != nil {
		return err
	}

	albums, err := ss.GetAlbums()
	if err != nil {
		return err
	}

	for _, a := range albums {
		if err := ss.doAlbumBackup(&a); err != nil {
			return err
		}
	}

	return nil
}

func (ssa *SmartSchoolAlbum) CreateSlug() {
	d := ssa.Period.Format("2006-01-02")
	n := slug.Make(ssa.Name)

	ssa.Slug = d + "_" + n
}

func (ss *SmartSchoolClient) doAlbumBackup(album *SmartSchoolAlbum) error {
	ss.logger.Info("Backing up album", "album", album.Slug, "id", album.ID)

	album.Path = path.Join(ss.BackupRoot, "albums", album.Slug)
	if err := os.MkdirAll(album.Path, 0o750); err != nil {
		return err
	}

	images, err := ss.GetAlbum(album.ID)
	if err != nil {
		return err
	}

	jsonInfo, err := json.MarshalIndent(album, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(path.Join(album.Path, "metadata.json"), jsonInfo, 0o644); err != nil { //nolint:gosec
		return err
	}

	if err := os.Chtimes(path.Join(album.Path, "metadata.json"), album.Period, album.Period); err != nil {
		return err
	}

	for _, image := range images {
		if err := ss.SaveAlbumImage(album, image); err != nil {
			if errors.Is(err, ErrNoNewImages) {
				ss.logger.Warn("All images downloaded", "album", album.Name)

				return nil
			}

			return err
		}
	}

	if err := os.Chtimes(album.Path, album.Period, album.Period); err != nil {
		return err
	}

	return nil
}

func (ss *SmartSchoolClient) SaveAlbumImage(album *SmartSchoolAlbum, image AlbumImage) error {
	ss.logger.Debug("Saving image", "image", image.Name, "album", album.Slug)

	imagePath := path.Join(album.Path, image.ID+"_"+image.Name)
	if _, err := os.Stat(imagePath); !os.IsNotExist(err) {
		ss.logger.Info("Image already saved", "image", image.Name)

		if ss.StopEarly {
			return ErrNoNewImages
		}

		return nil
	}

	req, err := ss.buildRequest(http.MethodGet, image.URL.Download, url.Values{}, nil)
	if err != nil {
		return err
	}

	resp, err := ss.client.Do(req)
	if err != nil {
		return err
	}

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if bytes.Contains(body, []byte("DOCTYPE")) {
		return errors.New("could not download image")
	}

	if err := os.WriteFile(imagePath, body, 0o644); err != nil { //nolint:gosec
		return err
	}

	jsonInfo, err := json.MarshalIndent(image, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(imagePath+".json", jsonInfo, 0o644); err != nil { //nolint:gosec
		return err
	}

	if err := os.Chtimes(imagePath, image.Date, image.Date); err != nil {
		return err
	}

	if err := os.Chtimes(imagePath+".json", image.Date, image.Date); err != nil {
		return err
	}

	return nil
}

func (ss *SmartSchoolClient) GetAlbum(id string) ([]AlbumImage, error) {
	req, err := ss.buildRequest(http.MethodGet, "/photos/api/v1/media/albums/"+id, url.Values{}, nil)
	if err != nil {
		return nil, err
	}

	resp, err := ss.client.Do(req)
	if err != nil {
		return nil, err
	}

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var images []AlbumImage

	if err := json.Unmarshal(body, &images); err != nil {
		return nil, err
	}

	return images, nil
}

func (ss *SmartSchoolClient) GetAlbums() ([]SmartSchoolAlbum, error) {
	req, err := ss.buildRequest(http.MethodGet, "/photos/api/v1/albums/", url.Values{}, nil)
	if err != nil {
		return nil, err
	}

	resp, err := ss.client.Do(req)
	if err != nil {
		return nil, err
	}

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var albums []SmartSchoolAlbum

	if err := json.Unmarshal(body, &albums); err != nil {
		return nil, err
	}

	for i := range albums {
		albums[i].CreateSlug()
	}

	return albums, nil
}
