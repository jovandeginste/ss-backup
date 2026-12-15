package smartschool

import (
	"encoding/json"
	"encoding/xml"
)

type ServerResponse struct {
	XMLName  xml.Name `xml:"server"`
	Response struct {
		Status  string `xml:"status"`
		Message string `xml:"message"`
		Actions struct {
			Action []ServerResponseAction `xml:"action"`
		} `xml:"actions"`
	} `xml:"response"`
}

type ServerResponseAction struct {
	Subsystem string `xml:"subsystem"`
	Command   string `xml:"command"`
	Data      struct {
		Messages *struct {
			Message []ServerResponseMessage `xml:"message"`
		} `xml:"messages"`
		Message        *ServerResponseMessage        `xml:"message"`
		Attachmentlist *ServerResponseAttachmentList `xml:"attachmentlist,omitempty"`
		ChangeTextXML  struct {
			PostboxName string `xml:"postboxName"`
		} `xml:"changeTextXml"`
		Details struct {
			BoxID   int    `xml:"boxID"`
			BoxType string `xml:"boxType"`
		} `xml:"details"`
	} `xml:"data"`
}

type (
	ServerResponseActionType string
	ServerResponseStatus     string
)

const (
	ActionTypeShowMessage      ServerResponseActionType = "show message"
	ActionTypeShowAttachments  ServerResponseActionType = "show attachments"
	ActionTypeContinueMessages ServerResponseActionType = "continue_messages"
	ActionTypeListMessage      ServerResponseActionType = "message list"
	ActionTypeListAttachment   ServerResponseActionType = "attachment list"
	ServerResponseStatusError  ServerResponseStatus     = "error"
	ServerResponseStatusOK     ServerResponseStatus     = "ok"
)

func (r *ServerResponse) IsError() bool {
	return r.GetStatus() == ServerResponseStatusError
}

func (r *ServerResponse) IsOK() bool {
	return r.GetStatus() == ServerResponseStatusOK
}

func (r *ServerResponse) GetStatus() ServerResponseStatus {
	return ServerResponseStatus(r.Response.Status)
}

func (m *ServerResponseAction) Type() ServerResponseActionType {
	return ServerResponseActionType(m.Subsystem)
}

func (m *ServerResponseAction) IsMessage() bool {
	return m.Type() == ActionTypeShowMessage
}

func (m *ServerResponseAction) IsAttachment() bool {
	return m.Type() == ActionTypeShowAttachments
}

func ParseServerResponse(body []byte) (*ServerResponse, error) {
	var data ServerResponse

	err := xml.Unmarshal(body, &data)

	return &data, err
}

func (r *ServerResponse) ToJSON() ([]byte, error) {
	return json.Marshal(r)
}
