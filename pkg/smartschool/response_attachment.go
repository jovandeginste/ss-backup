package smartschool

import (
	"strconv"
)

type ServerResponseAttachmentList struct {
	Attachment []ServerResponseAttachmentListAttachment `xml:"attachment"`
}

type ServerResponseAttachmentListAttachment struct {
	FileID      int    `xml:"fileID"`
	Name        string `xml:"name"`
	Mime        string `xml:"mime"`
	Size        string `xml:"size"`
	Icon        string `xml:"icon"`
	WopiAllowed int    `xml:"wopiAllowed"`
	Order       int    `xml:"order"`
}

func DownloadSmartSchoolModule(fileID int) SmartSchoolModule {
	fileIDstr := strconv.Itoa(fileID)

	return SmartSchoolModule{
		"module": []string{"Messages"},
		"file":   []string{"download"},
		"fileID": []string{fileIDstr},
	}
}
