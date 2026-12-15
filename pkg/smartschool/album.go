package smartschool

import (
	"bytes"
	"errors"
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

	metadataPath := path.Join(album.Path, "metadata.json")
	if err := writeJSON(metadataPath, album); err != nil {
		return err
	}

	if err := os.Chtimes(metadataPath, album.Period, album.Period); err != nil {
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
	if fileExists(imagePath) {
		ss.logger.Info("Image already saved", "image", image.Name)

		if ss.StopEarly {
			return ErrNoNewImages
		}

		return nil
	}

	body, err := ss.get(image.URL.Download, nil)
	if err != nil {
		return err
	}

	if bytes.Contains(body, []byte("DOCTYPE")) {
		return errors.New("could not download image")
	}

	if err := os.WriteFile(imagePath, body, 0o644); err != nil { //nolint:gosec
		return err
	}

	if err := writeJSON(imagePath+".json", image); err != nil {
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
	return getJSON[[]AlbumImage](ss, "/photos/api/v1/media/albums/"+id, nil)
}

func (ss *SmartSchoolClient) GetAlbums() ([]SmartSchoolAlbum, error) {
	albums, err := getJSON[[]SmartSchoolAlbum](ss, "/photos/api/v1/albums/", nil)
	if err != nil {
		return nil, err
	}

	for i := range albums {
		albums[i].CreateSlug()
	}

	return albums, nil
}
