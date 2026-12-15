package smartschool

import "time"

type (
	SmartSchoolAlbum struct {
		Slug string `json:"-"`
		Path string `json:"-"`

		ID               string       `json:"id"`
		Type             string       `json:"type"`
		Name             string       `json:"name"`
		Description      string       `json:"description"`
		IsVisible        bool         `json:"isVisible"`
		Period           time.Time    `json:"period"`
		DatePeriod       DatePeriod   `json:"datePeriod"`
		Organisers       Organisers   `json:"organisers"`
		Participants     Participants `json:"participants"`
		Cover            Cover        `json:"cover"`
		DateStateChanged time.Time    `json:"dateStateChanged"`
		Capabilities     Capabilities `json:"capabilities"`
	}
	DatePeriod struct {
		Start time.Time `json:"start"`
		End   time.Time `json:"end"`
	}
	Users struct {
		ID          string      `json:"id"`
		PictureHash string      `json:"pictureHash"`
		PictureURL  string      `json:"pictureUrl"`
		Description Description `json:"description"`
		Name        Name        `json:"name"`
		Sort        string      `json:"sort"`
		Deleted     bool        `json:"deleted"`
		SortField   string      `json:"sortField"`
	}
	Organisers struct {
		Groups []any   `json:"groups"`
		Users  []Users `json:"users"`
	}
	Groups struct {
		Identifier string `json:"identifier"`
		ID         int    `json:"id"`
		PlatformID int    `json:"platformId"`
		Name       string `json:"name"`
		Type       string `json:"type"`
		Icon       string `json:"icon"`
	}
	Participants struct {
		Groups []Groups `json:"groups"`
		Users  []any    `json:"users"`
	}
	Cover struct {
		ID               string    `json:"id"`
		AlbumID          string    `json:"albumId"`
		Type             string    `json:"type"`
		Name             string    `json:"name"`
		Rotation         int       `json:"rotation"`
		Owner            Owner     `json:"owner"`
		Date             time.Time `json:"date"`
		DateStateChanged time.Time `json:"dateStateChanged"`
		DateNotification any       `json:"dateNotification"`
		URL              URL       `json:"url"`
		IsFavourite      bool      `json:"isFavourite"`
		ProcessingState  string    `json:"processingState"`
		Metadata         Metadata  `json:"metadata"`
	}
	Capabilities struct {
		CanUserEditAlbum            bool `json:"canUserEditAlbum"`
		CanUserMarkMediaAsFavourite bool `json:"canUserMarkMediaAsFavourite"`
	}

	AlbumImage struct {
		ID               string    `json:"id"`
		AlbumID          string    `json:"albumId"`
		Type             string    `json:"type"`
		Name             string    `json:"name"`
		Rotation         int       `json:"rotation"`
		Owner            Owner     `json:"owner"`
		Date             time.Time `json:"date"`
		DateStateChanged time.Time `json:"dateStateChanged"`
		DateNotification any       `json:"dateNotification"`
		URL              URL       `json:"url"`
		IsFavourite      bool      `json:"isFavourite"`
		ProcessingState  string    `json:"processingState"`
		Metadata         Metadata  `json:"metadata,omitempty"`
	}
	Description struct {
		StartingWithFirstName string `json:"startingWithFirstName"`
		StartingWithLastName  string `json:"startingWithLastName"`
	}
	Name struct {
		StartingWithFirstName string `json:"startingWithFirstName"`
		StartingWithLastName  string `json:"startingWithLastName"`
	}
	Owner struct {
		ID          string      `json:"id"`
		PictureHash string      `json:"pictureHash"`
		PictureURL  string      `json:"pictureUrl"`
		Description Description `json:"description"`
		Name        Name        `json:"name"`
		Sort        string      `json:"sort"`
		Deleted     bool        `json:"deleted"`
		SortField   string      `json:"sortField"`
	}
	URL struct {
		Thumbnail string `json:"thumbnail"`
		Preview   string `json:"preview"`
		Download  string `json:"download"`
	}
	Thumbnail struct {
		ImageWidth                  int    `json:"ImageWidth"`
		ImageLength                 int    `json:"ImageLength"`
		Compression                 int    `json:"Compression"`
		XResolution                 string `json:"XResolution"`
		YResolution                 string `json:"YResolution"`
		ResolutionUnit              int    `json:"ResolutionUnit"`
		JPEGInterchangeFormat       int    `json:"JPEGInterchangeFormat"`
		JPEGInterchangeFormatLength int    `json:"JPEGInterchangeFormatLength"`
	}
	Metadata struct {
		ApertureValue               string    `json:"ApertureValue"`
		BrightnessValue             string    `json:"BrightnessValue"`
		ColorSpace                  int       `json:"ColorSpace"`
		ComponentsConfiguration     string    `json:"ComponentsConfiguration"`
		Compression                 int       `json:"Compression"`
		Computed                    Computed  `json:"COMPUTED"`
		DateTimeDigitized           string    `json:"DateTimeDigitized"`
		DateTimeOriginal            string    `json:"DateTimeOriginal"`
		DateTime                    string    `json:"DateTime"`
		DigitalZoomRatio            string    `json:"DigitalZoomRatio"`
		ExifIFDPointer              int       `json:"Exif_IFD_Pointer"`
		ExifImageLength             int       `json:"ExifImageLength"`
		ExifImageWidth              int       `json:"ExifImageWidth"`
		ExifVersion                 string    `json:"ExifVersion"`
		ExposureBiasValue           string    `json:"ExposureBiasValue"`
		ExposureMode                int       `json:"ExposureMode"`
		ExposureProgram             int       `json:"ExposureProgram"`
		ExposureTime                string    `json:"ExposureTime"`
		FileDateTime                int       `json:"FileDateTime"`
		FileName                    string    `json:"FileName"`
		FileSize                    int       `json:"FileSize"`
		FileType                    int       `json:"FileType"`
		Flash                       int       `json:"Flash"`
		FlashPixVersion             string    `json:"FlashPixVersion"`
		FNumber                     string    `json:"FNumber"`
		FocalLengthIn35MmFilm       int       `json:"FocalLengthIn35mmFilm"`
		FocalLength                 string    `json:"FocalLength"`
		GPSAltitudeRef              any       `json:"GPSAltitudeRef"`
		GPSAltitude                 string    `json:"GPSAltitude"`
		GPSIFDPointer               int       `json:"GPS_IFD_Pointer"`
		GPSLongitudeRef             string    `json:"GPSLongitudeRef"`
		GPSLongitude                []string  `json:"GPSLongitude"`
		ImageLength                 int       `json:"ImageLength"`
		ImageUniqueID               string    `json:"ImageUniqueID"`
		ImageWidth                  int       `json:"ImageWidth"`
		InterOperabilityIndex       string    `json:"InterOperabilityIndex"`
		InteroperabilityOffset      int       `json:"InteroperabilityOffset"`
		ISOSpeedRatings             int       `json:"ISOSpeedRatings"`
		JPEGInterchangeFormat       int       `json:"JPEGInterchangeFormat"`
		JPEGInterchangeFormatLength int       `json:"JPEGInterchangeFormatLength"`
		LightSource                 int       `json:"LightSource"`
		Make                        string    `json:"Make"`
		MaxApertureValue            string    `json:"MaxApertureValue"`
		MeteringMode                int       `json:"MeteringMode"`
		MimeType                    string    `json:"MimeType"`
		Model                       string    `json:"Model"`
		Orientation                 int       `json:"Orientation"`
		ResolutionUnit              int       `json:"ResolutionUnit"`
		SceneCaptureType            int       `json:"SceneCaptureType"`
		SceneType                   string    `json:"SceneType"`
		SectionsFound               string    `json:"SectionsFound"`
		SensingMethod               int       `json:"SensingMethod"`
		ShutterSpeedValue           string    `json:"ShutterSpeedValue"`
		Software                    string    `json:"Software"`
		SubSecTimeDigitized         string    `json:"SubSecTimeDigitized"`
		SubSecTimeOriginal          string    `json:"SubSecTimeOriginal"`
		SubSecTime                  string    `json:"SubSecTime"`
		Thumbnail                   Thumbnail `json:"THUMBNAIL"`
		WhiteBalance                int       `json:"WhiteBalance"`
		XResolution                 string    `json:"XResolution"`
		YCbCrPositioning            int       `json:"YCbCrPositioning"`
		YResolution                 string    `json:"YResolution"`
	}

	Computed struct {
		ApertureFNumber   string `json:"ApertureFNumber"`
		ByteOrderMotorola int    `json:"ByteOrderMotorola"`
		Height            int    `json:"Height"`
		HTML              string `json:"html"`
		IsColor           int    `json:"IsColor"`
		ThumbnailFileType int    `json:"Thumbnail.FileType"`
		ThumbnailHeight   int    `json:"Thumbnail.Height"`
		ThumbnailMimeType string `json:"Thumbnail.MimeType"`
		ThumbnailWidth    int    `json:"Thumbnail.Width"`
		Width             int    `json:"Width"`
	}
)
